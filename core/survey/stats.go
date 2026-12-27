package survey

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// SurveyStats holds calculated statistics for a survey.
//
//nolint:revive // Renaming to Stats would be a breaking API change
type SurveyStats struct {
	TotalSamples int
	// SignalSamples are the samples that measured a signal. The levels below are
	// worked out from them and mean nothing if there are none.
	SignalSamples int
	// SilentSamples are those that proved that no network is received. They have
	// no level and count as dead.
	SilentSamples int
	// UnprovenSamples are those that heard no network without that proof. They
	// count for nothing else.
	UnprovenSamples  int
	AvgRSSI          int
	MinRSSI          int
	MaxRSSI          int
	CoverageScore    float64
	WeakAreas        int
	DeadZones        int
	ExcellentPercent float64
	GoodPercent      float64
	FairPercent      float64
	PoorPercent      float64
	DeadPercent      float64
}

// measuredPoints drops the points where a measurement was attempted and
// produced nothing. They are stored so the map can show where a survey tried
// and failed, but they are not measurements: counted as samples they divide
// every percentage by a number nobody measured.
func measuredPoints(points []*SamplePoint) []*SamplePoint {
	out := points
	for i, p := range points {
		if p.Failed == nil {
			continue
		}
		// Copy only once a failed point is actually seen — a walk with no
		// failures, which is nearly all of them, keeps its own slice.
		out = make([]*SamplePoint, 0, len(points))
		out = append(out, points[:i]...)
		for _, rest := range points[i:] {
			if rest.Failed == nil {
				out = append(out, rest)
			}
		}
		break
	}
	return out
}

func calculateSurveyStats(points []*SamplePoint) SurveyStats {
	samples := measuredPoints(points)
	stats := SurveyStats{TotalSamples: len(samples)}

	var sumRSSI int
	var excellent, good, fair, poor, dead int
	for _, sample := range samples {
		signal, ok := signalAt(sample)
		if !ok {
			switch {
			case isSilent(sample):
				stats.SilentSamples++
				dead++
			case isUnproven(sample):
				stats.UnprovenSamples++
			}
			continue
		}
		if stats.SignalSamples == 0 {
			stats.MinRSSI, stats.MaxRSSI = signal, signal
		}
		stats.SignalSamples++
		stats.MinRSSI = min(stats.MinRSSI, signal)
		stats.MaxRSSI = max(stats.MaxRSSI, signal)
		sumRSSI += signal

		switch {
		case signal > ExcellentSignal:
			excellent++
		case signal > GoodSignal:
			good++
		case signal > FairSignal:
			fair++
		case signal > PoorSignal:
			poor++
		default:
			dead++
		}
	}
	if !stats.measured() {
		return stats
	}

	if stats.SignalSamples > 0 {
		stats.AvgRSSI = sumRSSI / stats.SignalSamples
	}
	total := float64(stats.SignalSamples + stats.SilentSamples)
	stats.ExcellentPercent = float64(excellent) / total * percentMultiplier
	stats.GoodPercent = float64(good) / total * percentMultiplier
	stats.FairPercent = float64(fair) / total * percentMultiplier
	stats.PoorPercent = float64(poor) / total * percentMultiplier
	stats.DeadPercent = float64(dead) / total * percentMultiplier
	stats.CoverageScore = stats.ExcellentPercent + stats.GoodPercent + (stats.FairPercent * fairCoverageWeight)
	stats.WeakAreas = poor
	stats.DeadZones = dead
	return stats
}

// measured reports whether any sample says how good the coverage is.
func (s SurveyStats) measured() bool { return s.SignalSamples+s.SilentSamples > 0 }

// signalAt is the signal measured at a point, if one was: the one that the map
// draws there.
func signalAt(point *SamplePoint) (int, bool) {
	signal := extractValue(point.SampleData, string(HeatmapRSSI))
	return int(signal), !math.IsNaN(signal)
}

func calculateFloorStats(samples []*SamplePoint) SurveyStats {
	return calculateSurveyStats(samples)
}

// ChannelUse is how many access points were heard on one channel. A band is part
// of it: channel 1 is one channel at 2.4 GHz and another at 6 GHz.
type ChannelUse struct {
	Band    string
	Channel int
	APs     int
}

