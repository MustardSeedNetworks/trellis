package survey

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// Type indicates the type of survey being conducted.
type Type string

// Wi-Fi survey type constants.
const (
	TypePassive    Type = "passive"    // Passive scan (all visible networks)
	TypeActive     Type = "active"     // Active monitoring (current connection)
	TypeThroughput Type = "throughput" // Throughput testing with iperf3
)

// Status indicates the current status of a survey.
type Status string

// Wi-Fi survey status constants.
const (
	StatusCreated    Status = "created"
	StatusInProgress Status = "in_progress"
	StatusPaused     Status = "paused"
	StatusCompleted  Status = "completed"
)

// Test duration constants for throughput surveys.
const (
	// defaultTestDurationSec is how long one direction runs when a survey names
	// no duration. Long enough for TCP to leave slow start and settle, short
	// enough that an operator standing at a point is not there for a minute —
	// the test runs twice, once each way.
	defaultTestDurationSec = 5

	// maxTestDurationSec is the maximum allowed duration for throughput tests in seconds.
	maxTestDurationSec = 60
)

// Wi-Fi frequency band constants.
const (
	// wifi6eMinFrequencyMHz is the minimum frequency in MHz for Wi-Fi 6E band (6 GHz).
	wifi6eMinFrequencyMHz = 5900
)

// FloorPlan contains floor plan image and metadata.
type FloorPlan struct {
	ImageData string  `json:"imageData"` // the image file in base64, see storedPlan
	Width     int     `json:"width"`     // Image width in pixels
	Height    int     `json:"height"`    // Image height in pixels
	ScaleM    float64 `json:"scaleM"`    // Meters per pixel
}

// Outdated reports a plan that an earlier version imported, which stored it as a data
// URL. Nothing reads that form any more.
func (p *FloorPlan) Outdated() bool { return p != nil && strings.HasPrefix(p.ImageData, "data:") }

