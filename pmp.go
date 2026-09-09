package gortb

// PMP is the private marketplace container for direct deals between buyers
// and sellers that may pertain to this impression (OpenRTB 2.5 section 3.2.11).
type PMP struct {
	PrivateAuction int         `json:"private_auction,omitempty" default:"0"`
	Deals          []Deal      `json:"deals,omitempty"`
	Ext            interface{} `json:"ext,omitempty"`
}
