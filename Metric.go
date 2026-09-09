package gortb

import "errors"

// Validation errors for Metric
var (
	ErrMissingType = errors.New("metric type is required")

	// ErrMissingValue is no longer returned by Metric.Validate. A value of 0
	// is legitimate (for example a viewability probability of 0.0), and a
	// float64 cannot distinguish "absent" from 0. It is kept so existing code
	// that references it still compiles.
	//
	// Deprecated: a zero metric value is valid.
	ErrMissingValue = errors.New("metric value is required")
)

// Metric offers insight into the impression such as viewability or click-
// through rate, as measured by a named vendor (OpenRTB 2.5 section 3.2.5).
type Metric struct {
	Type   string      `json:"type" binding:"required"`
	Value  float64     `json:"value" binding:"required"`
	Vendor string      `json:"vendor,omitempty"`
	Ext    interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the Metric object according to OpenRTB 2.5 rules
func (m *Metric) Validate() error {
	// Check required fields
	if m.Type == "" {
		return ErrMissingType
	}

	return nil
}
