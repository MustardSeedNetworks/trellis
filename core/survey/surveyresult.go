// SPDX-License-Identifier: BUSL-1.1

package survey

// surveyresult.go reads the `.SurveyResult` member of an AirMapper archive —
// the file that holds the measurements.
//
// It is protobuf wire format with no schema shipped alongside it, so each field
// number below was checked on twelve reference surveys against something the file
// already asserts about itself. Field 21 is RSSI because its values span -84..-25 dBm across 5,297
// observations in one survey and never leave a radio's range in any of the
// twelve; point x/y fall inside the floor plan's own pixel dimensions.
//
// Plausibility is a weak check and it got the channel wrong once: field 16
// held values that looked like channels and is a band code. The field numbers
// are now checked against NetAlly's own decode of the same archives, which
// Link-Live serves back (docs/12-CROSS-PRODUCT-ORACLE.md). The strongest check is arithmetic rather than plausibility: the
// `.serial` sidecar declares surveyPointCount, and the point count recovered
// here matches it exactly in all twelve files.
//
// Wire format is self-describing enough to skip what we do not model: every
// field carries its wire type, so unknown fields are stepped over rather than
// guessed at. That is what lets this survive AirMapper adding fields.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// Field numbers in the .SurveyResult message, checked as described above.
const (
	frTopSurvey = 10 // survey + floor-plan metadata
	frTopPoint  = 40 // one walk position and everything seen from it

	frPointX      = 10 // pixels on the floor plan
	frPointY      = 20
	frPointTime   = 30 // epoch milliseconds
	frPointObs    = 40 // one observed BSS (passive walk)
	frPointActive = 60 // the connected-AP measurement (active walk)

	// Inside an active measurement: field 1 is the local interface, field 2
	// the association it is reporting on.
	frActiveAssoc = 2
	frAssocSSID   = 1
	frAssocBSSID  = 3
	frAssocRSSI   = 6 // dBm, two's-complement varint
	frAssocNoise  = 7
	frAssocChan   = 27
	frObsBSSID    = 1
	frObsSSID     = 3
	// frObsChannel was read from field 16 until 2026-09-07 on the grounds that
	// its values looked like channel numbers. They are band codes -- 24 under
	// a 2.4 GHz BSS, 50 under a 5 GHz one -- so a 2.4 GHz AP on channel 8
	// imported as channel 28. Link-Live's own decode of eleven of these
	// archives agrees with field 6 on all 85,690 observations and with field
	// 16 on none (docs/12-CROSS-PRODUCT-ORACLE.md).
	frObsChannel = 6
	frObsRSSI    = 21 // dBm, two's-complement in a varint
	frObsNoise   = 22 // dBm, same encoding
	frObsTime    = 24
)

// Wire types.
const (
	wireVarint = 0
	wireF64    = 1
	wireBytes  = 2
	wireF32    = 5
)

// radioFloorDBm is the weakest reading treated as a measurement rather than a
// decode error. The reference corpus bottoms out at -84 dBm; -110 is below any
// real receiver's sensitivity, so it rejects nonsense without clipping data.
const radioFloorDBm = -110

// ErrTruncated is returned when the message ends mid-field, which means the
// archive member is damaged rather than merely unfamiliar.
var ErrTruncated = errors.New("surveyresult: truncated message")

// SurveyPointRecord is one walk position and what was measured there.
//
// A passive walk records every BSS in earshot, so Networks is populated. An
// active walk records the association the radio actually held, so Active is
// populated instead. AirMapper writes them as different fields on the point,
// which is why one archive can look empty to a reader that only knows the
// other — one 245-point reference survey is an active survey
// and yielded zero passive observations for exactly that reason.
type SurveyPointRecord struct {
	X, Y     int
	Observed time.Time
	Networks []*wifi.ScannedNetwork
	Active   *ActiveSample
}

// decoder walks a protobuf message.
type decoder struct {
	buf []byte
	pos int
	// base is where buf starts in the whole payload, so that a fault in a
	// nested message is named by its place in the file.
	base int
}

// nested reads the message that d has just returned as payload.
func (d *decoder) nested(payload []byte) *decoder {
	return &decoder{buf: payload, base: d.base + d.pos - len(payload)}
}

func (d *decoder) done() bool { return d.pos >= len(d.buf) }

func (d *decoder) varint() (uint64, error) {
	var result uint64
	var shift uint
	for {
		if d.pos >= len(d.buf) {
			return 0, ErrTruncated
		}
		b := d.buf[d.pos]
		d.pos++
		result |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return result, nil
		}
		shift += 7
		if shift > 63 {
			return 0, errors.New("surveyresult: varint overflows 64 bits")
		}
	}
}

