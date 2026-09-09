package gortb

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// containsErr reports whether got is want or wraps it (the validators wrap
// nested errors with fmt.Errorf("...: %w", err)).
func containsErr(got, want error) bool {
	return errors.Is(got, want)
}

func fullBidRequest() *BidRequest {
	return &BidRequest{
		ID: "req-1",
		Imp: []Imp{{
			ID:     "imp-1",
			Metric: []Metric{{Type: "viewability", Value: 0.85, Vendor: "vendor"}},
			Banner: &Banner{
				Format: []Format{{W: 300, H: 250}, {WRatio: 16, HRatio: 9, WMin: 160}},
				W:      300,
				H:      250,
				BType:  []int{4},
				BAttr:  []int{1, 3},
				Pos:    1,
				Mimes:  []string{"image/jpeg"},
				ExpDir: []int{2, 4},
				API:    []int{3, 5},
				ID:     "banner-1",
			},
			Video: &Video{
				MIMEs:          []string{"video/mp4"},
				MinDuration:    5,
				MaxDuration:    30,
				Protocols:      []int{2, 3},
				W:              640,
				H:              480,
				StartDelay:     0,
				Placement:      1,
				Linearity:      1,
				Skip:           1,
				PlaybackMethod: []int{1},
				CompanionAd:    []Banner{{W: 300, H: 250}},
			},
			Audio:  &Audio{MIMEs: []string{"audio/mp3"}, Feed: 1, NVol: 2},
			Native: &Native{Request: `{"ver":"1.2"}`, Ver: "1.2"},
			PMP: &PMP{
				PrivateAuction: 1,
				Deals: []Deal{{
					ID:          "deal-1",
					BidFloor:    2.5,
					BidFloorCur: "USD",
					At:          1,
					WSeat:       []string{"seat-1"},
					WADomain:    []string{"advertiser.com"},
				}},
			},
			DisplayManager:    "sdk",
			DisplayManagerVer: "1.0",
			Instl:             1,
			TagID:             "tag-1",
			BidFloor:          1.25,
			BidFloorCur:       "USD",
			Secure:            1,
			Exp:               300,
		}},
		Site: &Site{
			ID:            "site-1",
			Name:          "Example",
			Domain:        "example.com",
			Cat:           []string{"IAB1"},
			Page:          "https://example.com/page",
			Ref:           "https://ref.example.com",
			Mobile:        1,
			PrivacyPolicy: 1,
			Publisher:     &Publisher{ID: "pub-1", Name: "Publisher", Domain: "pub.example.com"},
			Content: &Content{
				ID:       "content-1",
				Title:    "Title",
				Producer: &Producer{ID: "prod-1", Name: "Producer"},
				ProdQ:    1,
				Context:  1,
				Length:   120,
				Language: "en",
				Data:     []Data{{ID: "d1", Name: "provider", Segment: []Segment{{ID: "s1", Name: "seg", Value: "v"}}}},
			},
			Keywords: "a,b",
		},
		Device: &Device{
			UA:             "Mozilla/5.0",
			Geo:            &Geo{Lat: 40.7, Lon: -74.0, Type: 2, Country: "USA", Region: "NY", City: "New York", Zip: "10001", UTCOffset: -300},
			DNT:            0,
			LMT:            1,
			IP:             "192.0.2.1",
			IPv6:           "2001:db8::1",
			DeviceType:     4,
			Make:           "Apple",
			Model:          "iPhone",
			OS:             "iOS",
			OSV:            "17.0",
			H:              2532,
			W:              1170,
			PXRatio:        3,
			JS:             1,
			Language:       "en",
			Carrier:        "Carrier",
			MCCMNC:         "310-260",
			ConnectionType: 2,
			IFA:            "ifa-1",
		},
		User: &User{
			ID:       "user-1",
			BuyerUID: "buyer-1",
			YOB:      1990,
			Gender:   "O",
			Keywords: "k",
			Geo:      &Geo{Country: "USA"},
			Data:     []Data{{ID: "d2"}},
		},
		Test:    1,
		At:      1,
		TMax:    120,
		WSeat:   []string{"seat-1"},
		BSeat:   []string{"seat-2"},
		AllImps: 1,
		Cur:     []string{"USD"},
		WLang:   []string{"en"},
		BCat:    []string{"IAB25"},
		BAdv:    []string{"blocked.example.com"},
		BApp:    []string{"com.blocked.app"},
		Source:  &Source{FD: 1, TID: "tid-1", PChain: "chain"},
		Regs:    &Regs{COPPA: 1},
	}
}

