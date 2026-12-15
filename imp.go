package gortb

import (
	"errors"
	"fmt"
)

// Validation errors for Imp
var (
	ErrImpMissingID        = errors.New("impression missing required ID")
	ErrInvalidInstl        = errors.New("invalid instl value, must be 0 or 1")
	ErrInvalidClickBrowser = errors.New("invalid clickbrowser value, must be 0 or 1")
	ErrInvalidSecure       = errors.New("invalid secure value, must be 0 or 1")
	ErrNoMediaPresent      = errors.New("impression must have at least one of: banner, video, audio, or native")
	ErrInvalidBidFloor     = errors.New("bidfloor must be >= 0")
	ErrMissingBidFloorCur  = errors.New("bidfloorcur is required when bidfloor > 0")

	// ErrMultipleMedia is no longer returned by Imp.Validate. OpenRTB 2.5
	// allows an impression to offer more than one media type (a multi-format
	// impression). It is kept so existing code that references it still
	// compiles.
	//
	// Deprecated: multi-format impressions are valid.
	ErrMultipleMedia = errors.New("impression cannot have more than one of: banner, video, audio, or native")
)

// Imp describes an ad placement or impression being auctioned. A single bid
// request can include multiple Imp objects (OpenRTB 2.5 section 3.2.4).
type Imp struct {
	ID                string      `json:"id" binding:"required"`
	Metric            []Metric    `json:"metric,omitempty"`
	Banner            *Banner     `json:"banner,omitempty"`
	Video             *Video      `json:"video,omitempty"`
	Audio             *Audio      `json:"audio,omitempty"`
	Native            *Native     `json:"native,omitempty"`
	PMP               *PMP        `json:"pmp,omitempty"`
	DisplayManager    string      `json:"displaymanager,omitempty"`
	DisplayManagerVer string      `json:"displaymanagerver,omitempty"`
	Instl             int         `json:"instl,omitempty" default:"0"`
	TagID             string      `json:"tagid,omitempty"`
	BidFloor          float64     `json:"bidfloor,omitempty" default:"0"`
	BidFloorCur       string      `json:"bidfloorcur,omitempty" default:"USD"`
	ClickBrowser      int         `json:"clickbrowser,omitempty"`
	Secure            int         `json:"secure,omitempty"`
	IFrameBuster      []string    `json:"iframebuster,omitempty"`
	Exp               int         `json:"exp,omitempty"`
	Ext               interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the Imp object according to OpenRTB 2.5
// rules. Any Banner, Video, Audio, Native, Metric and PMP deal objects that
// are present are validated as well.
func (imp *Imp) Validate() error {
	// Check required fields
	if imp.ID == "" {
		return ErrImpMissingID
	}

	// Validate instl field
	if imp.Instl != 0 && imp.Instl != 1 {
		return ErrInvalidInstl
	}

	// Validate clickbrowser field
	if imp.ClickBrowser != 0 && imp.ClickBrowser != 1 {
		return ErrInvalidClickBrowser
	}

	// Validate secure field
	if imp.Secure != 0 && imp.Secure != 1 {
		return ErrInvalidSecure
	}

	// Validate bidfloor and bidfloorcur
	if imp.BidFloor < 0 {
		return ErrInvalidBidFloor
	}
	if imp.BidFloor > 0 && imp.BidFloorCur == "" {
		return ErrMissingBidFloorCur
	}

	// At least one media type must be present. More than one is allowed and
	// signals a multi-format impression.
	if imp.Banner == nil && imp.Video == nil && imp.Audio == nil && imp.Native == nil {
		return ErrNoMediaPresent
	}

	if imp.Banner != nil {
		if err := imp.Banner.Validate(); err != nil {
			return fmt.Errorf("invalid banner: %w", err)
		}
	}
	if imp.Video != nil {
		if err := imp.Video.Validate(); err != nil {
			return fmt.Errorf("invalid video: %w", err)
		}
	}
	if imp.Audio != nil {
		if err := imp.Audio.Validate(); err != nil {
			return fmt.Errorf("invalid audio: %w", err)
		}
	}
	if imp.Native != nil {
		if err := imp.Native.Validate(); err != nil {
			return fmt.Errorf("invalid native: %w", err)
		}
	}

	for i := range imp.Metric {
		if err := imp.Metric[i].Validate(); err != nil {
			return fmt.Errorf("invalid metric: %w", err)
		}
	}

	if imp.PMP != nil {
		for i := range imp.PMP.Deals {
			if err := imp.PMP.Deals[i].Validate(); err != nil {
				return fmt.Errorf("invalid deal: %w", err)
			}
		}
	}

	return nil
}
