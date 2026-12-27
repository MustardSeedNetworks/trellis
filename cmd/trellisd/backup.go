// SPDX-License-Identifier: BUSL-1.1

package main

// A backup carries what the daemon keeps and cannot regenerate: the operator
// account (auth/), the TLS pair (certs/), the update choice and the surveys.
// The instance lock, the setup and recovery tokens, the update request, status
// and rollback state, and the capture-adapter approvals stay out both ways. The
// tokens grant access by themselves, the update files describe one host's
// install, and an adapter approval is an administrator's decision about this
// host's hardware, which a restore on another host must ask for again.

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/fileformat"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/supportbundle"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

const backupUsage = `Usage: trellisd backup [-o FILE]

Archives Trellis's state: the operator account, the TLS certificate and key,
the update choice and the survey database. Run it with the same
TRELLIS_DATA_DIR the daemon uses (on Windows it finds the installed service's
without it), while the daemon is stopped: it takes the lock the daemon holds and
refuses while the daemon runs. For the installed service, stop it first and run
this as an administrator.

The archive holds credentials and a private key, so only you and this host's
administrators can open it, whatever folder it is written to, and it never
overwrites a file. The setup and recovery tokens and the Wi-Fi adapter approvals
are not in it. Two backups of unchanged state are byte-identical.

Flags:
`

const restoreUsage = `Usage: trellisd restore ARCHIVE

Replaces Trellis's state with an archive written by "trellisd backup", and
lists each file it restored or removed. Run it with the same TRELLIS_DATA_DIR
the daemon uses (on Windows it finds the installed service's without it), while
the daemon is stopped. For the installed service, stop it first and run this as
an administrator. On Linux it writes as the trellis account.

The archive is read and checked in full before any file changes: its format,
every name in it, its checksum, the account, the certificate, the update choice
and the survey database. One that is damaged, or that a later version of Trellis
wrote in a way this one cannot read, is refused. A refused archive changes
nothing, and neither does a full disk; if a file cannot be replaced, those
already replaced are put back. Every browser is signed out: sign in again with
the account the archive holds. Setup and recovery tokens are left as they are,
and Wi-Fi adapter approvals are kept: Settings asks for any adapter this host
has not approved.

ARCHIVE may also be the copy of the surveys that Trellis keeps in its data
directory when an update changes them, surveys.db.before-upgrade-*.db. Then
only the surveys are replaced; the account, the certificate and the update
choice stay as they are. The surveys it replaces are kept beside them as
surveys-replaced-*.db, which this command also takes. Do not give it
surveys.db itself, which can lack what its side files hold.
`

// restoredMode is what a restored file is written as: the data directory is
// the service account's alone, and the credential store refuses a file anyone
// else could read. The update settings keep the group read roots gives them.
func restoredMode(name string) fs.FileMode {
	if name == update.SettingsName || unreadSettings(name) {
		return 0o640
	}
	return 0o600
}

// stateDirs are carried recursively: the credential store and the TLS pair.
// Their file names belong to roots.
var stateDirs = []string{accountDir, certDirName}

// keyName is the TLS private key, which the Windows service keeps from
// administrators too.
const keyName = certDirName + "/" + httpserver.DefaultKeyFileName

// surveyJournals are SQLite's files beside the survey database, and the note of
// an upgrade under way. They are never archived, and a restore removes them:
// replayed into a restored database, a journal left by the one it replaced
// would corrupt it, and the note names a copy of that one.
var surveyJournals = []string{
	survey.DatabaseName + "-wal",
	survey.DatabaseName + "-shm",
	survey.DatabaseName + "-journal",
	survey.DatabaseName + survey.UpgradingSuffix,
}

// manifestName is the archive's first member. It names the format, so an
// archive a later Trellis writes differently is refused by name rather than
// half understood.
const manifestName = "backup.json"

// backupFormat changes when an archive an older restore would misread is
// first written.
const backupFormat = 1

// maxManifestBytes bounds the manifest read; a real one is one line.
const maxManifestBytes = 4 << 10

type backupManifest struct {
	Format int `json:"format"`
}

// What a restore expands, and so what a backup may hold. A large site survey
// runs to a few gigabytes, all of it in one database file.
func archiveLimits() supportbundle.Limits {
	return supportbundle.Limits{Entries: 10_000, EntryBytes: 4 << 30, TotalBytes: 8 << 30}
}

