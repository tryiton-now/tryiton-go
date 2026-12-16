# Changelog

All notable changes to the TryItOn Go SDK are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows
[Semantic Versioning](https://semver.org/). Versions are released as git tags (`vX.Y.Z`).

## [2.9.0] - 2026-12-16

### Added

- Live `providers` now take `"primary"` and `"backup"`. With them, the connection carries `stream` (what the browser
  joins) and `failover` instead of the older stream keys. Send tryiton-live's `LIVE_PROVIDERS` (0.7+).

### Deprecated

- The connection's `vidu`, `ikawn` and `backup` keys, and the older `providers` codes. They still work: an integration
  that sends no `providers` or the older codes gets the response it was built for.

## [2.8.0] - 2026-12-16

Realtime editing (Aurele): a live camera stream steered by a text prompt.

### Added

- `StartLiveSessionParams.Prompt` and `Images`: start a realtime editing session instead of a try-on session. The
  start response carries `Edit` (`*LiveEditInput`), the first prompt as the device applies it.
- `UploadLiveReference(ctx, UploadLiveReferenceParams{Image})`: upload a reference image for prompts (`<Image1>`,
  `<Image2>`). Returns a `*LiveReference`.
- `LiveConfig.RealtimeEditing` (`*LiveEditConfig`): the switch, price and limits of edit sessions.
- `LiveSession.Kind` (`"garment"` | `"edit"`) and `LiveSession.PromptCount`.

## [2.7.0] - 2026-12-12

### Added

- `Error.Code`: the API's optional, stable error code (for example `"OUT_OF_CREDITS"`), or `""` when the response has
  none. Branch on it instead of `Message`, which the API may translate.

## [2.6.0] - 2026-12-05

Live try-on's new backup stream.

### Added

- Eight new haircut values: ButterflyCut, FrenchBob, LowTaperFade, MiddlePart, ModernMullet, SlickBack, TexturedCrop and WolfCut (42 in all).
- `LiveConnection.Ikawn` (`*LiveIkawnConnection`): the backup stream's session, for the browser. Its `Session` is raw JSON, passed on as is.

### Changed

- Live try-on has a new primary stream and backup stream. With tryiton-live 0.5+, send
  `StartLiveSessionParams.Providers` as `[]string{"vidu", "ikawn"}` (tryiton-live's `LIVE_PROVIDERS`): a session can
  start on the backup stream while the primary stream is down, and fails over to the other stream if one fails to
  connect. With `Providers` nil, a session starts on the primary stream only.
- The primary stream needs a garment at start. Without `GarmentID`, only the backup stream can start a session, so
  `Providers` must include `"ikawn"`. Otherwise the start returns `503 LiveTryonUnavailable`.
- The server ignores codes it no longer serves. A `Providers` list holding only a retired code now acts like nil: it no
  longer turns the backup stream off.
- `connection.token` (`LiveConnection.Token`) is always null now. Browsers need tryiton-live 0.4+ to play the primary
  stream, and 0.5+ for the backup stream and failover in both directions.
- `AllowedOrigin` is still accepted and checked, but it has no effect now: stream credentials are scoped to the session.

## [2.5.2] - 2026-12-04

### Changed

- No code changes. README diagrams for the job lifecycle and live try-on. Version kept in step with the other SDKs.

## [2.5.1] - 2026-12-04

### Changed

- README: a try-on hero image (shopper photo + product image to result) and the live try-on loop. No code changes.

## [2.5.0] - 2026-12-04

### Added

- `VerifyWebhook(payload, header, secret)` and `VerifyWebhookWithOptions`: checks that a webhook request came from TryItOn and returns the event
  (`tryon.completed`, `tryon.failed`, `webhook.test`). Verifies the Standard Webhooks signature with your
  `whsec_` secret, accepts either secret during a rotation and rejects timestamps more than 5 minutes off.
  Raises `*Error` with `Name` `"WebhookVerificationFailed"` otherwise. `WebhookEvent` (with `TryOnData()`), `TryOnWebhookData`, `VerifyWebhookOptions` and the `WebhookVerificationFailed` constant.

## [2.4.0] - 2026-12-04

### Added

- `ListLiveSessions(ctx, ListLiveSessionsParams{Limit, Cursor, Status, EndReason, APIKeyID, Refunded})`: your API
  live sessions, newest first (`GET /live/sessions`). Returns a `*LiveSessionPage` (`Sessions`, `NextCursor`); pass
  `*NextCursor` as `Cursor` for the next page.
- `LiveSession` gains `APIKeyID` (the key that started the session), `Refunded` (the held credit was given back for a
  failed connect, or support refunded the session) and `CreditsRefunded` (credits support refunded by hand).
  `CreditsCharged` still shows what was charged.

## [2.3.0] - 2026-12-03

### Added

- `StartLiveSessionParams.Providers`: what the browser client can play, the primary stream included. Live sessions now
  have a backup stream by default: when the primary stream fails to connect, `tryiton-live` 0.4+ switches the same
  session to the backup (`"vidu"`). Send both streams to also start sessions on the backup while the primary
  stream is down, or the primary stream alone for no backup.
- `LiveConnection` gains `Vidu` (the RTC channel, backup stream only) and `Backup` (`"vidu"` when the session can switch). Its
  JSON writes an empty `Token` as `null` (backup stream), so a start response passed on to the browser keeps every field.

## [2.2.0] - 2026-11-27

### Added

- `PrepareLiveGarmentParams` takes optional overrides: `DetailImages` (up to 3 extra views that sharpen the
  description), `Description` (your item description, used in the generated prompt), `Instructions` (your own prompt,
  used verbatim) and `EnhancePrompt` (`*bool`; nil keeps the default `true`, `Bool(false)` turns it off).
- `PrepareLiveOutfit` and `PrepareLiveOutfitParams` (`POST /live/outfits`): combine 2 or 3 prepared garments into one
  outfit, returned as a `LiveGarment` whose `ID` works wherever a garment ID does.
- `LiveGarment` fields `Prompt`, `EnhancePrompt` and `Items` (an outfit's garment IDs top to bottom, nil for a single
  garment). `Category` can now also be `"outfit"`.
- `Bool` helper for optional boolean params.

### Deprecated

- `FashionParams.Mode` and `FashionParams.ModerationLevel`: the API ignores `mode` and validates `moderation_level` without applying it. Marked `Deprecated:`; removed in v3.

## [2.1.0] - 2026-11-26

### Added

- Live (real-time webcam) try-on endpoints: `GetLiveConfig`, `PrepareLiveGarment`, `StartLiveSession`,
  `GetLiveSession` and `StopLiveSession`, with their types (`LiveConfig`, `LiveGarment`, `LiveSession`,
  `LiveSessionStart`, ...). `json.Marshal` of a `LiveSessionStart` reproduces the API response for the browser.
- `Version` constant. Every request now sends `User-Agent: tryiton-go/<Version>`.
- `JobError` implements `json.Unmarshaler` and `json.Marshaler` (see Fixed).
- Contract tests against the fixture shared by all TryItOn SDKs (`testdata/sdk-cases.json`), and CI running
  `gofmt`, `go vet` and `go test -race` on Go 1.20, 1.21 and 1.22.

### Fixed

- API errors now carry the envelope's `error.name` and `error.message`. Before, `Error.Name` was `""` and
  `Error.Message` was `"HTTP 4xx"` for every API error. The older top-level `error`/`message` strings are still read.
- `GetStatus` and `WaitForResult` no longer fail with a `DecodeError` on a failed job. `GET /status` returns the
  failure reason as a plain string; it now decodes to `JobError{Name: "ProcessingError", Message: <reason>}`, and
  `WaitForResult` returns an `*Error` with `Status` 0, `Name` `"ProcessingError"` and the reason as `Message`.
  A `JobError` named `"ProcessingError"` marshals back to that plain string, so a `Status` re-marshals to the API shape.

### Changed

- The code is split from `tryiton.go` into `client.go`, `errors.go`, `tryon.go`, `status.go`, `live.go` and
  `version.go`. No API change.

## [2.0.0] - 2026-07-14

### Changed

- **Breaking:** `TryOnClothes` / `ClothesParams` are renamed to `TryOnFashion` / `FashionParams`, and the request goes
  to `POST /tryon/fashion` instead of `/tryon/clothes`. The module path is now `github.com/tryiton-now/tryiton-go/v2`.

## [1.1.0] - 2026-07-14

### Added

- `TattooParams.Region` (`TattooRegion`) to pin a tattoo to an exact spot on the body image.

## [1.0.0] - 2026-06-24

### Changed

- **Breaking:** removed the `seed`, `segmentation_free` and `garment_photo_type` clothing parameters.
- `NumSamples` (1-4) and `OutputFormat` (`png`/`jpeg`) apply to clothing, hairstyle and tattoo try-on.
  `ModerationLevel` is documented with `conservative`, `permissive` and `none`.

## [0.1.0] - 2026-06-22

### Added

- Initial release: clothing, hairstyle and tattoo try-on, `GetStatus`, `WaitForResult` and `GetCredits`.

[Unreleased]: https://github.com/tryiton-now/tryiton-go/compare/v2.7.0...HEAD
[2.7.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.6.0...v2.7.0
[2.6.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.5.2...v2.6.0
[2.5.2]: https://github.com/tryiton-now/tryiton-go/compare/v2.5.1...v2.5.2
[2.5.1]: https://github.com/tryiton-now/tryiton-go/compare/v2.5.0...v2.5.1
[2.5.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.4.0...v2.5.0
[2.4.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.2.0...v2.3.0
[2.2.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.1.0...v2.2.0
[2.1.0]: https://github.com/tryiton-now/tryiton-go/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/tryiton-now/tryiton-go/compare/v1.1.0...v2.0.0
[1.1.0]: https://github.com/tryiton-now/tryiton-go/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/tryiton-now/tryiton-go/compare/v0.1.0...v1.0.0
[0.1.0]: https://github.com/tryiton-now/tryiton-go/releases/tag/v0.1.0
