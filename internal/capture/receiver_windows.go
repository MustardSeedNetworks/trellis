// SPDX-License-Identifier: BUSL-1.1

package capture

import (
	"strings"
	"unsafe"

	"github.com/MustardSeedNetworks/roots/pkg/wlanapi"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// netClass lists the network adapters' drivers, one numbered key for each.
const netClass = `SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}`

var procGUIDToLUID = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("ConvertInterfaceGuidToLuid")

// receiverOf describes the adapter behind an interface. What the system does
// not say stays empty: a reading is worth keeping without it.
func receiverOf(iface wlanapi.Interface) wifi.Receiver {
	guid := iface.GUID.String()
	receiver := wifi.Receiver{
		Name:         guid,
		Model:        iface.Description,
		Mode:         string(ModeScan),
		HardwareAddr: hardwareAddress(iface.GUID),
	}
	receiver.Driver, receiver.DriverVersion = driverOf(guid)
	return receiver
}

// hardwareAddress asks for the permanent address: the current one is made up
// when the user has random hardware addresses on.
func hardwareAddress(guid windows.GUID) string {
	var row windows.MibIfRow2
	if status, _, _ := procGUIDToLUID.Call(
		uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&row.InterfaceLuid)),
	); status != 0 {
		return ""
	}
	if err := windows.GetIfEntry2Ex(windows.MibIfEntryNormalWithoutStatistics, &row); err != nil {
		return ""
	}
	length := min(int(row.PhysicalAddressLength), len(row.PermanentPhysicalAddress))
	return permanentAddress(row.PermanentPhysicalAddress[:length])
}

func driverOf(guid string) (name, version string) {
	class, err := registry.OpenKey(registry.LOCAL_MACHINE, netClass, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return "", ""
	}
	defer func() { _ = class.Close() }()
	numbers, err := class.ReadSubKeyNames(-1)
	if err != nil {
		return "", ""
	}
	for _, number := range numbers {
		driver, err := registry.OpenKey(class, number, registry.QUERY_VALUE)
		if err != nil {
			continue // "Properties" is the system's alone
		}
		id, _, _ := driver.GetStringValue("NetCfgInstanceId")
		if strings.EqualFold(id, guid) {
			name, _, _ = driver.GetStringValue("ProviderName")
			version, _, _ = driver.GetStringValue("DriverVersion")
		}
		_ = driver.Close()
		if version != "" {
			return name, version
		}
	}
	return "", ""
}