var (
	errNothingToBackUp = errors.New("no Trellis state found")
	errEmptyArchive    = errors.New("the archive holds no Trellis state")
)

// backupCommand runs `trellisd backup` and returns the exit code.
func backupCommand(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("trellisd backup", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("o", "", "the archive to write (default trellis-backup-<UTC time>.tar.gz here)")
	flags.Usage = func() {
		_, _ = fmt.Fprint(flags.Output(), backupUsage)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(stdout)
			flags.Usage()
			return exitOK
		}
		return exitUsage
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd backup: unexpected argument %q; name the archive with -o\n", flags.Arg(0))
		return exitUsage
	}

	dataDir, archive, err := writeBackup(ctx, *output)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd backup: %v\n", err)
		return exitFailure
	}
	_, _ = fmt.Fprintf(stdout, "State in %s backed up to %s\n", dataDir, archive)
	if cert, key := operatorPair(); cert != "" {
		for _, file := range []string{cert, key} {
			if !inCertsOf(dataDir, file) {
				_, _ = fmt.Fprintf(stdout, "The TLS file %s is not in it. Copy that file yourself.\n", file)
			}
		}
	}
	return exitOK
}

// createArchive creates the archive at output, which must not exist, and returns
// its path. Without an output it goes to the current directory, named by prefix
// and the time, with a number behind it if another took the name in that second.
func createArchive(output, prefix string, now time.Time) (*os.File, string, error) {
	if output != "" {
		file, err := securedir.CreateFile(output, serviceDirs())
		return file, output, err
	}
	return securedir.CreateNextFile(prefix+"-"+now.UTC().Format("20060102T150405Z"), ".tar.gz", serviceDirs())
}

// inCertsOf reports whether file is in dataDir's certificate directory, which the
// archive takes. A link in there to a file elsewhere is not: the archive leaves it out.
func inCertsOf(dataDir, file string) bool {
	certs, certsErr := filepath.EvalSymlinks(filepath.Join(dataDir, certDirName))
	target, fileErr := filepath.EvalSymlinks(file)
	if certsErr != nil || fileErr != nil {
		return false
	}
	rel, err := filepath.Rel(certs, target)
	return err == nil && filepath.IsLocal(rel)
}

// writeBackup creates the archive as the operator who ran the command, then
// reads the state as the service account, so that neither the instance lock
// nor SQLite's files are ever created as root in the service's directory.
func writeBackup(ctx context.Context, output string) (dataDir, archive string, err error) {
	dataDir, err = resolveDataDir()
	if err != nil {
		return "", "", err
	}
	if err = update.CheckState(updatepolicy.Product(), dataDir); err != nil {
		return "", "", err
	}
	// Refuse a running daemon before the archive exists: once the process is
	// the service account it may not remove a file root created. The lock
	// taken later stays the real guard; this only spares the empty file.
	if holder, running, probeErr := instance.Probe(dataDir); probeErr == nil && running {
		held := &instance.HeldError{Dir: dataDir, PID: holder.PID, Port: holder.Port}
		return "", "", fmt.Errorf("%w; stop the trellisd service first", held)
	}
	file, archive, err := createArchive(output, "trellis-backup", time.Now())
	if err != nil {
		return "", "", fmt.Errorf("create the archive: %w", err)
	}
	defer func() {
		if err == nil {
			return
		}
		// Emptied through the open file first: once the process is the
		// service account it may not be allowed to remove it, and a truncated
		// backup must never pass for a complete one.
		_ = file.Truncate(0)
		_ = file.Close()
		if removeErr := os.Remove(archive); removeErr != nil {
			err = fmt.Errorf("%w (remove the empty %s)", err, archive)
		}
	}()
	if err = becomeServiceAccount(dataDir); err != nil {
		return "", archive, err
	}
	if err = backupState(ctx, dataDir, file, archiveLimits()); err != nil {
		return "", archive, err
	}
	if err = file.Close(); err != nil {
		return "", archive, fmt.Errorf("close the archive: %w", err)
	}
	return dataDir, archive, nil
}

