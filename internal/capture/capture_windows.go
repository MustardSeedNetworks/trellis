// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package capture

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/MustardSeedNetworks/roots/pkg/dot11"
	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// nativeWifiScanner reads the host adapter through the Native Wifi API in
// wlanapi.dll.
//
// Pure Go: the calls go through golang.org/x/sys/windows rather than cgo, so
// R5's cgo boundary costs Windows nothing (ADR-0006).
//
// Windows 11 gates WLAN scanning on Location Services, the same way macOS does
// and for the same reason — a visible BSS list locates the machine. Elevation
// does not substitute: measured on Windows 11 26200, a process running as
// nt authority\system with administrator rights still gets ERROR_ACCESS_DENIED
// from WlanScan while the location consent is denied, and netsh says so in as
// many words. Enable it under Privacy & security > Location.
//
// So this is a per-user consent in an interactive session, not a privilege —
// which is why linking capture into the user-session daemon (ADR-0006) is right
// on Windows for the same reason it is on macOS.
type nativeWifiScanner struct {
	// name is the selected interface's GUID, or empty for the first
	// interface the WLAN service reports.
	name string
}

var (
	wlanapi                   = windows.NewLazySystemDLL("wlanapi.dll")
	procWlanOpenHandle        = wlanapi.NewProc("WlanOpenHandle")
	procWlanCloseHandle       = wlanapi.NewProc("WlanCloseHandle")
	procWlanEnumInterfaces    = wlanapi.NewProc("WlanEnumInterfaces")
	procWlanScan              = wlanapi.NewProc("WlanScan")
	procWlanGetNetworkBssList = wlanapi.NewProc("WlanGetNetworkBssList")
	procWlanRegisterNotif     = wlanapi.NewProc("WlanRegisterNotification")
	procWlanFreeMemory        = wlanapi.NewProc("WlanFreeMemory")
	procWlanQueryInterface    = wlanapi.NewProc("WlanQueryInterface")
)

const (
	// wlanClientVersion 2 is the Vista-and-later API. Version 1 is the XP
	// behaviour, which reports a different notification set.
	wlanClientVersion = 2

	// dot11BSSTypeAny asks for infrastructure and ad-hoc BSSs alike, so a
	// survey does not silently omit peer-to-peer networks sharing the channel.
	dot11BSSTypeAny = 3

	notificationSourceACM = 0x00000008
	acmScanComplete       = 7
	acmScanFail           = 8

	// wlanIntfOpcodeCurrentConnection asks WlanQueryInterface for the
	// WLAN_CONNECTION_ATTRIBUTES of the interface's current association.
	wlanIntfOpcodeCurrentConnection = 7
	wlanInterfaceStateConnected     = 1

	// kHzPerMHz converts WLAN_BSS_ENTRY's centre frequency, which Windows
	// reports in kHz where every other platform uses MHz.
	kHzPerMHz = 1000
)

// scanTimeout bounds the wait for a scan-complete notification. Microsoft
// documents the scan as finishing within four seconds; past this the radio is
// not coming back and reporting that beats blocking a survey.
const scanTimeout = 20 * time.Second

// dot11SSID mirrors DOT11_SSID.
type dot11SSID struct {
	Length uint32
	SSID   [32]byte
}

// wlanRateSet mirrors WLAN_RATE_SET.
type wlanRateSet struct {
	RateSetLength uint32
	RateSet       [126]uint16
}

// wlanBSSEntry mirrors WLAN_BSS_ENTRY. The blank fields are C's alignment
// padding, written out because Go would otherwise lay the struct out
// differently and every field after the first gap would be read from the wrong
// offset. TestWLANBSSEntryLayout pins them.
type wlanBSSEntry struct {
	SSID                  dot11SSID
	PhyID                 uint32
	BSSID                 [6]byte
	_                     [2]byte
	BSSType               uint32
	BSSPhyType            uint32
	RSSI                  int32
	LinkQuality           uint32
	InRegDomain           byte
	_                     [1]byte
	BeaconPeriod          uint16
	_                     [4]byte
	Timestamp             uint64
	HostTimestamp         uint64
	CapabilityInformation uint16
	_                     [2]byte
	ChCenterFrequency     uint32
	RateSet               wlanRateSet
	IeOffset              uint32
	IeSize                uint32
}

// wlanInterfaceInfo mirrors WLAN_INTERFACE_INFO.
type wlanInterfaceInfo struct {
	InterfaceGUID        windows.GUID
	InterfaceDescription [256]uint16
	State                uint32
}