func TestBidRequestRoundTrip(t *testing.T) {
	in := fullBidRequest()
	if err := in.Validate(); err != nil {
		t.Fatalf("Validate() on full request: %v", err)
	}

	body, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var out BidRequest
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(in, &out) {
		t.Errorf("round trip mismatch\n in: %+v\nout: %+v", in, &out)
	}
}

// TestBidRequestJSONKeys checks a sample of wire-format keys that are easy to
// get wrong against the OpenRTB 2.5 specification.
func TestBidRequestJSONKeys(t *testing.T) {
	body, err := json.Marshal(fullBidRequest())
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("Unmarshal to map: %v", err)
	}

	get := func(path ...string) interface{} {
		var cur interface{} = m
		for _, p := range path {
			switch node := cur.(type) {
			case map[string]interface{}:
				cur = node[p]
			case []interface{}:
				cur = node[0]
				cur = cur.(map[string]interface{})[p]
			default:
				return nil
			}
		}
		return cur
	}

	checks := map[string][]string{
		"site.content.prodq":            {"site", "content", "prodq"},
		"site.content.len":              {"site", "content", "len"},
		"imp[0].pmp.private_auction":    {"imp", "pmp", "private_auction"},
		"imp[0].pmp.deals[0].wadomain":  {"imp", "pmp", "deals", "wadomain"},
		"imp[0].banner.expdir":          {"imp", "banner", "expdir"},
		"imp[0].video.playbackmethod":   {"imp", "video", "playbackmethod"},
		"imp[0].displaymanagerver":      {"imp", "displaymanagerver"},
		"device.mccmnc":                 {"device", "mccmnc"},
		"device.geo.utcoffset":          {"device", "geo", "utcoffset"},
		"user.buyeruid":                 {"user", "buyeruid"},
		"source.pchain":                 {"source", "pchain"},
		"regs.coppa":                    {"regs", "coppa"},
		"imp[0].native.request":         {"imp", "native", "request"},
		"site.content.data[0].segment":  {"site", "content", "data", "segment"},
		"imp[0].metric[0].vendor":       {"imp", "metric", "vendor"},
		"imp[0].banner.format[0].w":     {"imp", "banner", "format", "w"},
		"imp[0].video.companionad[0].w": {"imp", "video", "companionad", "w"},
	}
	for name, path := range checks {
		if get(path...) == nil {
			t.Errorf("expected key %s in marshaled JSON", name)
		}
	}

	// Ratio-only formats must not emit zero w/h.
	formats := get("imp", "banner", "format").([]interface{})
	ratio := formats[1].(map[string]interface{})
	if _, ok := ratio["w"]; ok {
		t.Errorf("ratio-based format should omit w, got %v", ratio)
	}
	if _, ok := ratio["h"]; ok {
		t.Errorf("ratio-based format should omit h, got %v", ratio)
	}
}

func TestBidResponseRoundTrip(t *testing.T) {
	in := &BidResponse{
		ID:    "resp-1",
		BidID: "bid-batch-1",
		Cur:   "USD",
		SeatBids: []SeatBid{{
			Seat:  "seat-1",
			Group: 0,
			Bids: []Bid{{
				ID:             "bid-1",
				ImpID:          "imp-1",
				Price:          2.5,
				NURL:           "https://win.example.com",
				BURL:           "https://bill.example.com",
				LURL:           "https://loss.example.com",
				AdM:            "<div></div>",
				AdID:           "ad-1",
				ADomain:        []string{"advertiser.com"},
				Bundle:         "com.example.app",
				IURL:           "https://img.example.com",
				CID:            "campaign-1",
				CRID:           "creative-1",
				Tactic:         "t",
				Cat:            []string{"IAB1"},
				Attr:           []int{1},
				API:            3,
				Protocol:       2,
				QAGMediaRating: 1,
				Language:       "en",
				DealID:         "deal-1",
				W:              300,
				H:              250,
				Exp:            300,
			}},
		}},
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("Validate() on full response: %v", err)
	}

	body, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var out BidResponse
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(in, &out) {
		t.Errorf("round trip mismatch\n in: %+v\nout: %+v", in, &out)
	}
}

func TestNestedErrorsUnwrap(t *testing.T) {
	req := &BidRequest{
		ID:   "req-1",
		Imp:  []Imp{{ID: "imp-1", Banner: &Banner{}}},
		Site: &Site{},
	}
	err := req.Validate()
	if !errors.Is(err, ErrInvalidBannerDimensions) {
		t.Errorf("errors.Is(%v, ErrInvalidBannerDimensions) = false, want true", err)
	}
}