// backupState writes the state under dataDir into w. Entries come in lexical
// order and carry no time or owner, so unchanged state archives identically.
func backupState(ctx context.Context, dataDir string, w io.Writer, lim supportbundle.Limits) error {
	root, err := openDataDir(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	lock, err := holdDataDir(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	removeLeftovers(root)
	// Again, now that no updater replaces the data under this process.
	if err = update.CheckState(updatepolicy.Product(), dataDir); err != nil {
		return err
	}

	// Even its size is out of an administrator's reach when the Windows
	// service keeps the TLS key to itself.
	if err = securedir.EnableBackupPrivileges(); err != nil {
		return err
	}
	names, err := liveState(root)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return fmt.Errorf("%w in %s", errNothingToBackUp, dataDir)
	}

	// The database is archived from a copy SQLite makes, never read as a file:
	// a log an unclean stop left beside it holds writes the file lacks.
	sources := make(map[string]string, len(names))
	for _, name := range names {
		sources[name] = name
	}
	if _, ok := sources[survey.DatabaseName]; ok {
		snapshot := backupScratch + rand.Text()
		defer func() { _ = root.Remove(snapshot) }()
		err = survey.Snapshot(ctx,
			filepath.Join(root.Name(), survey.DatabaseName), filepath.Join(root.Name(), snapshot))
		if err != nil {
			return err
		}
		sources[survey.DatabaseName] = snapshot
	}
	if err = checkLimits(root, names, sources, lim); err != nil {
		return err
	}
	if err = checkLive(root, names); err != nil {
		return err
	}

	manifest, err := json.Marshal(backupManifest{Format: backupFormat})
	if err != nil {
		return fmt.Errorf("render %s: %w", manifestName, err)
	}
	backup := supportbundle.NewBackup(w)
	if err = backup.Add(manifestName, append(manifest, '\n')); err != nil {
		return err
	}
	for _, name := range names {
		if err = backup.AddFile(name, root, sources[name]); err != nil {
			return err
		}
	}
	return backup.Close()
}

// checkLive runs a [stateCheck] over the live files that a backup would carry.
func checkLive(root *os.Root, names []string) error {
	trust, err := keyTrust(root.Name())
	if err != nil {
		return err
	}
	var check stateCheck
	for _, name := range names {
		if !checked(name) {
			continue
		}
		file, err := securedir.OpenForBackup(root, name)
		if err != nil {
			return fmt.Errorf("open %s: %w", name, err)
		}
		_, err = check.add(name, file)
		if err = errors.Join(err, file.Close()); err != nil {
			return err
		}
	}
	if err = check.run(root, trust); err != nil {
		return fmt.Errorf("%w. If a later version of Trellis wrote it, back up with that version. If it is damaged, "+
			"move it out of %s, start and stop Trellis, which goes on without it, and back up again", err, root.Name())
	}
	return nil
}

// checkLimits refuses, before anything is written, state that a restore would
// refuse: a backup that cannot be restored is worse than none.
func checkLimits(root *os.Root, names []string, sources map[string]string, lim supportbundle.Limits) error {
	// The manifest is a member too.
	if len(names) >= lim.Entries {
		return fmt.Errorf("the state is %d files, more than the %d a restore accepts", len(names), lim.Entries-1)
	}
	var total int64
	for _, name := range names {
		info, err := root.Lstat(sources[name])
		if err != nil {
			return fmt.Errorf("inspect %s: %w", name, err)
		}
		if info.Size() > lim.EntryBytes {
			return fmt.Errorf("%s is %d bytes, more than the %d a restore accepts", name, info.Size(), lim.EntryBytes)
		}
		if total += info.Size(); total > lim.TotalBytes {
			return fmt.Errorf("the state exceeds the %d bytes a restore accepts", lim.TotalBytes)
		}
	}
	return nil
}

// managed reports whether name, slash-separated and relative to the data
// directory, is part of what a backup carries.
func managed(name string) bool {
	if name == survey.DatabaseName || name == update.SettingsName || unreadSettings(name) {
		return true
	}
	first, _, _ := strings.Cut(name, "/")
	if !slices.Contains(stateDirs, first) || first == name {
		return false
	}
	return !slices.ContainsFunc(strings.Split(name, "/"), hidden)
}

// unreadSettings reports whether name is an update choice that was set aside
// because it could not be read. It can hold what the original does, so a backup
// treats it alike. Only a person removes one.
func unreadSettings(name string) bool {
	return strings.HasPrefix(name, update.SettingsName+fileformat.UnreadMark) && !strings.Contains(name, "/")
}

// hidden names are left alone both ways: the snapshot above and the side
// files a restore stages are hidden, and nothing the daemon keeps is.
func hidden(name string) bool { return strings.HasPrefix(name, ".") }

// liveState lists the managed files present under root, in archive order.
// Links and other non-regular files are skipped, never followed.
func liveState(root *os.Root) ([]string, error) {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the data directory: %w", err)
	}
	single := []string{survey.DatabaseName, update.SettingsName}
	for _, entry := range entries {
		if unreadSettings(entry.Name()) {
			single = append(single, entry.Name())
		}
	}
	var names []string
	for _, name := range single {
		info, err := root.Lstat(name)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return nil, fmt.Errorf("inspect %s: %w", name, err)
		case info.Mode().IsRegular():
			names = append(names, name)
		}
	}
	for _, dir := range stateDirs {
		err := fs.WalkDir(root.FS(), dir, func(name string, entry fs.DirEntry, err error) error {
			switch {
			case errors.Is(err, fs.ErrNotExist) && name == dir:
				return fs.SkipAll
			case err != nil:
				return err
			case hidden(path.Base(name)) && entry.IsDir():
				return fs.SkipDir
			case entry.Type().IsRegular() && managed(name):
				names = append(names, name)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", dir, err)
		}
	}
	slices.Sort(names)
	return names, nil
}

// restoreCommand runs `trellisd restore` and returns the exit code.
func restoreCommand(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("trellisd restore", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = fmt.Fprint(flags.Output(), restoreUsage) }
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(stdout)
			flags.Usage()
			return exitOK
		}
		return exitUsage
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "trellisd restore: name exactly one archive")
		return exitUsage
	}

	dataDir, changes, surveysOnly, err := readBackup(ctx, flags.Arg(0))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "trellisd restore: %v\n", err)
		return exitFailure
	}
	_, _ = fmt.Fprintf(stdout, "State in %s restored from %s:\n", dataDir, flags.Arg(0))
	for _, change := range changes {
		_, _ = fmt.Fprintf(stdout, "  %s\n", change)
	}
	if surveysOnly {
		_, _ = fmt.Fprintln(stdout, "To go back to an older version, install it before you start Trellis: "+
			"the later version would change the surveys again. If it is installed already, start Trellis.")
		return exitOK
	}
	_, _ = fmt.Fprintln(stdout, "Start trellisd, then sign in again: every earlier session has ended.")
	return exitOK
}

