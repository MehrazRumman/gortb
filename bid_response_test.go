package gortb

import (
	"encoding/json"
	"testing"
)

func TestBidResponse(t *testing.T) {
	tests := []struct {
		name    string
		resp    *BidResponse
		wantErr error
	}{
		{
			name: "valid response",
			resp: &BidResponse{
				ID: "test-id",
				SeatBids: []SeatBid{
					{
						Bids: []Bid{
							{
								ID:    "1",
								ImpID: "1",
								Price: 1.0,
							},
						},
					},
				},
			},
			wantErr: nil,
		},
		{
			name: "valid no-bid response",
			resp: &BidResponse{
				ID:  "test-id",
				NBR: 2,
			},
			wantErr: nil,
		},
		{
			name: "missing id",
			resp: &BidResponse{
				SeatBids: []SeatBid{
					{
						Bids: []Bid{
							{
								ID:    "1",
								ImpID: "1",
								Price: 1.0,
							},
						},
					},
				},
			},
			wantErr: ErrMissingResponseID,
		},
		{
			name: "seatbid without bids",
			resp: &BidResponse{
				ID:       "test-id",
				SeatBids: []SeatBid{{Seat: "seat-1"}},
			},
			wantErr: ErrInvalidBids,
		},
		{
			name: "invalid nested bid",
			resp: &BidResponse{
				ID: "test-id",
				SeatBids: []SeatBid{
					{
						Bids: []Bid{{ID: "1", ImpID: "1", Price: 0}},
					},
				},
			},
			wantErr: ErrInvalidPrice,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.resp.Validate()
			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("BidResponse.Validate() error = nil, wantErr = %v", tt.wantErr)
					return
				}
				if !containsErr(err, tt.wantErr) {
					t.Errorf("BidResponse.Validate() error = %v, wantErr = %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Errorf("BidResponse.Validate() error = %v, wantErr = nil", err)
			}
		})
	}
}

func TestBidResponseNoBidJSON(t *testing.T) {
	resp := BidResponse{ID: "test-id", NBR: 2}
	out, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	want := `{"id":"test-id","nbr":2}`
	if string(out) != want {
		t.Errorf("no-bid JSON = %s, want %s", out, want)
	}
}