// next is the next field; a fault carries its place in the file.
func (d *decoder) next() (field int, payload []byte, val uint64, err error) {
	field, _, payload, val, err = d.read()
	if err != nil {
		return 0, nil, 0, partDamaged(surveyResultPart, int64(d.base+d.pos), err)
	}
	return field, payload, val, nil
}

// read returns the next field's number and payload, stepping over wire types
// this reader does not model.
func (d *decoder) read() (field int, wire int, payload []byte, val uint64, err error) {
	key, err := d.varint()
	if err != nil {
		return 0, 0, nil, 0, err
	}
	field, wire = int(key>>3), int(key&7)
	switch wire {
	case wireVarint:
		val, err = d.varint()
		return field, wire, nil, val, err
	case wireBytes:
		n, lenErr := d.varint()
		if lenErr != nil {
			return 0, 0, nil, 0, lenErr
		}
		// A length larger than the whole buffer is a truncated or crafted
		// message. Rejecting it before any conversion keeps the arithmetic in
		// a range int can hold, rather than relying on the addition not
		// wrapping.
		if n > math.MaxInt32 || int(n) > len(d.buf)-d.pos {
			return 0, 0, nil, 0, ErrTruncated
		}
		size := int(n)
		payload = d.buf[d.pos : d.pos+size]
		d.pos += size
		return field, wire, payload, 0, nil
	case wireF32:
		if d.pos+4 > len(d.buf) {
			return 0, 0, nil, 0, ErrTruncated
		}
		val = uint64(binary.LittleEndian.Uint32(d.buf[d.pos:]))
		d.pos += 4
		return field, wire, nil, val, nil
	case wireF64:
		if d.pos+8 > len(d.buf) {
			return 0, 0, nil, 0, ErrTruncated
		}
		val = binary.LittleEndian.Uint64(d.buf[d.pos:])
		d.pos += 8
		return field, wire, nil, val, nil
	default:
		// Groups (3, 4) were removed from proto3 and AirMapper does not emit
		// them. Stopping is safer than guessing a length we cannot know.
		return 0, 0, nil, 0, fmt.Errorf("surveyresult: unsupported wire type %d for field %d", wire, field)
	}
}

// signedDBm reinterprets a varint as a signed value. AirMapper writes negative
// dBm without zigzag encoding, so -57 arrives as 2^64-57.
//
// The result is clamped to a range no receiver can leave. This parses files
// that arrive from outside, and an unclamped conversion would let a crafted
// varint land an absurd value in a column the schema then has to reject —
// better to refuse it here, where the reason is legible.
func signedDBm(v uint64) int {
	signed := int64(v) // #nosec G115 -- reinterpretation is the point; clamped below
	if signed > 0 || signed < radioFloorDBm {
		return invalidDBm
	}
	return int(signed)
}

// textOf is payload as text. A network name is any bytes, and the API's
// messages hold UTF-8 only.
func textOf(payload []byte) string { return strings.ToValidUTF8(string(payload), "\uFFFD") }

// invalidDBm marks a reading outside any receiver's range, so callers drop the
// observation rather than store a number that means nothing.
const invalidDBm = 1

// smallNonNegative narrows a varint that must be a small count — pixel
// coordinates, channel numbers. Anything larger is a malformed file, not a
// large measurement, so it becomes zero and is rejected by the caller's own
// range checks rather than wrapping into something plausible.
func smallNonNegative(v uint64) int {
	if v > math.MaxInt32 {
		return 0
	}
	return int(v)
}