// readBackup opens the archive as the operator who ran the command, whose
// file it is, then restores as the service account, so every file it writes
// is one the service can open. surveysOnly reports the copy an update keeps.
func readBackup(ctx context.Context, archive string) (dataDir string, changes []string, surveysOnly bool, err error) {
	dataDir, err = resolveDataDir()
	if err != nil {
		return "", nil, false, err
	}
	file, err := os.Open(archive)
	if err != nil {
		return "", nil, false, fmt.Errorf("open the archive: %w", err)
	}
	defer func() { _ = file.Close() }()
	body := bufio.NewReader(file)
	if surveysOnly = isDatabase(body); surveysOnly {
		if err = refuseSideFiles(archive); err != nil {
			return "", nil, false, err
		}
	}
	// Before this process is the service account, which cannot read the record of
	// an update. Finishing one would replace what is restored here.
	if err = refuseUnsettled(dataDir); err != nil {
		return "", nil, false, err
	}
	if err = becomeServiceAccount(dataDir); err != nil {
		return "", nil, false, err
	}
	changes, err = restoreState(ctx, body, dataDir, archiveLimits())
	return dataDir, changes, surveysOnly, err
}

// refuseSideFiles refuses a database that was in use: what its journal or
// write-ahead log holds is not in the file. The copy an update keeps has none.
func refuseSideFiles(database string) error {
	for _, suffix := range []string{"-wal", "-journal"} {
		_, err := os.Lstat(database + suffix)
		if err == nil {
			return fmt.Errorf("%s has %s beside it, so it is not a whole copy; give the copy that the update kept, or a backup",
				database, filepath.Base(database)+suffix)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("look beside the database: %w", err)
		}
	}
	return nil
}

