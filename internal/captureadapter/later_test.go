// SPDX-License-Identifier: BUSL-1.1

package captureadapter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/fileformat"
	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"
)

// A later version changes the grammar of the approvals by a first line that is
// no approval. The whole file is refused then, and stays as it is until the
// administrator approves again.
func TestApprovalsOfALaterVersion(t *testing.T) {
	for name, later := range map[string]string{
		"two words":           "format 2\nwlan1\n",
		"a control character": "format\t2\nwlan1\n",
	} {
		t.Run(name, func(t *testing.T) {
			store := Open(t.TempDir())
			if err := os.WriteFile(store.Path(), []byte(later), 0o600); err != nil {
				t.Fatal(err)
			}
			if got, err := store.Approved(); !errors.Is(err, ifpolicy.ErrMalformed) || len(got) != 0 {
				t.Errorf("Approved = %v, %v; want nothing and ErrMalformed", got, err)
			}
			if _, err := store.Withdraw("wlan1"); !errors.Is(err, ifpolicy.ErrMalformed) {
				t.Errorf("Withdraw = %v, want ErrMalformed", err)
			}
			if got, err := os.ReadFile(store.Path()); err != nil || string(got) != later {
				t.Errorf("the refused file holds %q, %v; want it as it was", got, err)
			}

			if _, err := store.Approve(Entry{"wlan2", scan}); err != nil {
				t.Fatalf("Approve: %v", err)
			}
			if got, err := store.Approved(); err != nil || len(got) != 1 || got[0] != (Entry{"wlan2", scan}) {
				t.Errorf("Approved = %v, %v; want only the new approval", got, err)
			}
			wantAside(t, store.Path(), later)
		})
	}
}

func TestSelectionThatCannotBeRead(t *testing.T) {
	for name, tc := range map[string]struct {
		stored string
		want   error
	}{
		"later":            {`{"format":2,"adapters":["wlan1"]}`, fileformat.ErrNewer},
		"without a number": {"wlan1 monitor\n", fileformat.ErrUnreadable},
		"damaged":          {`{"format":1,"name":`, fileformat.ErrUnreadable},
		"unknown mode":     {`{"format":1,"name":"wlan1","mode":"sideways"}`, ErrMode},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			store, path := Open(dir), filepath.Join(dir, SelectionFile)
			if err := os.WriteFile(path, []byte(tc.stored), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, ok, err := store.Selected(); ok || !errors.Is(err, tc.want) {
				t.Errorf("Selected = %v, %v; want none and %v", ok, err, tc.want)
			}
			if err := store.Select(Entry{"wlan2", monitor}); err != nil {
				t.Fatalf("Select: %v", err)
			}
			if got, ok, err := store.Selected(); err != nil || !ok || got != (Entry{"wlan2", monitor}) {
				t.Errorf("Selected = %v, %v, %v; want the new choice", got, ok, err)
			}
			if !errors.Is(tc.want, ErrMode) {
				wantAside(t, path, tc.stored)
			}

			dir = t.TempDir()
			store, path = Open(dir), filepath.Join(dir, SelectionFile)
			if err := os.WriteFile(path, []byte(tc.stored), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := store.Deselect(); err != nil {
				t.Fatalf("Deselect: %v", err)
			}
			if _, ok, err := store.Selected(); ok || err != nil {
				t.Errorf("Selected after Deselect = %v, %v; want none", ok, err)
			}
			if !errors.Is(tc.want, ErrMode) {
				wantAside(t, path, tc.stored)
			}
		})
	}
}

func wantAside(t *testing.T, path, content string) {
	t.Helper()
	kept, err := filepath.Glob(path + fileformat.UnreadMark + "*")
	if err != nil || len(kept) != 1 {
		t.Fatalf("set aside = %q, %v; want one file", kept, err)
	}
	if got, err := os.ReadFile(kept[0]); err != nil || string(got) != content {
		t.Errorf("the file set aside holds %q, %v; want %q", got, err, content)
	}
}

// The release check updates Trellis from every release that changed a format, and learns of
// a change by itself wherever it can have Trellis write the file. The runners have no Wi-Fi
// adapter, so it writes this one itself.
func TestTheReleaseCheckKnowsTheNumberOfTheSelection(t *testing.T) {
	if selectionFormat.Number != 1 {
		t.Errorf("the selection has format %d: add this release to scripts/release-acceptance/format-releases.txt in the .github repository, "+
			"have choose_adapter in trellis_program.py there still write the old form, and put the new number here", selectionFormat.Number)
	}
}
