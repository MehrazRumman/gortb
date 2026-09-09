package gortb

// Regs contains any legal, governmental, or industry regulations that apply
// to the request, such as COPPA (OpenRTB 2.5 section 3.2.3).
type Regs struct {
	COPPA int         `json:"coppa,omitempty"`
	Ext   interface{} `json:"ext,omitempty"`
}