// restoreState replaces the managed state under dataDir with the archive in
// r and describes each file it restored or removed. Every member is staged
// before any live file changes, and the change is undone if a step fails.
func restoreState(ctx context.Context, r io.Reader, dataDir string, lim supportbundle.Limits) (changes []string, err error) {
	root, err := openDataDir(dataDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	lock, err := holdDataDir(dataDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = lock.Release() }()
	removeLeftovers(root)
	// Again, for what the service account can see: readBackup asked for all of it
	// before the process became that account.
	if err = update.CheckState(updatepolicy.Product(), dataDir); err != nil {
		return nil, err
	}

	trust, err := keyTrust(dataDir)
	if err != nil {
		return nil, err
	}
	var swap supportbundle.Swap
	defer swap.Abort()
	var restored []string
	var check stateCheck
	sawManifest := false
	stage := func(entry supportbundle.Entry) error {
		if !sawManifest {
			sawManifest = true
			return checkManifest(entry)
		}
		if !managed(entry.Name) {
			return fmt.Errorf("%w: %s is not part of a Trellis backup", supportbundle.ErrArchive, entry.Name)
		}
		restored = append(restored, entry.Name)
		if entry.Name == survey.DatabaseName {
			return stageSurveys(ctx, root, &swap, entry.Name, entry.Body)
		}
		content := entry.Body
		if checked(entry.Name) {
			var addErr error
			if content, addErr = check.add(entry.Name, entry.Body); addErr != nil {
				return fmt.Errorf("%w: %w", supportbundle.ErrArchive, addErr)
			}
		}
		if entry.Name == keyName {
			return swap.WriteKey(root, entry.Name, content, trust)
		}
		return swap.Write(root, entry.Name, content, restoredMode(entry.Name))
	}
	body := bufio.NewReader(r)
	// The surveys alone: the account and the certificate that are not in it
	// must not be taken for removed ones.
	surveysOnly := isDatabase(body)
	if surveysOnly {
		restored = []string{survey.DatabaseName}
		err = stageSurveys(ctx, root, &swap, survey.DatabaseName, body)
	} else {
		err = supportbundle.Read(body, lim, stage)
		if err == nil {
			if err = check.run(root, trust); err != nil {
				err = fmt.Errorf("%w. Restore it with the version that wrote it, or use another backup", err)
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if len(restored) == 0 {
		return nil, errEmptyArchive
	}

	var live []string
	if !surveysOnly {
		if live, err = liveState(root); err != nil {
			return nil, err
		}
	}
	changes = make([]string, 0, len(restored)+1)
	for _, name := range restored {
		changes = append(changes, "restored "+name)
	}
	if surveysOnly {
		kept, undo, keepErr := keepReplaced(ctx, root)
		if keepErr != nil {
			return nil, keepErr
		}
		if kept != "" {
			changes = append(changes, "kept the replaced surveys as "+kept)
		}
		defer func() {
			if err != nil {
				undo()
			}
		}()
	}
	for _, name := range append(live, surveyJournals...) {
		if slices.Contains(restored, name) || unreadSettings(name) {
			continue
		}
		if _, statErr := root.Lstat(name); errors.Is(statErr, fs.ErrNotExist) {
			continue
		}
		if err = swap.Remove(root, name); err != nil {
			return nil, err
		}
		changes = append(changes, "removed "+name)
	}
	if err = swap.Commit(); err != nil {
		return nil, err
	}
	return changes, nil
}

// keepReplaced gives the live survey database a second name, so that what was
// surveyed since the copy that takes its place is not lost with it. It is a
// link: the database may be too large to copy, or be from a later version.
// Counting settles a journal an unclean stop left, so that the one file is
// whole and can be restored; so does moving in the log of a later version, for
// which the administrator has asked by now. That stays so if a later step of the
// restore fails: the database then holds everything, without a log. One that
// cannot be read keeps its journal.
func keepReplaced(ctx context.Context, root *os.Root) (kept string, undo func(), err error) {
	kept = "surveys-replaced-" + time.Now().UTC().Format("20060102T150405.000Z") + ".db"
	var linked []string
	undo = func() {
		for _, name := range linked {
			_ = root.Remove(name)
		}
	}
	suffixes := []string{"", "-wal"}
	live := filepath.Join(root.Name(), survey.DatabaseName)
	_, countErr := survey.Count(ctx, live)
	if _, newer := errors.AsType[*survey.NewerError](countErr); newer {
		if err = survey.MergeLog(ctx, live); err != nil {
			return "", nil, fmt.Errorf("the surveys of a later version could not be made one file, and nothing was restored. "+
				"%s and %s are kept; they belong together: %w",
				live, live+"-wal", err)
		}
	} else if countErr != nil {
		suffixes = append(suffixes, "-journal")
	}
	for _, suffix := range suffixes {
		err = root.Link(survey.DatabaseName+suffix, kept+suffix)
		switch {
		case err == nil:
			linked = append(linked, kept+suffix)
		case errors.Is(err, fs.ErrNotExist) && suffix == "":
			return "", undo, nil
		case !errors.Is(err, fs.ErrNotExist):
			undo()
			return "", nil, fmt.Errorf("keep the surveys that are replaced: %w", err)
		}
	}
	return kept, undo, nil
}

// databaseHeader starts every SQLite file, and no archive.
const databaseHeader = "SQLite format 3\x00"

// isDatabase reports whether r is a survey database rather than an archive.
func isDatabase(r *bufio.Reader) bool {
	head, err := r.Peek(len(databaseHeader))
	return err == nil && string(head) == databaseHeader
}

// checkManifest reads the archive's first member and refuses a format this
// build does not write.
func checkManifest(entry supportbundle.Entry) error {
	if entry.Name != manifestName {
		return fmt.Errorf("%w: it does not start with %s, so it is not a Trellis backup",
			supportbundle.ErrArchive, manifestName)
	}
	var manifest backupManifest
	if err := json.NewDecoder(io.LimitReader(entry.Body, maxManifestBytes)).Decode(&manifest); err != nil {
		return fmt.Errorf("%w: unreadable %s: %w", supportbundle.ErrArchive, manifestName, err)
	}
	if manifest.Format != backupFormat {
		return fmt.Errorf("%w: backup format %d, and this Trellis reads format %d; use the version that wrote it",
			supportbundle.ErrArchive, manifest.Format, backupFormat)
	}
	return nil
}

// stageSurveys stages the survey database in body once SQLite has read it as
// one this build can open. It is written to a hidden file first because the
// swap does not say where it stages.
func stageSurveys(ctx context.Context, root *os.Root, swap *supportbundle.Swap, name string, body io.Reader) error {
	scratch := restoreScratch + rand.Text()
	defer func() { _ = root.Remove(scratch) }()
	file, err := root.OpenFile(scratch, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("stage %s: %w", name, err)
	}
	defer func() { _ = file.Close() }()
	if _, err = io.Copy(file, body); err != nil {
		return fmt.Errorf("stage %s: %w", name, err)
	}
	if err = survey.Verify(ctx, filepath.Join(root.Name(), scratch)); err != nil {
		return fmt.Errorf("%w: %s: %w", supportbundle.ErrArchive, name, err)
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("stage %s: %w", name, err)
	}
	return swap.Write(root, name, file, restoredMode(name))
}

// openDataDir opens the data directory as an [os.Root] without following a
// link at its own name: the root is opened on the parent and the base name is
// checked with Lstat. It never creates the directory, as the instance lock
// would: naming one the daemon does not use is a mistake to report.
func openDataDir(dataDir string) (*os.Root, error) {
	absolute, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", dataDir, err)
	}
	parent, err := os.OpenRoot(filepath.Dir(absolute))
	if err != nil {
		return nil, fmt.Errorf("open the parent of %s: %w", dataDir, err)
	}
	defer func() { _ = parent.Close() }()

	info, err := parent.Lstat(filepath.Base(absolute))
	switch {
	case err != nil:
		return nil, fmt.Errorf("data directory %s: %w", dataDir, err)
	case info.Mode()&fs.ModeSymlink != 0:
		return nil, fmt.Errorf("data directory %s is a symbolic link; name the directory itself", dataDir)
	case !info.IsDir():
		return nil, fmt.Errorf("data directory %s is not a directory", dataDir)
	}
	root, err := parent.OpenRoot(filepath.Base(absolute))
	if err != nil {
		return nil, fmt.Errorf("open data directory: %w", err)
	}
	return root, nil
}

// refuseUnsettled is updatepolicy.RefuseUnsettled under the service's trust.
func refuseUnsettled(dataDir string) error {
	trust, err := readerTrust(dataDir)
	if err != nil {
		return err
	}
	return updatepolicy.RefuseUnsettled(dataDir, trust)
}

// holdDataDir takes the lock the daemon holds for its whole life. A copy taken
// under a running daemon is not a backup, and a restore under one replaces
// files it has open.
func holdDataDir(dataDir string) (*instance.Lock, error) {
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		if held, ok := errors.AsType[*instance.HeldError](err); ok {
			return nil, fmt.Errorf("%w; stop the trellisd service first", held)
		}
		return nil, err
	}
	return lock, nil
}
