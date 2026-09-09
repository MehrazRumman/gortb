package gortb

// Data allows additional data about the related object (e.g. user, content)
// to be specified by a data provider (OpenRTB 2.5 section 3.2.21).
type Data struct {
	ID      string      `json:"id,omitempty"`
	Name    string      `json:"name,omitempty"`
	Segment []Segment   `json:"segment,omitempty"`
	Ext     interface{} `json:"ext,omitempty"`
}
