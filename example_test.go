package gortb_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/MehrazRumman/gortb"
)

func ExampleBidRequest_Validate() {
	req := &gortb.BidRequest{
		ID: "req-1",
		Imp: []gortb.Imp{{
			ID:     "imp-1",
			Banner: &gortb.Banner{W: 300, H: 250},
		}},
		Site: &gortb.Site{ID: "site-1", Domain: "example.com"},
	}
	if err := req.Validate(); err != nil {
		fmt.Println("invalid:", err)
		return
	}

	body, _ := json.Marshal(req)
	fmt.Println(string(body))
	// Output: {"id":"req-1","imp":[{"id":"imp-1","banner":{"w":300,"h":250}}],"site":{"id":"site-1","domain":"example.com"}}
}

func ExampleBidRequest_Validate_errors() {
	req := &gortb.BidRequest{
		ID:   "req-1",
		Imp:  []gortb.Imp{{ID: "imp-1"}},
		Site: &gortb.Site{},
	}

	err := req.Validate()
	fmt.Println(err)
	fmt.Println(errors.Is(err, gortb.ErrNoMediaPresent))
	// Output:
	// invalid impression: impression must have at least one of: banner, video, audio, or native
	// true
}

func ExampleBidResponse_Validate() {
	body := []byte(`{"id":"req-1","seatbid":[{"seat":"buyer-1","bid":[{"id":"b1","impid":"imp-1","price":1.25}]}],"cur":"USD"}`)

	var resp gortb.BidResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		fmt.Println("decode:", err)
		return
	}
	if err := resp.Validate(); err != nil {
		fmt.Println("invalid:", err)
		return
	}

	for _, seat := range resp.SeatBids {
		for _, bid := range seat.Bids {
			fmt.Printf("%s bid %.2f %s on %s\n", seat.Seat, bid.Price, resp.Cur, bid.ImpID)
		}
	}
	// Output: buyer-1 bid 1.25 USD on imp-1
}