// Floor represents a single floor in a multi-floor survey.
type Floor struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`  // "Floor 1", "Basement", etc.
	Level     int            `json:"level"` // Numeric level (-1, 0, 1, 2...)
	FloorPlan *FloorPlan     `json:"floorPlan,omitempty"`
	Samples   []*SamplePoint `json:"samples"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`

	// Placements are pixels on this floor's plan, so they live with it rather
	// than with the survey: a survey with several floors has to say which plan
	// each AP sits on (#821).
	APLocations     []APLocation     `json:"apLocations,omitempty"`
	ClientLocations []ClientLocation `json:"clientLocations,omitempty"`
}

// PassiveSample contains data from a passive Wi-Fi scan.
type PassiveSample struct {
	Networks []*wifi.ScannedNetwork `json:"networks"` // All visible APs

	// Aggregated statistics for heatmap visualization
	UniqueSSIDs   int `json:"uniqueSSIDs"`   // Number of unique network names
	UniqueBSSIDs  int `json:"uniqueBSSIDs"`  // Number of unique access points
	APCount2_4    int `json:"apCount2_4"`    // Number of APs on 2.4 GHz band (2400-2500 MHz)
	APCount5      int `json:"apCount5"`      // Number of APs on 5 GHz band (5000-5900 MHz)
	APCount6      int `json:"apCount6"`      // Number of APs on 6 GHz band (5900+ MHz)
	CoChannelAPs  int `json:"coChannelAPs"`  // Number of APs on same channel as strongest AP
	AdjChannelAPs int `json:"adjChannelAPs"` // Number of APs on adjacent channels (±1-2 from strongest)

	// unheard is set in a view of one access point ([Floor.ForBSSID]) where the
	// scan did not hear it. Networks is empty then.
	unheard *unheard
}

// strongest is the network with the strongest signal, nil if none has one.
func (p *PassiveSample) strongest() *wifi.ScannedNetwork {
	var found *wifi.ScannedNetwork
	for _, network := range p.Networks {
		if network.Signal < 0 && (found == nil || network.Signal > found.Signal) {
			found = network
		}
	}
	return found
}

// CalculateAggregations sorts Networks strongest-signal-first and computes the
// aggregated statistics from them. Call it after populating the Networks field,
// on every path that produces a PassiveSample — import and reload alike.
//
// The sort is not cosmetic: Networks[0] is what the heatmap, coverage analysis,
// and report read as "the AP serving this point", so this method is the one
// place that establishes that ordering.
//
// A network the scan gave no signal for is left out, as in monitor mode and on
// import: kept at 0 dBm it would sort to the front, a strong AP nobody heard.
//
// The function calculates:
//   - Unique SSIDs and BSSIDs for network density metrics
//   - AP counts per frequency band (2.4 GHz, 5 GHz, 6 GHz) for band utilization
//   - Co-channel interference: APs on the same channel as the strongest AP
//   - Adjacent channel interference: APs on channels ±1 or ±2 from the strongest AP
//
// Handles nil or empty networks array gracefully.
func (p *PassiveSample) CalculateAggregations() {
	p.Networks = slices.DeleteFunc(p.Networks, func(n *wifi.ScannedNetwork) bool { return n.Signal >= 0 })

	// Signals are negative dBm, so descending Signal is strongest-first. BSSID
	// breaks ties so a point with two equally strong APs reloads identically.
	slices.SortFunc(p.Networks, func(a, b *wifi.ScannedNetwork) int {
		if c := cmp.Compare(b.Signal, a.Signal); c != 0 {
			return c
		}
		return cmp.Compare(a.BSSID, b.BSSID)
	})

	// Reset all aggregated fields
	p.UniqueSSIDs = 0
	p.UniqueBSSIDs = 0
	p.APCount2_4 = 0
	p.APCount5 = 0
	p.APCount6 = 0
	p.CoChannelAPs = 0
	p.AdjChannelAPs = 0

	// Handle nil or empty networks
	if len(p.Networks) == 0 {
		return
	}

	// Track unique SSIDs and BSSIDs using maps
	uniqueSSIDs := make(map[string]bool)
	uniqueBSSIDs := make(map[string]bool)

	strongestChannel := p.Networks[0].Channel

	// Process each network
	for _, network := range p.Networks {
		// Count unique SSIDs (skip empty/hidden SSIDs)
		if network.SSID != "" {
			uniqueSSIDs[network.SSID] = true
		}

		// Count unique BSSIDs
		if network.BSSID != "" {
			uniqueBSSIDs[network.BSSID] = true
		}

		// Count APs by frequency band
		// 2.4 GHz: 2400-2500 MHz (channels 1-14)
		// 5 GHz: 5000-5900 MHz (channels 36-165)
		// 6 GHz: 5900+ MHz (channels 1-233 in 6GHz band)
		switch {
		case network.Frequency >= 2400 && network.Frequency < 2500:
			p.APCount2_4++
		case network.Frequency >= 5000 && network.Frequency < wifi6eMinFrequencyMHz:
			p.APCount5++
		case network.Frequency >= wifi6eMinFrequencyMHz:
			p.APCount6++
		}

		// Count co-channel interference (same channel as strongest)
		if network.Channel == strongestChannel {
			p.CoChannelAPs++
		}

		// Count adjacent channel interference (±1 or ±2 channels from strongest)
		// For 2.4 GHz, channels 1-11 are commonly used with ±2 overlap
		// For 5 GHz, channels are typically spaced further apart
		channelDiff := network.Channel - strongestChannel
		if channelDiff < 0 {
			channelDiff = -channelDiff
		}
		if channelDiff >= 1 && channelDiff <= 2 {
			p.AdjChannelAPs++
		}
	}

	// Set the counts
	p.UniqueSSIDs = len(uniqueSSIDs)
	p.UniqueBSSIDs = len(uniqueBSSIDs)
}

// ActiveSample contains data from active connection monitoring.
type ActiveSample struct {
	SSID          string  `json:"ssid"`
	BSSID         string  `json:"bssid"`
	RSSI          int     `json:"rssi"`                    // Signal strength in dBm
	DataRate      float64 `json:"dataRate"`                // Mbps
	RoamingEvent  bool    `json:"roamingEvent"`            // true if BSSID changed since last sample
	PreviousBSSID string  `json:"previousBssid,omitempty"` // BSSID before roaming event
	RoamCount     int     `json:"roamCount,omitempty"`     // Total number of roaming events during survey
}

// ThroughputSample contains data from iperf3 throughput testing.
type ThroughputSample struct {
	SSID         string  `json:"ssid"`
	BSSID        string  `json:"bssid"`
	RSSI         int     `json:"rssi"`
	DownloadMbps float64 `json:"downloadMbps"`
	UploadMbps   float64 `json:"uploadMbps"`
	Latency      float64 `json:"latency"`    // milliseconds
	Jitter       float64 `json:"jitter"`     // milliseconds
	PacketLoss   float64 `json:"packetLoss"` // percentage
}

// SamplePoint represents a measurement at a specific location.
type SamplePoint struct {
	X int `json:"x"` // Pixel X coordinate on floor plan
	Y int `json:"y"` // Pixel Y coordinate on floor plan
	// Timestamp is when it was measured. Zero is not known, as an import can leave it.
	Timestamp  time.Time `json:"timestamp"`
	SampleData any       `json:"sampleData"` // PassiveSample | ActiveSample | ThroughputSample

	// Interpolated marks a point whose position was worked out from the marks
	// on either side of it rather than recorded by the operator. Only a
	// continuous walk produces them; a pin-drop never does. The distinction is
	// kept because the two are different kinds of claim, and a survey that lost
	// it would assert a precision nobody measured.
	Interpolated bool `json:"interpolated,omitempty"`

	// Failed is set on a point where a measurement was attempted and produced
	// nothing. SampleData is nil on such a point — there is no reading — and
	// every layer leaves it out. See ADR-0009: a floor nobody walked and a
	// floor where the measurement failed are different facts, and dropping the
	// attempt makes them look alike.
	Failed *Attempt `json:"failed,omitempty"`

	// Receiver is the adapter the reading was taken with. Nil when it was not
	// recorded: an imported point, or one from before Trellis kept it.
	Receiver *wifi.Receiver `json:"receiver,omitempty"`

	// Proven are the bands on which the reading proves silence. Nil when it was
	// not recorded: an imported point, or one from before Trellis kept it. With
	// Failed beside it, it is no proof but what the operator says of the place.
	Proven *wifi.ProvenBands `json:"proven,omitempty"`
}

// Attempt is a measurement that was tried at a position and produced no
// reading: what was tried, and why it failed.
//
// Kind is the sample kind that would have been stored — the operator needs to
// know a throughput test failed here, not merely that "something" did — and it
// is what the point is filed under in the store.
type Attempt struct {
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
}

// Survey represents a Wi-Fi site survey.
type Survey struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	SurveyType  Type      `json:"surveyType"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`

	// Multi-floor support
	Floors        []*Floor `json:"floors"`                  // Multiple floors in the building
	ActiveFloorID string   `json:"activeFloorId,omitempty"` // Currently active floor for data collection

	// Configuration
	Interface    string `json:"interface"`              // Wi-Fi interface to use
	IperfServer  string `json:"iperfServer,omitempty"`  // For throughput surveys
	TestDuration int    `json:"testDuration,omitempty"` // seconds, for throughput tests

	// Imported pass/fail thresholds (#727). Placements are per floor; see
	// Floor.APLocations.
	PassFailCriteria []PassFailCriterion `json:"passFailCriteria,omitempty"`
}

// APLocation marks the floorplan-relative position of an access point. Sourced
// from imported survey data or user placement.
type APLocation struct {
	ID       string `json:"id"` // Stable identifier (uuid)
	X        int    `json:"x"`  // Pixel offset on the floor plan
	Y        int    `json:"y"`  // Pixel offset on the floor plan
	Label    string `json:"label,omitempty"`
	BSSID    string `json:"bssid,omitempty"`
	Vendor   string `json:"vendor,omitempty"`
	Notes    string `json:"notes,omitempty"`
	Imported bool   `json:"imported,omitempty"` // True when added by an importer
	// TxPowerDBm is the radio's stated transmit power. Nil when the source
	// does not state one, which is distinct from 0 dBm.
	TxPowerDBm *float64 `json:"txPowerDbm,omitempty"`
	Band       string   `json:"band,omitempty"` // "2.4 GHz" / "5 GHz" / "6 GHz"; empty when unstated
}

// ClientLocation marks the floorplan-relative position of a client/station.
// Sourced from imported AirMapper data; the placement UI may add more later.
type ClientLocation struct {
	ID       string `json:"id"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Label    string `json:"label,omitempty"`
	MAC      string `json:"mac,omitempty"`
	Imported bool   `json:"imported,omitempty"`
}

