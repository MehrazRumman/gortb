package gortb

import (
	"errors"
)

var (
	ErrInvalidBids = errors.New("seatbid must contain at least one bid")
)

// SeatBid groups one or more bids from a single bidder seat
// (OpenRTB 2.5 section 4.2.2).
type SeatBid struct {
	Bids  []Bid       `json:"bid" binding:"required"`
	Seat  string      `json:"seat,omitempty"`
	Group int         `json:"group,omitempty" default:"0"`
	Ext   interface{} `json:"ext,omitempty"`
}

// Validate performs validation on the SeatBid object according to OpenRTB 2.5
// rules. Every Bid within it is validated as well.
func (sb *SeatBid) Validate() error {
	if len(sb.Bids) == 0 {
		return ErrInvalidBids
	}

	for _, bid := range sb.Bids {
		if err := bid.Validate(); err != nil {
			return err
		}
	}

	return nil
}
