// SPDX-License-Identifier: BUSL-1.1

package wifi

// Sweep is one pass over the airspace and the radio that made it.
type Sweep struct {
	Networks []ScannedNetwork
	Receiver Receiver
	// Proven are the bands on which this pass proves silence; nil when whoever
	// made it says nothing about that.
	Proven *ProvenBands
	// Remembered is set when the system made no scan and answered with what an
	// earlier one heard, maybe at another place. That is no reading of this one.
	Remembered bool
}

// Receiver is the adapter a reading was taken with, as far as the system says.
// 802.11 leaves the scale of a signal reading to the maker of the radio, so two
// readings can be compared only when both are known to be from one receiver in
// one mode. Every field may be empty.
type Receiver struct {
	// Name is what the system calls the adapter now. It is no identity: the
	// next adapter plugged in can have the same one.
	Name string `json:"name,omitempty"`
	// Model is what an operator would recognise it by.
	Model string `json:"model,omitempty"`
	// Mode is how it was read: "scan" or "monitor".
	Mode string `json:"mode,omitempty"`
	// Driver, DriverVersion and Firmware can shift the readings of one adapter.
	Driver        string `json:"driver,omitempty"`
	DriverVersion string `json:"driverVersion,omitempty"`
	Firmware      string `json:"firmware,omitempty"`
	// HardwareAddr is the permanent address, never one made up for a
	// connection. Empty when the system gives none: then nothing says which
	// unit of the model it was. It identifies the operator's device, so it is
	// left out of whatever is handed to others.
	HardwareAddr string `json:"-"`
}