// wlanConnectionAttributes mirrors the leading fields of
// WLAN_CONNECTION_ATTRIBUTES, through the joined BSSID. Only this prefix is
// read, and only from a buffer wlanapi reports as at least this long.
// TestWLANConnectionAttributesLayout pins the offsets.
type wlanConnectionAttributes struct {
	State          uint32
	ConnectionMode uint32
	ProfileName    [256]uint16
	SSID           dot11SSID
	BSSType        uint32
	BSSID          [6]byte
}

// wlanNotificationData mirrors WLAN_NOTIFICATION_DATA.
type wlanNotificationData struct {
	NotificationSource uint32
	NotificationCode   uint32
	InterfaceGUID      windows.GUID
	DataSize           uint32
	Data               uintptr
}

// Waiters for scan-complete notifications, keyed by a token handed to the
// callback as its context. A callback cannot close over Go state, so the token
// is how it finds the scan that is waiting.
var (
	waitersMu sync.Mutex
	waiters   = map[uintptr]chan uint32{}
	nextToken atomic.Uintptr
)

// scanCallback is invoked by wlanapi on its own thread when an ACM event
// fires. It must do nothing but hand the code to the waiting scan.
var scanCallback = syscall.NewCallback(func(data *wlanNotificationData, context uintptr) uintptr {
	if data == nil || data.NotificationSource != notificationSourceACM {
		return 0
	}
	if data.NotificationCode != acmScanComplete && data.NotificationCode != acmScanFail {
		return 0
	}

	waitersMu.Lock()
	ch, ok := waiters[context]
	waitersMu.Unlock()
	if !ok {
		return 0
	}

	// Non-blocking: the scan takes the first event and stops listening, and
	// wlanapi's thread must never block on Go code.
	select {
	case ch <- data.NotificationCode:
	default:
	}
	return 0
})

// New returns the capture backend on the interface whose GUID is name, or on
// the first one the WLAN service reports when name is empty, failing if the
// host has no such interface.
func New(name string) (Scanner, error) {
	handle, err := openHandle()
	if err != nil {
		return nil, err
	}
	defer closeHandle(handle)

	if _, err := wlanInterface(handle, name); err != nil {
		return nil, err
	}
	return nativeWifiScanner{name: name}, nil
}

// Adapters lists the interfaces the WLAN service reports, named by GUID: the
// description is what an operator recognises, but it is not unique, and two
// identical USB adapters would otherwise be one name.
func Adapters() ([]Adapter, error) {
	handle, err := openHandle()
	if err != nil {
		return nil, err
	}
	defer closeHandle(handle)

	infos, err := wlanInterfaces(handle)
	if err != nil {
		return nil, err
	}
	adapters := make([]Adapter, 0, len(infos))
	for i, info := range infos {
		adapters = append(adapters, Adapter{
			Name:         info.InterfaceGUID.String(),
			Label:        windows.UTF16ToString(info.InterfaceDescription[:]),
			AutoDetected: i == 0,
			Modes:        []Mode{ModeScan},
		})
	}
	return adapters, nil
}

// Authorize has nothing to ask for. Windows does gate scanning, on the Location
// Services consent described above, but that consent is granted in Settings by
// the signed-in user and no API asks for it on their behalf — so readiness is
// only knowable from a real [Scanner.Scan], which is where the caller learns it
// (#152).
func Authorize() error { return nil }

// Scan implements [Scanner].
//
// The interface is resolved on every scan rather than cached at construction,
// so a USB adapter plugged in after trellisd started is picked up without a
// restart — which is how survey adapters are actually used.
func (s nativeWifiScanner) Scan(ctx context.Context) (wifi.Sweep, error) {
	if err := ctx.Err(); err != nil {
		return wifi.Sweep{}, err
	}

	handle, err := openHandle()
	if err != nil {
		return wifi.Sweep{}, err
	}
	defer closeHandle(handle)

	info, err := wlanInterface(handle, s.name)
	if err != nil {
		return wifi.Sweep{}, err
	}

	guid := info.InterfaceGUID
	if err := scanAndWait(ctx, handle, guid); err != nil {
		return wifi.Sweep{}, err
	}
	networks, err := bssList(handle, guid)
	if err != nil {
		return wifi.Sweep{}, err
	}

	// Native Wifi reports the association through WlanQueryInterface, not on
	// the BSS list (#294). It gives signal only as a 0-100 quality, not dBm,
	// so a joined BSS the sweep missed is left unmarked rather than appended
	// with a signal nobody measured.
	if bssid, ok := joinedBSSID(handle, guid); ok {
		markAssociated(networks, bssid)
	}
	return wifi.Sweep{Networks: networks, Receiver: receiverOf(info)}, nil
}

