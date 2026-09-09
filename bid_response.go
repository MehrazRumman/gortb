package gortb

import (
	"errors"
	"fmt"
)

// Validation errors for BidResponse
var (
	ErrMissingResponseID = errors.New("bid response missing required ID")

	// ErrMissingSeatBids is no longer returned by BidResponse.Validate. Per
	// OpenRTB 2.5 section 4.2.1, seatbid is only required if a bid is being
	// made; a response with no seatbid is a valid no-bid. It is kept so
	// existing code that references it still compiles.
	//
	// Deprecated: an empty seatbid array is a valid no-bid response.
	ErrMissingSeatBids = errors.New("bid response missing required seat bids")
)

// BidResponse is the top-level bid response object (OpenRTB 2.5 section 4.2.1).
// A response with no SeatBids signals no-bid; NBR may carry the reason.
type BidResponse struct {
	ID         string      `json:"id" binding:"required"`
	SeatBids   []SeatBid   `json:"seatbid,omitempty"`
	BidID      string      `json:"bidid,omitempty"`
	Cur        string      `json:"cur,omitempty" default:"USD"`
	CustomData string      `json:"customdata,omitempty"`
	NBR        int         `json:"nbr,omitempty"`
	Ext        interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the BidResponse object according to OpenRTB
// 2.5 rules. Every SeatBid, and every Bid within it, is validated as well.
func (br *BidResponse) Validate() error {
	// Check required ID field
	if br.ID == "" {
		return ErrMissingResponseID
	}

	// Validate each SeatBid. An empty list is a valid no-bid response.
	for i := range br.SeatBids {
		if err := br.SeatBids[i].Validate(); err != nil {
			return fmt.Errorf("invalid seatbid: %w", err)
		}
	}

	return nil
}
