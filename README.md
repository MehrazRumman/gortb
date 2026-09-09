# GoRTB (OpenRTB 2.5)

[![Go Reference](https://pkg.go.dev/badge/github.com/MehrazRumman/gortb.svg)](https://pkg.go.dev/github.com/MehrazRumman/gortb)
[![Go Test](https://github.com/MehrazRumman/gortb/actions/workflows/go.yml/badge.svg)](https://github.com/MehrazRumman/gortb/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/MehrazRumman/gortb)](https://goreportcard.com/report/github.com/MehrazRumman/gortb)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

GoRTB is a Go implementation of the [OpenRTB 2.5](https://iabtechlab.com/standards/openrtb/) (Real-Time Bidding) specification. It gives you typed structs for every request and response object in the spec, JSON tags that match the wire format, and `Validate()` methods that enforce the spec's required fields and value ranges.

## Features

- Every OpenRTB 2.5 request and response object: `BidRequest`, `Imp`, `Banner`, `Video`, `Audio`, `Native`, `PMP`, `Deal`, `Site`, `App`, `Device`, `Geo`, `User`, `Content`, `Source`, `Regs`, `BidResponse`, `SeatBid`, `Bid` and the rest
- JSON struct tags matching the specification, with optional fields omitted when empty
- `Validate()` on request and response objects, applied recursively (a `BidRequest` validates its impressions, and each `Imp` validates its banner, video, audio, native, metric and deal objects)
- Exported sentinel errors (`ErrMissingID`, `ErrNoMediaPresent`, `ErrInvalidPrice`, ...) so callers can react to specific failures
- Multi-format impressions (an `Imp` with more than one media object) are supported
- Standard library only, no external dependencies

## Requirements

Go 1.13 or later. CI runs against the oldest supported version and the two most recent stable releases.

## Installation

```bash
go get github.com/MehrazRumman/gortb
```

## Quick Start

### Building and sending a bid request

```go
package main

import (
	"encoding/json"
	"fmt"

	"github.com/MehrazRumman/gortb"
)

func main() {
	req := &gortb.BidRequest{
		ID: "bid-req-1",
		Imp: []gortb.Imp{{
			ID: "imp-1",
			Banner: &gortb.Banner{
				W: 300,
				H: 250,
			},
			BidFloor:    0.5,
			BidFloorCur: "USD",
		}},
		Site: &gortb.Site{
			ID:     "site-1",
			Domain: "example.com",
			Page:   "https://example.com/article",
		},
		Device: &gortb.Device{
			UA: "Mozilla/5.0",
			IP: "192.0.2.1",
		},
		TMax: 120,
		Cur:  []string{"USD"},
	}

	if err := req.Validate(); err != nil {
		panic(err)
	}

	body, err := json.Marshal(req)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Bid Request: %s\n", body)
}
```

### Parsing and validating a bid response

```go
var resp gortb.BidResponse
if err := json.Unmarshal(body, &resp); err != nil {
	return err
}
if err := resp.Validate(); err != nil {
	return err
}

// An empty SeatBids slice is a valid no-bid; NBR carries the reason code.
for _, seat := range resp.SeatBids {
	for _, bid := range seat.Bids {
		fmt.Println(bid.ImpID, bid.Price, bid.DealID)
	}
}
```

### Handling validation errors

Validation errors are exported sentinels. Nested failures are wrapped with context (for example `invalid impression: invalid banner: banner must have either w/h or format specified`) using `%w`, so `errors.Is` matches them at any depth.

```go
if err := req.Validate(); err != nil {
	switch {
	case errors.Is(err, gortb.ErrMissingID), errors.Is(err, gortb.ErrMissingImp):
		// reject as malformed
	case errors.Is(err, gortb.ErrNoMediaPresent):
		// impression offers no banner, video, audio or native object
	default:
		log.Printf("invalid bid request: %v", err)
	}
}
```

## Validation rules

| Object | Rules enforced |
| --- | --- |
| `BidRequest` | `ID` and at least one `Imp` are required; exactly one of `Site` or `App` must be set; `App` and every `Imp` are validated |
| `Imp` | `ID` required; at least one of `Banner`, `Video`, `Audio`, `Native`; `Instl`, `ClickBrowser`, `Secure` must be 0 or 1; `BidFloor` must be non-negative and carry a `BidFloorCur` when positive; nested media, `Metric` and `PMP.Deals` are validated |
| `Banner` | `W`/`H` or at least one `Format`; `TopFrame` and `VCM` must be 0 or 1; every `ExpDir` value must be 1 to 6 |
| `Video` | `MIMEs`, `W` and `H` required |
| `Audio` | `MIMEs` required |
| `Native` | `Request` required |
| `Metric` | `Type` required |
| `App` | `ID` required; `PrivacyPolicy` and `Paid` must be 0 or 1 |
| `Deal` | `ID` required |
| `BidResponse` | `ID` required; every `SeatBid` is validated; no `SeatBids` is a valid no-bid |
| `SeatBid` | at least one `Bid`, each validated |
| `Bid` | `ID`, `ImpID` required; `Price` must be greater than 0 |

Objects not listed above (`Site`, `Device`, `Geo`, `User`, `Content`, and so on) have no required fields in the spec and therefore no `Validate()` method.

## Extensions

Every object has an `Ext interface{}` field for exchange-specific extensions. Assign any JSON-serialisable value to it; when unmarshaling it will be populated as `map[string]interface{}`. GDPR consent signalling as defined by the IAB's OpenRTB 2.5 GDPR addendum is carried in `Regs.Ext` and `User.Ext`.

## Documentation

Full API documentation is on [pkg.go.dev](https://pkg.go.dev/github.com/MehrazRumman/gortb). See [CHANGELOG.md](CHANGELOG.md) for release notes.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines. Run the checks locally with:

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Support

If you encounter any issues or have questions, please file an issue on the [GitHub issue tracker](https://github.com/MehrazRumman/gortb/issues).

## Acknowledgments

- The IAB Tech Lab OpenRTB 2.5 specification
- The Go community for their valuable feedback and contributions
