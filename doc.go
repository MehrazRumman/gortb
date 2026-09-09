// Package gortb implements the OpenRTB 2.5 specification for Go.
//
// It provides Go types for every object in the OpenRTB 2.5 bid request and
// bid response, with JSON struct tags that match the wire format described
// in the specification. Objects that carry required fields or constrained
// values expose a Validate method that checks them against the spec.
//
// Only the standard library is used, so the package has no external
// dependencies.
//
// A minimal bid request:
//
//	req := &gortb.BidRequest{
//		ID: "req-1",
//		Imp: []gortb.Imp{{
//			ID:     "imp-1",
//			Banner: &gortb.Banner{W: 300, H: 250},
//		}},
//		Site: &gortb.Site{ID: "site-1", Domain: "example.com"},
//	}
//	if err := req.Validate(); err != nil {
//		// handle invalid request
//	}
//	body, err := json.Marshal(req)
//
// See https://iabtechlab.com/standards/openrtb/ for the specification.
package gortb