// ParseSurveyResult decodes the measurements from a .SurveyResult payload.
func ParseSurveyResult(data []byte) ([]SurveyPointRecord, error) {
	var points []SurveyPointRecord
	d := &decoder{buf: data}
	for !d.done() {
		field, payload, _, err := d.next()
		if err != nil {
			return nil, err
		}
		if field != frTopPoint || payload == nil {
			continue
		}
		point, err := parsePoint(d.nested(payload))
		if err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, nil
}

func parsePoint(d *decoder) (SurveyPointRecord, error) {
	var p SurveyPointRecord
	for !d.done() {
		field, payload, val, err := d.next()
		if err != nil {
			return p, err
		}
		switch field {
		case frPointX:
			p.X = smallNonNegative(val)
		case frPointY:
			p.Y = smallNonNegative(val)
		case frPointTime:
			p.Observed = msToTime(val)
		case frPointObs:
			if payload == nil {
				continue
			}
			n, obsErr := parseObservation(d.nested(payload))
			if obsErr != nil {
				return p, obsErr
			}
			if n != nil {
				p.Networks = append(p.Networks, n)
			}
		case frPointActive:
			if payload == nil {
				continue
			}
			a, activeErr := parseActive(d.nested(payload))
			if activeErr != nil {
				return p, activeErr
			}
			if a != nil {
				p.Active = a
			}
		}
	}
	return p, nil
}

func parseObservation(d *decoder) (*wifi.ScannedNetwork, error) {
	n := &wifi.ScannedNetwork{}
	for !d.done() {
		field, payload, val, err := d.next()
		if err != nil {
			return nil, err
		}
		switch field {
		case frObsBSSID:
			n.BSSID = textOf(payload)
		case frObsSSID:
			n.SSID = textOf(payload)
		case frObsChannel:
			n.Channel, n.Frequency = decodeChannel(smallNonNegative(val))
		case frObsRSSI:
			n.Signal = signedDBm(val)
		case frObsNoise:
			// Zero is "not measured", as a radio that reports no noise leaves it.
			if noise := signedDBm(val); noise < 0 {
				n.NoiseFloor = noise
			}
		case frObsTime:
			n.LastSeen = msToTime(val)
		}
	}
	// A reading a receiver could not produce means the field map is wrong for
	// this file, not that the air was unusual. Drop it rather than persist a
	// number the schema would reject anyway.
	//
	// Zero is rejected with the positives. No receiver reports 0 dBm -- that is
	// a milliwatt at the antenna -- so a zero here means field 21 was absent
	// and Signal is Go's zero value, not a measurement. The corpus agrees:
	// 30,482 observations across the reference captures are all negative.
	if n.Signal >= 0 || n.Signal < radioFloorDBm {
		return nil, nil
	}
	if n.NoiseFloor < 0 && n.Signal >= n.NoiseFloor {
		n.SNR = n.Signal - n.NoiseFloor
	}
	return n, nil
}

// parseActive reads the connected-AP measurement an active walk records.
// Field 1 of the enclosing message describes the local interface — address,
// gateway, DNS — which the survey domain does not model, so it is skipped.
func parseActive(d *decoder) (*ActiveSample, error) {
	for !d.done() {
		field, payload, _, err := d.next()
		if err != nil {
			return nil, err
		}
		if field != frActiveAssoc || payload == nil {
			continue
		}
		return parseAssociation(d.nested(payload))
	}
	return nil, nil
}

func parseAssociation(d *decoder) (*ActiveSample, error) {
	a := &ActiveSample{}
	for !d.done() {
		field, payload, val, err := d.next()
		if err != nil {
			return nil, err
		}
		switch field {
		case frAssocSSID:
			a.SSID = textOf(payload)
		case frAssocBSSID:
			a.BSSID = textOf(payload)
		case frAssocRSSI:
			a.RSSI = signedDBm(val)
		case frAssocChan:
			_ = val // channel is carried but ActiveSample does not model it
		}
	}
	// Same rule as a passive observation, zero included: an absent field 6 is
	// indistinguishable from a 0 dBm reading, and neither is a measurement.
	if a.RSSI >= 0 || a.RSSI < radioFloorDBm {
		return nil, nil
	}
	return a, nil
}

func msToTime(ms uint64) time.Time {
	// Beyond this a timestamp is not a late date, it is a decode error. Year
	// 10000 in milliseconds; anything past it becomes the zero time.
	const maxMillis = 253402300799000
	if ms == 0 || ms > maxMillis {
		return time.Time{}
	}
	return time.UnixMilli(int64(ms)).UTC()
}

// airMapper6GHzOffset is what AirMapper adds to a 6 GHz channel number before
// writing it to field 6. 6 GHz channels 1-233 reuse the numbers 2.4 and 5 GHz
// already use, so the offset is what keeps the band recoverable: Link-Live
// reads 97E where the archive holds 287, and every one of the 400 6 GHz
// readings in the reference corpus is off by exactly 190 (trellis#812).
const (
	airMapper6GHzOffset = 190
	max6GHzChannel      = 233
)

// decodeChannel turns field 6 into the 802.11 channel and its centre frequency
// in MHz. AirMapper records the channel; the rest of Trellis reasons in
// frequency, and deriving it here keeps that conversion in one place. The
// frequency comes from the band the raw value encodes, not from the channel,
// because the channel alone cannot tell 6 GHz channel 1 from 2.4 GHz channel 1.
func decodeChannel(raw int) (channel, frequencyMHz int) {
	switch {
	case raw <= 0:
		return raw, 0
	case raw == 14:
		return raw, 2484
	case raw < 14:
		return raw, 2407 + raw*5
	case raw >= 32 && raw <= 177:
		return raw, 5000 + raw*5
	case raw > airMapper6GHzOffset && raw <= airMapper6GHzOffset+max6GHzChannel:
		ch := raw - airMapper6GHzOffset
		if ch == 2 {
			return ch, 5935
		}
		return ch, 5950 + ch*5
	default:
		return raw, 0
	}
}