// joinedBSSID returns the BSSID this interface is associated with. Not being
// associated is a survey laptop's ordinary state, and WlanQueryInterface
// answers it with ERROR_INVALID_STATE, so every failure here means "none"
// rather than failing a scan that already succeeded.
func joinedBSSID(handle windows.Handle, guid windows.GUID) (string, bool) {
	var size uint32
	var data unsafe.Pointer
	ret, _, _ := procWlanQueryInterface.Call(
		uintptr(handle), uintptr(unsafe.Pointer(&guid)),
		uintptr(wlanIntfOpcodeCurrentConnection), 0,
		uintptr(unsafe.Pointer(&size)),
		uintptr(unsafe.Pointer(&data)),
		0,
	)
	if ret != 0 {
		return "", false
	}
	defer freeMemory(data)

	if uintptr(size) < unsafe.Sizeof(wlanConnectionAttributes{}) {
		return "", false
	}
	attrs := (*wlanConnectionAttributes)(data)
	if attrs.State != wlanInterfaceStateConnected {
		return "", false
	}
	return net.HardwareAddr(attrs.BSSID[:]).String(), true
}

// openHandle opens a WLAN client handle and checks the service negotiated the
// version whose behaviour this code is written against.
func openHandle() (windows.Handle, error) {
	var negotiated uint32
	var handle windows.Handle

	ret, _, _ := procWlanOpenHandle.Call(
		uintptr(wlanClientVersion), 0,
		uintptr(unsafe.Pointer(&negotiated)),
		uintptr(unsafe.Pointer(&handle)),
	)
	if ret != 0 {
		// ERROR_SERVICE_NOT_ACTIVE means the WLAN AutoConfig service is
		// stopped, which is a host with Wi-Fi turned off rather than one
		// without a radio, but neither can survey.
		return 0, fmt.Errorf("capture: open WLAN handle: %w", windows.Errno(ret))
	}
	return handle, nil
}

func closeHandle(handle windows.Handle) {
	_, _, _ = procWlanCloseHandle.Call(uintptr(handle), 0)
}

// wlanInterfaces lists the Wi-Fi interfaces the WLAN service reports.
func wlanInterfaces(handle windows.Handle) ([]wlanInterfaceInfo, error) {
	// Held as unsafe.Pointer rather than uintptr throughout: wlanapi owns this
	// memory, and a uintptr that is converted back to a pointer later is a
	// misuse go vet rejects, correctly.
	var list unsafe.Pointer
	ret, _, _ := procWlanEnumInterfaces.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&list)))
	if ret != 0 {
		return nil, fmt.Errorf("capture: enumerate WLAN interfaces: %w", windows.Errno(ret))
	}
	defer freeMemory(list)

	// WLAN_INTERFACE_INFO_LIST is two DWORDs followed by the array. The
	// entries are copied out before the list is freed.
	const interfacesOffset = 8
	count := *(*uint32)(list)
	infos := make([]wlanInterfaceInfo, count)
	for i := range infos {
		infos[i] = *(*wlanInterfaceInfo)(unsafe.Add(list, interfacesOffset+uintptr(i)*unsafe.Sizeof(wlanInterfaceInfo{})))
	}
	return infos, nil
}

// wlanInterface returns the interface named name, or of the first
// one the WLAN service reports when name is empty.
func wlanInterface(handle windows.Handle, name string) (wlanInterfaceInfo, error) {
	infos, err := wlanInterfaces(handle)
	if err != nil {
		return wlanInterfaceInfo{}, err
	}
	for _, info := range infos {
		if name == "" || info.InterfaceGUID.String() == name {
			return info, nil
		}
	}
	if name != "" {
		return wlanInterfaceInfo{}, fmt.Errorf("%w: %s is not a Wi-Fi interface", ErrNoInterface, name)
	}
	return wlanInterfaceInfo{}, ErrNoInterface
}

