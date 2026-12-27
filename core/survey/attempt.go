// SPDX-License-Identifier: BUSL-1.1

package survey

// Reason is why a measurement failed, as [Manager.SetReasons] names it. The zero
// Reason is none.
type Reason struct {
	// Code names the text; without SetReasons it is the error's own.
	Code string
	// Values are what the text says besides, such as a path.
	Values map[string]string
}

// SetReasons sets how a measurement that failed is named: in the status of a walk,
// and by its code alone in a stored point. Unset, the code is the error's own text.
func (m *Manager) SetReasons(reasonOf func(kind Type, err error) Reason) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reasonOf = reasonOf
}

// reason names err, which ended or interrupted a measurement of kind.
func (m *Manager) reason(kind Type, err error) Reason {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.reasonOf == nil {
		return Reason{Code: err.Error()}
	}
	return m.reasonOf(kind, err)
}

// AddFailedSample records that a measurement was attempted at (x, y) and
// produced no reading.
//
// The point carries no SampleData, so every layer and every analysis leaves it
// out: extractSamples drops a point with no value of the metric it is asked
// for, which is what an attempt is for all of them. What it gives the operator
// is the distinction the map could not otherwise make — a gap because nobody
// walked there, or a gap because the measurement failed.
func (m *Manager) AddFailedSample(surveyID string, x, y int, kind, reason string) error {
	sample := newSamplePoint(x, y, nil)
	sample.Failed = &Attempt{Kind: kind, Reason: reason}

	m.mu.Lock()
	defer m.mu.Unlock()
	return m.appendSamples(surveyID, []*SamplePoint{sample})
}
