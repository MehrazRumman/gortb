package gortb

// Segment is a key-value pair conveying specific units of data provided by
// a Data object (OpenRTB 2.5 section 3.2.22).
type Segment struct {
	ID    string      `json:"id,omitempty"`
	Name  string      `json:"name,omitempty"`
	Value string      `json:"value,omitempty"`
	Ext   interface{} `json:"ext,omitempty"`
}