// PassFailCriterion is a single threshold expression used to flag survey
// samples as pass or fail. Mirrors the frontend PassFailCriterion shape.
type PassFailCriterion struct {
	Option   string  `json:"option"`           // Metric name (e.g. "rssi", "throughput")
	Name     string  `json:"name,omitempty"`   // Display label
	Limit    float64 `json:"limit"`            // Threshold value
	Suffix   string  `json:"suffix,omitempty"` // Unit suffix (e.g. "dBm", "Mbps")
	Enabled  bool    `json:"enabled"`
	Mode     string  `json:"mode,omitempty"` // "gte" or "lte"
	APCount  int     `json:"ap,omitempty"`   // For AP-density criteria
	Imported bool    `json:"imported,omitempty"`
}

// GetActiveFloor returns the currently active floor for data collection.
func (s *Survey) GetActiveFloor() *Floor {
	if s.ActiveFloorID == "" && len(s.Floors) > 0 {
		return s.Floors[0]
	}
	for _, floor := range s.Floors {
		if floor.ID == s.ActiveFloorID {
			return floor
		}
	}
	return nil
}

// GetFloorByID returns a floor by its ID.
func (s *Survey) GetFloorByID(floorID string) *Floor {
	for _, floor := range s.Floors {
		if floor.ID == floorID {
			return floor
		}
	}
	return nil
}

