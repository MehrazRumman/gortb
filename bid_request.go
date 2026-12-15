package gortb

import (
	"errors"
	"fmt"
)

// Validation errors for bid requests
var (
	ErrMissingID        = errors.New("bid request missing required ID")
	ErrMissingImp       = errors.New("bid request missing required impressions")
	ErrSiteAndApp       = errors.New("bid request cannot contain both site and app")
	ErrMissingSiteOrApp = errors.New("bid request must contain either site or app")
	ErrDuplicateImpID   = errors.New("bid request contains duplicate impression IDs")
)

// BidRequest represents the top-level OpenRTB 2.5 object that contains a bid request.
// The "id" and "imp" fields are required; all others are optional.
// Additional OpenRTB request parameters like site/app, device, user etc. help provide
// more context for better ad targeting and decision making.
type BidRequest struct {
	// Unique ID of the bid request
	ID string `json:"id" binding:"required"`
	// Array of Imp objects representing the impressions offered
	Imp []Imp `json:"imp" binding:"required"`
	// Details about the website calling for the impression
	Site *Site `json:"site,omitempty"`
	// Details about the application calling for the impression
	App *App `json:"app,omitempty"`
	// Device information like type, OS, browser etc
	Device *Device `json:"device,omitempty"`
	// Information about the human user of the device
	User *User `json:"user,omitempty"`
	// Flag to indicate if this is a test bid request
	Test int `json:"test,omitempty" default:"0"`
	// Auction type (1=First Price, 2=Second Price Plus)
	At int `json:"at,omitempty" default:"2"`
	// Maximum time in milliseconds for bid response
	TMax int `json:"tmax,omitempty"`
	// Whitelist of buyer seats allowed to bid
	WSeat []string `json:"wseat,omitempty"`
	// Block list of buyer seats not allowed to bid
	BSeat []string `json:"bseat,omitempty"`
	// Flag to indicate all impressions are available
	AllImps int `json:"allimps,omitempty" default:"0"`
	// Array of allowed currencies for bids
	Cur []string `json:"cur,omitempty"`
	// Whitelist of languages for creatives
	WLang []string `json:"wlang,omitempty"`
	// Blocked advertiser categories using IAB taxonomy
	BCat []string `json:"bcat,omitempty"`
	// Block list of advertiser domains
	BAdv []string `json:"badv,omitempty"`
	// Block list of applications
	BApp []string `json:"bapp,omitempty"`
	// Object describing the source of the bid request
	Source *Source `json:"source,omitempty"`
	// Object containing any legal, governmental, or industry regulations
	Regs *Regs `json:"regs,omitempty"`
	// Placeholder for exchange-specific extensions
	Ext interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the BidRequest object according to OpenRTB
// 2.5 rules. Every impression, and the App object if present, is validated
// as well.
func (br *BidRequest) Validate() error {
	// Check required fields
	if br.ID == "" {
		return ErrMissingID
	}
	if len(br.Imp) == 0 {
		return ErrMissingImp
	}

	// Cannot have both site and app
	if br.Site != nil && br.App != nil {
		return ErrSiteAndApp
	}

	// Must have either site or app
	if br.Site == nil && br.App == nil {
		return ErrMissingSiteOrApp
	}

	if br.App != nil {
		if err := br.App.Validate(); err != nil {
			return fmt.Errorf("invalid app: %w", err)
		}
	}

	// Validate each impression. Impression IDs must be unique within the
	// request (OpenRTB 2.5 section 3.2.4).
	seen := make(map[string]struct{}, len(br.Imp))
	for i := range br.Imp {
		if err := br.Imp[i].Validate(); err != nil {
			return fmt.Errorf("invalid impression: %w", err)
		}
		if _, dup := seen[br.Imp[i].ID]; dup {
			return fmt.Errorf("%w: %q", ErrDuplicateImpID, br.Imp[i].ID)
		}
		seen[br.Imp[i].ID] = struct{}{}
	}

	return nil
}
