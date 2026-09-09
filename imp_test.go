package gortb

import (
	"encoding/json"
	"testing"
)

func TestImp(t *testing.T) {
	tests := []struct {
		name    string
		imp     *Imp
		wantErr error
	}{
		{
			name: "valid banner impression",
			imp: &Imp{
				ID:     "test-imp-1",
				Banner: &Banner{W: 300, H: 250},
			},
			wantErr: nil,
		},
		{
			name: "valid video impression",
			imp: &Imp{
				ID:    "test-imp-2",
				Video: &Video{MIMEs: []string{"video/mp4"}, W: 640, H: 480},
			},
			wantErr: nil,
		},
		{
			name: "valid audio impression",
			imp: &Imp{
				ID:    "test-imp-3",
				Audio: &Audio{MIMEs: []string{"audio/mp3"}},
			},
			wantErr: nil,
		},
		{
			name: "valid native impression",
			imp: &Imp{
				ID:     "test-imp-4",
				Native: &Native{Request: "{}"},
			},
			wantErr: nil,
		},
		{
			name: "valid multi-format impression",
			imp: &Imp{
				ID:     "test-imp-5",
				Banner: &Banner{W: 300, H: 250},
				Video:  &Video{MIMEs: []string{"video/mp4"}, W: 640, H: 480},
			},
			wantErr: nil,
		},
		{
			name: "valid impression with metrics and deals",
			imp: &Imp{
				ID:     "test-imp-6",
				Banner: &Banner{W: 300, H: 250},
				Metric: []Metric{{Type: "viewability", Value: 0.7, Vendor: "v"}},
				PMP:    &PMP{PrivateAuction: 1, Deals: []Deal{{ID: "deal-1"}}},
			},
			wantErr: nil,
		},
		{
			name: "missing ID",
			imp: &Imp{
				Banner: &Banner{W: 300, H: 250},
			},
			wantErr: ErrImpMissingID,
		},
		{
			name: "invalid instl value",
			imp: &Imp{
				ID:     "test-imp-7",
				Instl:  2,
				Banner: &Banner{W: 300, H: 250},
			},
			wantErr: ErrInvalidInstl,
		},
		{
			name: "invalid clickbrowser value",
			imp: &Imp{
				ID:           "test-imp-8",
				ClickBrowser: 2,
				Banner:       &Banner{W: 300, H: 250},
			},
			wantErr: ErrInvalidClickBrowser,
		},
		{
			name: "invalid secure value",
			imp: &Imp{
				ID:     "test-imp-9",
				Secure: 2,
				Banner: &Banner{W: 300, H: 250},
			},
			wantErr: ErrInvalidSecure,
		},
		{
			name: "negative bidfloor",
			imp: &Imp{
				ID:       "test-imp-10",
				BidFloor: -1.0,
				Banner:   &Banner{W: 300, H: 250},
			},
			wantErr: ErrInvalidBidFloor,
		},
		{
			name: "missing bidfloorcur with non-zero bidfloor",
			imp: &Imp{
				ID:          "test-imp-11",
				BidFloor:    1.0,
				BidFloorCur: "",
				Banner:      &Banner{W: 300, H: 250},
			},
			wantErr: ErrMissingBidFloorCur,
		},
		{
			name: "no media present",
			imp: &Imp{
				ID: "test-imp-12",
			},
			wantErr: ErrNoMediaPresent,
		},
		{
			name: "invalid nested banner",
			imp: &Imp{
				ID:     "test-imp-13",
				Banner: &Banner{},
			},
			wantErr: ErrInvalidBannerDimensions,
		},
		{
			name: "invalid nested video",
			imp: &Imp{
				ID:    "test-imp-14",
				Video: &Video{},
			},
			wantErr: ErrMissingMIMEsVideo,
		},
		{
			name: "invalid nested audio",
			imp: &Imp{
				ID:    "test-imp-15",
				Audio: &Audio{},
			},
			wantErr: ErrMissingMIMEsAudio,
		},
		{
			name: "invalid nested native",
			imp: &Imp{
				ID:     "test-imp-16",
				Native: &Native{},
			},
			wantErr: ErrMissingRequest,
		},
		{
			name: "invalid nested metric",
			imp: &Imp{
				ID:     "test-imp-17",
				Banner: &Banner{W: 300, H: 250},
				Metric: []Metric{{Value: 0.5}},
			},
			wantErr: ErrMissingType,
		},
		{
			name: "invalid nested deal",
			imp: &Imp{
				ID:     "test-imp-18",
				Banner: &Banner{W: 300, H: 250},
				PMP:    &PMP{Deals: []Deal{{}}},
			},
			wantErr: ErrMissingDealID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.imp.Validate()
			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("Imp.Validate() error = nil, wantErr = %v", tt.wantErr)
					return
				}
				if !containsErr(err, tt.wantErr) {
					t.Errorf("Imp.Validate() error = %v, wantErr = %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Errorf("Imp.Validate() error = %v, wantErr = nil", err)
			}
		})
	}
}

func TestImpWithJSON(t *testing.T) {
	jsonData := `{
		"id": "test-imp-1",
		"banner": {"w": 300, "h": 250},
		"bidfloor": 1.0,
		"bidfloorcur": "USD"
	}`

	var imp Imp
	err := json.Unmarshal([]byte(jsonData), &imp)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	err = imp.Validate()
	if err != nil {
		t.Errorf("Imp.Validate() error = %v, wantErr = nil", err)
	}
}