// GetAllSamples returns the samples of every floor.
func (s *Survey) GetAllSamples() []*SamplePoint {
	var samples []*SamplePoint
	for _, floor := range s.Floors {
		samples = append(samples, floor.Samples...)
	}
	return samples
}

// GetAllMeasuredSamples is GetAllSamples without the points where a
// measurement was attempted and produced nothing (ADR-0009).
//
// Every count a person reads — the survey summary, the floor rail, the report
// header, the raw-data appendix — is a count of measurements, so it uses this.
// A rail saying "3 samples" for a floor whose layer draws one is telling the
// operator the survey measured something it did not. The map uses
// GetAllSamples, because showing where the survey tried is the whole point of
// storing an attempt.
func (s *Survey) GetAllMeasuredSamples() []*SamplePoint {
	return measuredPoints(s.GetAllSamples())
}

// MeasuredSamples is the floor's points that carry a reading. See
// [Survey.GetAllMeasuredSamples].
func (f *Floor) MeasuredSamples() []*SamplePoint {
	if f == nil {
		return nil
	}
	return measuredPoints(f.Samples)
}

// WalkedAt is when the floor's last reading was taken: zero without any, and where no
// reading has a time.
func (f *Floor) WalkedAt() time.Time {
	var last time.Time
	for _, point := range f.MeasuredSamples() {
		if point.Timestamp.After(last) {
			last = point.Timestamp
		}
	}
	return last
}

// snapshot returns a survey a caller can read while a walk is writing to it.
//
// The manager's map holds one live *Survey per survey, and a continuous capture
// appends to a floor's Samples every few seconds under the manager lock. Handing
// that pointer out let a reader — GetSurvey, the heatmap, a report generated
// mid-walk — read Floors, Samples and UpdatedAt with no lock at all while the
// loop wrote them. The race detector caught it the moment a second writer
// existed; before continuous capture there was only ever one.
//
// Floors are copied by value rather than by pointer because the fields that
// move are on the Floor: the Samples slice header and UpdatedAt. SamplePoints
// are shared, which is safe because a point is finished before it is appended —
// newSamplePoint aggregates it on the way in and nothing mutates one afterwards
// — and copying every point on every read would make a report of a large survey
// pay for a defence it does not need.
func (s *Survey) snapshot() *Survey {
	if s == nil {
		return nil
	}

	copied := *s
	copied.Floors = make([]*Floor, len(s.Floors))
	for i, floor := range s.Floors {
		if floor == nil {
			continue
		}
		f := *floor
		f.Samples = slices.Clone(floor.Samples)
		f.APLocations = slices.Clone(floor.APLocations)
		f.ClientLocations = slices.Clone(floor.ClientLocations)
		copied.Floors[i] = &f
	}
	copied.PassFailCriteria = slices.Clone(s.PassFailCriteria)
	return &copied
}

// placeWalkedSegment gives every reading taken between two marks a position
// along the way between them.
//
// It walks every floor rather than the active one alone: a survey can change
// floors mid-walk, and readings left on the floor the operator came from would
// otherwise keep the position they were taken at — the previous mark, which is
// on a different floor.
func (s *Survey) placeWalkedSegment(from, to Position, markedAt, now time.Time) {
	for _, floor := range s.Floors {
		if floor == nil {
			continue
		}
		floor.Samples = placeAlongSegment(floor.Samples, from, to, markedAt, now)
	}
}