// scanAndWait asks the radio to sweep and waits for the service to say it
// finished.
func scanAndWait(ctx context.Context, handle windows.Handle, guid windows.GUID) error {
	token := nextToken.Add(1)
	done := make(chan uint32, 1)

	waitersMu.Lock()
	waiters[token] = done
	waitersMu.Unlock()
	defer func() {
		waitersMu.Lock()
		delete(waiters, token)
		waitersMu.Unlock()
	}()

	// Registered before scanning: a sweep over cached channels can finish
	// quickly, and a registration made afterwards would miss the notification
	// and wait out the whole timeout.
	var previous uint32
	ret, _, _ := procWlanRegisterNotif.Call(
		uintptr(handle), uintptr(notificationSourceACM), 0,
		scanCallback, token, 0,
		uintptr(unsafe.Pointer(&previous)),
	)
	if ret != 0 {
		return fmt.Errorf("capture: subscribe to scan notifications: %w", windows.Errno(ret))
	}

	ret, _, _ = procWlanScan.Call(uintptr(handle), uintptr(unsafe.Pointer(&guid)), 0, 0, 0)
	if ret != 0 {
		return fmt.Errorf("capture: trigger scan: %w", windows.Errno(ret))
	}

	timeout := time.NewTimer(scanTimeout)
	defer timeout.Stop()

	select {
	case code := <-done:
		if code == acmScanFail {
			// The radio refused the sweep — busy, or the interface went down
			// mid-scan. Whatever it saw before that is still in the list.
			return nil
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-timeout.C:
		return fmt.Errorf("capture: scan did not finish within %s", scanTimeout)
	}
}

// bssList reads every BSS the last scan saw.
func bssList(handle windows.Handle, guid windows.GUID) ([]wifi.ScannedNetwork, error) {
	var list unsafe.Pointer
	ret, _, _ := procWlanGetNetworkBssList.Call(
		uintptr(handle), uintptr(unsafe.Pointer(&guid)),
		0, uintptr(dot11BSSTypeAny), 0, 0,
		uintptr(unsafe.Pointer(&list)),
	)
	if ret != 0 {
		return nil, fmt.Errorf("capture: read scan results: %w", windows.Errno(ret))
	}
	defer freeMemory(list)

	// WLAN_BSS_LIST is dwTotalSize + dwNumberOfItems, then an 8-aligned array.
	const entriesOffset = 8
	count := *(*uint32)(unsafe.Add(list, 4))

	seen := time.Now().UTC()
	networks := make([]wifi.ScannedNetwork, 0, count)
	for i := range count {
		entry := (*wlanBSSEntry)(unsafe.Add(list,
			entriesOffset+uintptr(i)*unsafe.Sizeof(wlanBSSEntry{})))
		networks = append(networks, networkFromEntry(entry, seen))
	}
	return networks, nil
}

// networkFromEntry maps one WLAN_BSS_ENTRY onto Trellis's scan model.
//
// The IE blob is addressed as an offset from the entry itself, not as a
// pointer into the allocation.
func networkFromEntry(entry *wlanBSSEntry, seen time.Time) wifi.ScannedNetwork {
	var ies []byte
	if entry.IeSize > 0 {
		ies = unsafe.Slice(
			(*byte)(unsafe.Add(unsafe.Pointer(entry), entry.IeOffset)),
			entry.IeSize,
		)
	}
	freqMHz := int(entry.ChCenterFrequency / kHzPerMHz)
	advertised := dot11.ParseBSS(ies, entry.CapabilityInformation, freqMHz)

	// The SSID is in the entry directly as well as in the IEs. The IE is the
	// one that distinguishes a hidden network from an empty name, so it wins;
	// the struct field is the fallback for a driver that omits the element.
	ssid := advertised.SSID
	if ssid == "" && entry.SSID.Length > 0 && entry.SSID.Length <= uint32(len(entry.SSID.SSID)) {
		ssid = string(entry.SSID.SSID[:entry.SSID.Length])
	}

	band, channel := dot11.BandAndChannel(freqMHz)
	width := advertised.ChannelWidthMHz

	return wifi.ScannedNetwork{
		SSID:         ssid,
		BSSID:        net.HardwareAddr(entry.BSSID[:]).String(),
		Signal:       int(entry.RSSI),
		Channel:      channel,
		Frequency:    freqMHz,
		Security:     securityLabel(advertised.Protection),
		ChannelWidth: width,
		// Native Wifi reports no noise measurement, so NoiseFloor and SNR
		// stay absent; see snrFor.
		HTMode:   htModeForWidth(width),
		IsDFS:    band == dot11.Band5GHz && isDFSChannel(channel),
		LastSeen: seen,

		// Associated is set by Scan, from WlanQueryInterface.
		ChannelUtilization: channelUtilization(advertised),
	}
}

func freeMemory(p unsafe.Pointer) {
	if p != nil {
		_, _, _ = procWlanFreeMemory.Call(uintptr(p))
	}
}
