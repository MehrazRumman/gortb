package gortb

// Format represents an allowed size (W and H) or flexible ratio (WRatio,
// HRatio and WMin) for a banner impression (OpenRTB 2.5 section 3.2.10).
type Format struct {
	W      int         `json:"w,omitempty"`
	H      int         `json:"h,omitempty"`
	WRatio int         `json:"wratio,omitempty"`
	HRatio int         `json:"hratio,omitempty"`
	WMin   int         `json:"wmin,omitempty"`
	Ext    interface{} `json:"ext,omitempty"`
}
