package gortb

// Publisher describes the publisher of the media in which the ad will be
// displayed (OpenRTB 2.5 section 3.2.15).
type Publisher struct {
	ID     string      `json:"id,omitempty"`
	Name   string      `json:"name,omitempty"`
	Cat    []string    `json:"cat,omitempty"`
	Domain string      `json:"domain,omitempty"`
	Ext    interface{} `json:"ext,omitempty"`
}
