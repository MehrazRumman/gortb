package gortb

// Producer defines the producer of the content in which the ad will be
// shown (OpenRTB 2.5 section 3.2.17).
type Producer struct {
	ID     string      `json:"id,omitempty"`
	Name   string      `json:"name,omitempty"`
	Cat    []string    `json:"cat,omitempty"`
	Domain string      `json:"domain,omitempty"`
	Ext    interface{} `json:"ext,omitempty"`
}
