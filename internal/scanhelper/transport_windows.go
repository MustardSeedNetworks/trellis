// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package scanhelper

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The transport is an AF_UNIX socket, which Windows has had since 1803 and Go
// serves with deadlines. Who may connect is the socket file's DACL, and each
// end learns the other's process ID from the socket itself, which is what the
// checks below judge: never anything the peer says about itself.

// HelperExe is the helper's file name in the install directory.
const HelperExe = "trellis-scanhelper.exe"

// sioAFUnixGetPeerPID is SIO_AF_UNIX_GETPEERPID: _WSAIOR(IOC_VENDOR, 256).
const sioAFUnixGetPeerPID = 0x58000100

// SocketPath is the service's socket, in the run directory install.ps1
// creates under %ProgramData%\Trellis.
func SocketPath() (string, error) {
	programData, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return "", fmt.Errorf("resolve ProgramData: %w", err)
	}
	return filepath.Join(programData, "Trellis", "run", "scan.sock"), nil
}

// InstalledHelper is the one helper executable the service admits.
func InstalledHelper() (string, error) {
	programFiles, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return "", fmt.Errorf("resolve Program Files: %w", err)
	}
	return filepath.Join(programFiles, "Trellis", HelperExe), nil
}

// Listen opens the service's socket, replacing one a stopped service left.
// The socket inherits its DACL from the run directory install.ps1 secures:
// SYSTEM and Administrators, and read and write for interactive users, which
// connecting takes on Windows.
func Listen(ctx context.Context, path string) (net.Listener, error) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("remove the old scan helper socket: %w", err)
	}
	var lc net.ListenConfig
	return lc.Listen(ctx, "unix", path)
}

// Dial connects a helper to the service's socket.
func Dial(ctx context.Context) (net.Conn, error) {
	path, err := SocketPath()
	if err != nil {
		return nil, err
	}
	var d net.Dialer
	return d.DialContext(ctx, "unix", path)
}

// VerifyHelper admits a connection only from the installed helper running in
// the active console session: the user at the machine, whose Location consent
// a scan depends on.
func VerifyHelper(conn net.Conn) error {
	pid, err := peerPID(conn)
	if err != nil {
		return err
	}
	want, err := InstalledHelper()
	if err != nil {
		return err
	}
	image, err := processImage(pid)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Clean(image), filepath.Clean(want)) {
		return fmt.Errorf("process %d is %s, not %s", pid, image, want)
	}
	var session uint32
	if err := windows.ProcessIdToSessionId(pid, &session); err != nil {
		return fmt.Errorf("read process %d's session: %w", pid, err)
	}
	if console := windows.WTSGetActiveConsoleSessionId(); session != console {
		return fmt.Errorf("process %d runs in session %d, not the console session %d", pid, session, console)
	}
	return nil
}

// VerifyService admits a server only if it runs as SYSTEM, so a user who
// reaches the socket path first cannot collect another user's scans.
func VerifyService(conn net.Conn) error {
	pid, err := peerPID(conn)
	if err != nil {
		return err
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return fmt.Errorf("open process %d: %w", pid, err)
	}
	defer func() { _ = windows.CloseHandle(process) }()
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return fmt.Errorf("open process %d's token: %w", pid, err)
	}
	defer func() { _ = token.Close() }()
	user, err := token.GetTokenUser()
	if err != nil {
		return fmt.Errorf("read process %d's account: %w", pid, err)
	}
	if !user.User.Sid.IsWellKnown(windows.WinLocalSystemSid) {
		return fmt.Errorf("process %d runs as %s, not SYSTEM", pid, user.User.Sid)
	}
	return nil
}

func peerPID(conn net.Conn) (uint32, error) {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return 0, fmt.Errorf("not a unix socket: %T", conn)
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var pid uint32
	var ioctlErr error
	if err := raw.Control(func(fd uintptr) {
		var returned uint32
		ioctlErr = windows.WSAIoctl(windows.Handle(fd), sioAFUnixGetPeerPID, nil, 0,
			(*byte)(unsafe.Pointer(&pid)), uint32(unsafe.Sizeof(pid)), &returned, nil, 0)
	}); err != nil {
		return 0, err
	}
	if ioctlErr != nil {
		return 0, fmt.Errorf("read the peer's process ID: %w", ioctlErr)
	}
	return pid, nil
}

func processImage(pid uint32) (string, error) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", fmt.Errorf("open process %d: %w", pid, err)
	}
	defer func() { _ = windows.CloseHandle(process) }()
	size := uint32(windows.MAX_LONG_PATH)
	buf := make([]uint16, size)
	if err := windows.QueryFullProcessImageName(process, 0, &buf[0], &size); err != nil {
		return "", fmt.Errorf("read process %d's image: %w", pid, err)
	}
	return windows.UTF16ToString(buf[:size]), nil
}
