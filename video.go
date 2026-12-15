package gortb

import (
	"errors"
)

// Validation errors for Video
var (
	ErrMissingMIMEsVideo = errors.New("video mimes are required")

	// ErrMissingDimensions is no longer returned by Video.Validate. OpenRTB
	// 2.5 section 3.2.7 lists w and h as recommended, not required. It is
	// kept so existing code that references it still compiles.
	//
	// Deprecated: a Video without w/h is valid.
	ErrMissingDimensions = errors.New("video width and height are required")
)

// Video represents an in-stream video impression (OpenRTB 2.5 section 3.2.7).
type Video struct {
	MIMEs          []string    `json:"mimes" binding:"required"`
	MinDuration    int         `json:"minduration,omitempty"`
	MaxDuration    int         `json:"maxduration,omitempty"`
	Protocols      []int       `json:"protocols,omitempty"`
	Protocol       int         `json:"protocol,omitempty"` // Deprecated
	W              int         `json:"w,omitempty"`
	H              int         `json:"h,omitempty"`
	StartDelay     int         `json:"startdelay,omitempty"`
	Placement      int         `json:"placement,omitempty"`
	Linearity      int         `json:"linearity,omitempty"`
	Skip           int         `json:"skip,omitempty"`
	SkipMin        int         `json:"skipmin,omitempty" default:"0"`
	SkipAfter      int         `json:"skipafter,omitempty" default:"0"`
	Sequence       int         `json:"sequence,omitempty"`
	BAttr          []int       `json:"battr,omitempty"`
	MaxExtended    int         `json:"maxextended,omitempty"`
	MinBitrate     int         `json:"minbitrate,omitempty"`
	MaxBitrate     int         `json:"maxbitrate,omitempty"`
	BoxingAllowed  int         `json:"boxingallowed,omitempty" default:"1"`
	PlaybackMethod []int       `json:"playbackmethod,omitempty"`
	PlayBackend    int         `json:"playbackend,omitempty"`
	Delivery       []int       `json:"delivery,omitempty"`
	Pos            int         `json:"pos,omitempty"`
	CompanionAd    []Banner    `json:"companionad,omitempty"`
	API            []int       `json:"api,omitempty"`
	CompanionType  []int       `json:"companiontype,omitempty"`
	Ext            interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the Video object according to OpenRTB 2.5 rules
func (v *Video) Validate() error {
	if len(v.MIMEs) == 0 {
		return ErrMissingMIMEsVideo
	}

	return nil
}
