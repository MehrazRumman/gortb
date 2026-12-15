# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.2.0] - 2026-12-16

### Fixed

- `App.Validate` no longer requires `ID`. OpenRTB 2.5 section 3.2.14 lists it
  as recommended, as it does `site.id`. The `id` key is now omitted when empty.
- `Video.Validate` no longer requires `W` and `H`, which section 3.2.7 lists
  as recommended.

### Added

- `BidRequest.Validate` rejects duplicate impression IDs with
  `ErrDuplicateImpID` (section 3.2.4 requires them to be unique).
- Runnable examples for `BidRequest.Validate` and `BidResponse.Validate`.

### Changed

- `SeatBid.Validate` wraps bid errors as `invalid bid: ...`. Use `errors.Is`
  rather than comparing error strings.
- Source file names are now all lowercase.

### Deprecated

- `ErrMissingAppID` and `ErrMissingDimensions` are no longer returned by any
  validator.

## [1.1.0] - 2026-09-10

### Fixed

- `Content.ProdQ` now serialises as `prodq` (production quality) as defined by
  OpenRTB 2.5 section 3.2.16. It was previously misspelt `probq` and renamed
  from `Probq`.
- `Deal.WADomain` now serialises as `wadomain` (allowed advertiser domains) as
  defined by section 3.2.12. It was previously `wadmin` and named `WAdmin`.
- `Banner.ExpDir` is now `[]int` to match the spec's integer array; validation
  checks every entry is in the range 1 to 6.
- `Banner.W`, `Banner.H`, `Format.W` and `Format.H` are omitted from JSON when
  zero, so ratio-based formats no longer emit `"w":0,"h":0`.
- `Metric.Validate` no longer rejects a zero `Value`. A probability of 0.0 is
  a legitimate metric value.
- `BidResponse.Validate` no longer rejects a response with no `SeatBids`. Per
  section 4.2.1 that is a valid no-bid; the `seatbid` key is now omitted from
  JSON when empty.
- `Imp.Validate` no longer rejects impressions that offer more than one media
  type. OpenRTB 2.5 permits multi-format impressions.
- Removed stray whitespace inside several `Device` struct tags.

### Added

- `Imp.Validate` now validates nested `Banner`, `Video`, `Audio`, `Native`,
  `Metric` and `PMP.Deals` objects.
- `BidRequest.Validate` now validates the `App` object when present.
- `ErrImpMissingID` for an impression without an ID (previously the bid
  request's `ErrMissingID` was reused, giving a misleading message).
- `ErrMissingSiteOrApp` sentinel error (previously an unexported inline error).
- Package documentation and doc comments on every exported type.
- Round-trip and JSON key tests that cover every object in the request tree.
- `CHANGELOG.md`.

### Changed

- CI now uses `actions/checkout@v4` and `actions/setup-go@v5`, tests against
  Go 1.13, `oldstable` and `stable`, runs `go vet` and the race detector, and
  fails on unformatted code.
- README rewritten: the quick start example previously referenced a
  non-existent `Impression` type and `Marshal()` method.

### Deprecated

- `ErrMultipleMedia`, `ErrMissingValue` and `ErrMissingSeatBids` are no longer
  returned by any validator. They remain exported so existing code compiles.

## [1.0.1]

- Initial public release covering the OpenRTB 2.5 object model with
  validation for request and response objects.

[Unreleased]: https://github.com/MehrazRumman/gortb/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/MehrazRumman/gortb/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/MehrazRumman/gortb/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/MehrazRumman/gortb/releases/tag/v1.0.1
