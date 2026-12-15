package gortb

import (
	"errors"
)

// Validation errors for App
var (
	ErrInvalidPrivacyPolicy = errors.New("app privacy policy must be 0 or 1")
	ErrInvalidPaid          = errors.New("app paid field must be 0 or 1")

	// ErrMissingAppID is no longer returned by App.Validate. OpenRTB 2.5
	// section 3.2.14 lists app.id as recommended, not required, matching
	// site.id. It is kept so existing code that references it still compiles.
	//
	// Deprecated: an App without an ID is valid.
	ErrMissingAppID = errors.New("app missing required ID")
)

// App describes the non-browser application in which the ad will be shown.
// Only applicable and recommended for native apps (OpenRTB 2.5 section 3.2.14).
type App struct {
	ID            string      `json:"id,omitempty"`
	Name          string      `json:"name,omitempty"`
	Bundle        string      `json:"bundle,omitempty"`
	Domain        string      `json:"domain,omitempty"`
	StoreURL      string      `json:"storeurl,omitempty"`
	Cat           []string    `json:"cat,omitempty"`
	SectionCat    []string    `json:"sectioncat,omitempty"`
	PageCat       []string    `json:"pagecat,omitempty"`
	Ver           string      `json:"ver,omitempty"`
	PrivacyPolicy int         `json:"privacypolicy,omitempty"`
	Paid          int         `json:"paid,omitempty"`
	Publisher     *Publisher  `json:"publisher,omitempty"`
	Content       *Content    `json:"content,omitempty"`
	Keywords      string      `json:"keywords,omitempty"`
	Ext           interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the App object according to OpenRTB 2.5 rules
func (a *App) Validate() error {
	// Validate privacy policy field
	if a.PrivacyPolicy != 0 && a.PrivacyPolicy != 1 {
		return ErrInvalidPrivacyPolicy
	}

	// Validate paid field
	if a.Paid != 0 && a.Paid != 1 {
		return ErrInvalidPaid
	}

	return nil
}
