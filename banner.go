package gortb

import (
	"errors"
)

// Validation errors for Banner
var (
	ErrInvalidBannerDimensions = errors.New("banner must have either w/h or format specified")
	ErrInvalidTopFrame         = errors.New("banner topframe must be 0 or 1")
	ErrInvalidVCM              = errors.New("banner vcm must be 0 or 1")
	ErrInvalidExpDir           = errors.New("banner expdir values must be between 1 and 6")
)

// Banner represents the most general type of impression: a rectangular
// display placement, or a companion ad for video or audio (OpenRTB 2.5
// section 3.2.6).
type Banner struct {
	Format   []Format    `json:"format,omitempty"`
	W        int         `json:"w,omitempty"`
	H        int         `json:"h,omitempty"`
	WMax     int         `json:"wmax,omitempty"` // Deprecated in OpenRTB 2.5; use Format
	HMax     int         `json:"hmax,omitempty"` // Deprecated in OpenRTB 2.5; use Format
	WMin     int         `json:"wmin,omitempty"` // Deprecated in OpenRTB 2.5; use Format
	HMin     int         `json:"hmin,omitempty"` // Deprecated in OpenRTB 2.5; use Format
	BType    []int       `json:"btype,omitempty"`
	BAttr    []int       `json:"battr,omitempty"`
	Pos      int         `json:"pos,omitempty"`
	Mimes    []string    `json:"mimes,omitempty"`
	TopFrame int         `json:"topframe,omitempty"`
	ExpDir   []int       `json:"expdir,omitempty"`
	API      []int       `json:"api,omitempty"`
	ID       string      `json:"id,omitempty"`
	VCM      int         `json:"vcm,omitempty"`
	Ext      interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the Banner object according to OpenRTB 2.5 rules
func (b *Banner) Validate() error {
	// Check that either w/h or format is specified
	if b.W == 0 && b.H == 0 && len(b.Format) == 0 {
		return ErrInvalidBannerDimensions
	}

	// Validate topframe if present (0 = below, 1 = above)
	if b.TopFrame != 0 && b.TopFrame != 1 {
		return ErrInvalidTopFrame
	}

	// Validate vcm if present (0 = no, 1 = yes)
	if b.VCM != 0 && b.VCM != 1 {
		return ErrInvalidVCM
	}

	// Validate expdir if present (1-6 are the valid Expandable Direction values)
	for _, dir := range b.ExpDir {
		if dir < 1 || dir > 6 {
			return ErrInvalidExpDir
		}
	}

	return nil
}