// channelUse is the channels aps were heard on, the busiest first, and no more
// than topChannelsLimit of them.
func channelUse(aps []APSighting) []ChannelUse {
	type channel struct {
		band   string
		number int
	}
	count := make(map[channel]int)
	for _, ap := range aps {
		if ap.Channel > 0 {
			count[channel{ap.Band, ap.Channel}]++
		}
	}
	channels := make([]ChannelUse, 0, len(count))
	for ch, n := range count {
		channels = append(channels, ChannelUse{Band: ch.band, Channel: ch.number, APs: n})
	}
	slices.SortFunc(channels, func(a, b ChannelUse) int {
		return cmp.Or(cmp.Compare(b.APs, a.APs), cmp.Compare(a.Band, b.Band), cmp.Compare(a.Channel, b.Channel))
	})
	return channels[:min(len(channels), topChannelsLimit)]
}

// RecommendationPriority indicates the urgency of a recommendation.
type RecommendationPriority int

// Recommendation priority levels.
const (
	PriorityLow RecommendationPriority = iota
	PriorityMedium
	PriorityHigh
)

// Finding names what the coverage analysis found, for a caller that says it in
// the reader's own language.
type Finding string

// The findings: how the whole floor does, the weak zones of each severity, a
// walk with too few points, and a floor with no weak zone.
const (
	FindingCritical      Finding = "critical"
	FindingPoor          Finding = "poor"
	FindingModerate      Finding = "moderate"
	FindingGood          Finding = "good"
	FindingExcellent     Finding = "excellent"
	FindingSevereZones   Finding = "severeZones"
	FindingModerateZones Finding = "moderateZones"
	FindingMinorZones    Finding = "minorZones"
	FindingFewSamples    Finding = "fewSamples"
	FindingClean         Finding = "clean"
)

// Recommendation is one finding. The Coverage page and the report write the
// advice it leads to from the finding and its figures, in the reader's language.
type Recommendation struct {
	Finding Finding
	// Zones is how many weak zones the finding is about, 0 if it is about none.
	// Their averages are above Above, which the severe ones do not have, and no
	// higher than UpTo, in the metric's unit.
	Zones int
	Above *int
	UpTo  int

	Priority RecommendationPriority
}

// APSighting is one access point's record across a floor's walk: what it
// announced and how it was heard.
type APSighting struct {
	BSSID      string
	SSID       string
	Band       string
	Channel    int
	Width      int // MHz; 0 when the scan did not report it
	Samples    int // points at which this BSSID was heard
	BestRSSI   int
	MedianRSSI int
}

// APInventory lists every BSSID heard across samples, most-heard first.
//
// A BSSID counts once per point, at its strongest reading there, so Samples is
// "how much of the walk heard it" rather than how many scan entries named it.
// SSID, band, channel and width come from the strongest reading overall: an AP
// that moved channel mid-walk is reported where it was loudest.
func APInventory(samples []*SamplePoint) []APSighting {
	type tally struct {
		strongest *wifi.ScannedNetwork
		readings  []int
	}
	byBSSID := make(map[string]*tally)

	for _, sample := range samples {
		ps := getPassiveSampleFromPoint(sample)
		if ps == nil {
			continue
		}
		best := make(map[string]*wifi.ScannedNetwork, len(ps.Networks))
		for _, net := range ps.Networks {
			if net.BSSID == "" {
				continue
			}
			if cur, ok := best[net.BSSID]; !ok || net.Signal > cur.Signal {
				best[net.BSSID] = net
			}
		}
		for bssid, net := range best {
			t, ok := byBSSID[bssid]
			if !ok {
				t = &tally{strongest: net}
				byBSSID[bssid] = t
			} else if net.Signal > t.strongest.Signal {
				t.strongest = net
			}
			t.readings = append(t.readings, net.Signal)
		}
	}

	aps := make([]APSighting, 0, len(byBSSID))
	for bssid, t := range byBSSID {
		sort.Ints(t.readings)
		n := t.strongest
		aps = append(aps, APSighting{
			BSSID:      bssid,
			SSID:       n.SSID,
			Band:       bandLabel(n.Frequency, n.Channel),
			Channel:    n.Channel,
			Width:      n.ChannelWidth,
			Samples:    len(t.readings),
			BestRSSI:   n.Signal,
			MedianRSSI: medianInt(t.readings),
		})
	}
	sort.Slice(aps, func(i, j int) bool {
		if aps[i].Samples != aps[j].Samples {
			return aps[i].Samples > aps[j].Samples
		}
		return aps[i].BSSID < aps[j].BSSID
	})
	return aps
}

// medianInt is the median of sorted, rounded half away from zero when the
// count is even.
func medianInt(sorted []int) int {
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return int(math.Round(float64(sorted[mid-1]+sorted[mid]) / 2))
}
