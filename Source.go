package gortb

// Source describes the nature and behavior of the entity that is the source
// of the bid request upstream from the exchange (OpenRTB 2.5 section 3.2.2).
type Source struct {
	FD     int         `json:"fd,omitempty"`
	TID    string      `json:"tid,omitempty"`
	PChain string      `json:"pchain,omitempty"`
	Ext    interface{} `json:"ext,omitempty"`
}
