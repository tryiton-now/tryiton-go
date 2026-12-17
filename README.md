# TryItOn Go SDK — AI Virtual Try-On API

Official Go client for the [TryItOn](https://tryiton.now) virtual try-on API. Add photoreal AI virtual try-on for clothing, accessories, hairstyles, and tattoos to your Go application with a few lines of code.

[![Virtual try-on API: a shopper photo plus a product image returns a photo of the shopper wearing the product](https://raw.githubusercontent.com/tryiton-now/tryiton-go/main/.github/assets/try-on-hero.webp)](https://tryiton.now)

- Virtual clothing try-on and accessory try-on (eyewear, footwear, headwear, jewelry)
- Hairstyle and tattoo try-on
- Standard library only (no dependencies), context-aware, with a built-in job polling helper

Full API reference: [docs.tryiton.now](https://docs.tryiton.now) · Get an API key: [tryiton.now/app/developer](https://tryiton.now/app/developer)

## Installation

```bash
go get github.com/tryiton-now/tryiton-go/v2
```

Requires Go 1.20 or later.

## Quickstart: run a virtual try-on

Submit a garment and a model photo, then wait for the generated result image.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	tryiton "github.com/tryiton-now/tryiton-go/v2"
)

func main() {
	client, err := tryiton.New(os.Getenv("TRYITON_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Submit a clothing try-on
	jobID, err := client.TryOnFashion(ctx, tryiton.FashionParams{
		ModelImage:   "https://example.com/model.jpg",
		GarmentImage: "https://example.com/tshirt.jpg",
		Category:     "clothing",
		Subcategory:  "tops",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Poll until the job completes and return the output image URL(s)
	urls, err := client.WaitForResult(ctx, jobID, 2*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(urls[0]) // CDN URL, available for 72 hours
}
```

Image inputs accept a public URL or a base64 data URL (`data:image/png;base64,...`).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/tryiton-now/tryiton-go/main/.github/assets/job-lifecycle-dark.png">
  <img width="760" alt="Photo job lifecycle. POST /tryon/* returns 201 with a job id, and the job's credits are held. The job is then processing: poll GET /status/{id} every 2 seconds; most jobs finish within a minute. It ends as completed, with the result image URLs in output and the credits charged, or as failed, with the reason in error and the held credits released." src="https://raw.githubusercontent.com/tryiton-now/tryiton-go/main/.github/assets/job-lifecycle-light.png">
</picture>

A job is processing until it ends as completed or failed. Only completed jobs are charged.

## Core parameters

`TryOnFashion` covers clothing and accessory try-on. The most important fields of `FashionParams`:

| Field | Type | Required | Description |
| ----- | ---- | -------- | ----------- |
| `ModelImage` | string | Yes | URL or base64 data URL of the person. |
| `GarmentImage` | string | Yes | URL or base64 data URL of the garment or accessory. |
| `Category` | string | No | Item type: `auto`, `clothing`, `eyewear`, `footwear`, `headwear`, `jewelry`, `accessories`, or `others`. `auto` detects it for you. |
| `Subcategory` | string | No | Required for `clothing` (`tops`, `bottoms`, `dresses`), `jewelry`, and `accessories`. |

Additional options (`Mode` and `ModerationLevel` for clothing; `NumSamples` 1–4 and `OutputFormat` `png`/`jpeg` for every try-on, including hairstyle and tattoo) are documented in the [API reference](https://docs.tryiton.now).

## Other endpoints

```go
// Hairstyle try-on (see tryiton.Haircuts for all supported values)
client.TryOnHairstyle(ctx, tryiton.HairstyleParams{FaceImage: faceURL, Haircut: "BuzzCut", HairColor: "ash blonde"})

// Tattoo try-on — place it with free text...
client.TryOnTattoo(ctx, tryiton.TattooParams{BodyImage: bodyURL, DesignImage: designURL, Placement: "on the right forearm, small"})
// ...or pin the exact spot with a region box (normalized 0–1, from the image's top-left)
client.TryOnTattoo(ctx, tryiton.TattooParams{BodyImage: bodyURL, DesignImage: designURL, Region: &tryiton.TattooRegion{X: 0.32, Y: 0.18, W: 0.28, H: 0.34}})

// Poll a job manually, or check your credit balance
status, _ := client.GetStatus(ctx, jobID)  // *Status{ Status, Output, Error }
credits, _ := client.GetCredits(ctx)        // *Credits{ OnDemand, Subscription, Purchased, Reserved }
```

Credits are prepaid and never expire, and bigger packs cost less per credit. See the
[volume rates](https://docs.tryiton.now/docs/concepts/credits-and-pricing#volume-rates).

## Live try-on (real-time webcam)

[![Live virtual try-on: outfits swap on a moving shopper in real time](https://raw.githubusercontent.com/tryiton-now/tryiton-live/main/.github/assets/live-try-on.webp)](https://tryiton.now/virtual-fitting-room)

Your server prepares garments and starts sessions with the API key. The shopper's browser streams with the
[`tryiton-live`](https://www.npmjs.com/package/tryiton-live) package, using only the session-scoped response.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/tryiton-now/tryiton-live/main/.github/assets/live-architecture-dark.png">
  <img width="760" alt="Live try-on architecture. Your server keeps the API key and uses it to prepare garments and start sessions on the TryItOn API. It passes the start response, which holds no API key, to the shopper's browser. In the browser, tryiton-live opens the camera and streams the video over WebRTC to the media network, which returns the try-on video. The browser sends heartbeats, garment switches, failover and end to the TryItOn API with the session secret." src="https://raw.githubusercontent.com/tryiton-now/tryiton-live/main/.github/assets/live-architecture-light.png">
</picture>

```go
// Once per product, e.g. at catalog sync (cached per image + category):
garment, err := client.PrepareLiveGarment(ctx, tryiton.PrepareLiveGarmentParams{
	GarmentImage: productImageURL,
	Category:     "clothing",
	Subcategory:  "tops",
})

// When a shopper opens live try-on. Return start to the browser as-is:
start, err := client.StartLiveSession(ctx, tryiton.StartLiveSessionParams{
	GarmentID: garment.ID,                // the primary stream needs a garment at start
	EndUserID: shopperID,                 // one stream per end user
	Providers: []string{"primary", "backup"}, // tryiton-live's LIVE_PROVIDERS (0.7+)
})
json.NewEncoder(w).Encode(start) // the JSON tags reproduce the API response

client.GetLiveSession(ctx, start.Session.ID)  // *LiveSession{ Status, Seconds, CreditsCharged, Refunded, ... }
client.StopLiveSession(ctx, start.Session.ID) // end it from your server
client.GetLiveConfig(ctx)                     // *LiveConfig{ Enabled, SecondsPerCredit, MaxSeconds, ... }
```

Without a `GarmentID`, only the backup stream can start the session, so `Providers` must include `"backup"`.
`AllowedOrigin` is still accepted but has no effect now: stream credentials are scoped to the session.

Billing is per `SecondsPerCredit` seconds of streamed video, from the first try-on frame. Garment switches during a
session are free.

`PrepareLiveGarmentParams` also takes optional overrides:

```go
client.PrepareLiveGarment(ctx, tryiton.PrepareLiveGarmentParams{
	GarmentImage:  productImageURL,
	Category:      "footwear",
	DetailImages:  []string{sideViewURL, backViewURL},       // up to 3 extra views; they only sharpen the description
	Description:   "black leather knee-high boots",          // your description (max 200), used in the generated prompt
	Instructions:  "Replace only the shoes with the boots.", // or your own prompt (max 1000), used verbatim
	EnhancePrompt: tryiton.Bool(false),                      // keep the prompt as-is (nil = default true)
})
```

### Outfits

Combine 2–3 prepared garments into one outfit worn together. The outfit's `ID` works wherever a garment ID does
(`StartLiveSession`, the browser's `switchGarment`). To swap one item, prepare the new combination (cached) and switch to it.

```go
top, err := client.PrepareLiveGarment(ctx, tryiton.PrepareLiveGarmentParams{GarmentImage: shirtURL, Category: "clothing", Subcategory: "tops"})
trousers, err := client.PrepareLiveGarment(ctx, tryiton.PrepareLiveGarmentParams{GarmentImage: trousersURL, Category: "clothing", Subcategory: "bottoms"})
shoes, err := client.PrepareLiveGarment(ctx, tryiton.PrepareLiveGarmentParams{GarmentImage: shoesURL, Category: "footwear"})

outfit, err := client.PrepareLiveOutfit(ctx, tryiton.PrepareLiveOutfitParams{
	GarmentIDs: []string{top.ID, trousers.ID, shoes.ID},
})
// outfit.Category == "outfit", outfit.Items = the garment IDs top to bottom
start, err := client.StartLiveSession(ctx, tryiton.StartLiveSessionParams{GarmentID: outfit.ID, EndUserID: shopperID})

// Later the shopper picks another top: prepare that outfit and switch the running stream to it.
jacket, err := client.PrepareLiveGarment(ctx, tryiton.PrepareLiveGarmentParams{GarmentImage: jacketURL, Category: "clothing", Subcategory: "tops"})
next, err := client.PrepareLiveOutfit(ctx, tryiton.PrepareLiveOutfitParams{
	GarmentIDs: []string{jacket.ID, trousers.ID, shoes.ID},
})
// Send next.ID to the browser, which switches with tryiton-live: await live.switchGarment(id);
```

`PrepareLiveOutfitParams` also takes `Instructions` and `EnhancePrompt`, as above.

### Realtime editing (Aurele)

Steer the camera stream with a text prompt instead of a garment: a new outfit, a hair colour, a background. Add up
to 2 reference images, named in the prompt as `<Image1>` and `<Image2>`. Each new prompt replaces the last one.

```go
// Once per image (free, cached per image). Images that show nudity are refused.
capRef, err := client.UploadLiveReference(ctx, tryiton.UploadLiveReferenceParams{Image: capImageURL})

// Return start to the browser as-is, like a try-on session:
start, err := client.StartLiveSession(ctx, tryiton.StartLiveSessionParams{
	Prompt:    "Put the cap from <Image1> on the person and turn the background into a beach at sunset.",
	Images:    []string{capRef.ID},
	EndUserID: shopperID,
	Providers: []string{"primary", "backup"},
})

// In the browser (tryiton-live 0.6+): await live.setPrompt("Dye the hair pastel pink.");
```

Every prompt is checked first: one that isn't allowed fails with `422 PromptBlocked` and holds nothing. Edit
sessions have their own price and limits in `LiveConfig.RealtimeEditing` (from `GetLiveConfig`). See
[Aurele](https://tryiton.now/aurele) and the [docs](https://docs.tryiton.now).

### Session history

List your sessions, newest first, for usage reports or billing checks. Every session carries `CreditsCharged`,
`Refunded` (the held credit was given back for a failed connect, or support refunded it), `CreditsRefunded` (credits
support refunded by hand) and `APIKeyID` (the key that started it).

```go
params := tryiton.ListLiveSessionsParams{Limit: 100, Status: "ended"}
for {
	page, err := client.ListLiveSessions(ctx, params)
	if err != nil {
		return err
	}
	for _, s := range page.Sessions {
		fmt.Println(s.ID, s.CreditsCharged, s.Refunded)
	}
	if page.NextCursor == nil {
		break
	}
	params.Cursor = *page.NextCursor
}
```

Filters (all optional; zero values are left out): `Limit` (1–100, default 20), `Cursor`, `Status` (`"active"` |
`"ended"`), `EndReason`, `APIKeyID` and `Refunded: true` (only refunded sessions).

## Webhooks

Set up an endpoint in the dashboard and we POST a signed `tryon.completed` or `tryon.failed` event when a job
finishes, so you don't have to poll. `VerifyWebhook` checks the signature and returns the event. Pass the **raw**
body: decoded and re-encoded JSON doesn't verify.

```go
http.HandleFunc("/webhooks/tryiton", func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	event, err := tryiton.VerifyWebhook(body, r.Header, os.Getenv("TRYITON_WEBHOOK_SECRET"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)

	if event.Type == "tryon.completed" {
		data, _ := event.TryOnData()
		log.Println(data.JobID, data.Output)
	}
})
```

It returns an `*tryiton.Error` named `WebhookVerificationFailed` when a header is missing, the timestamp is more than
5 minutes off (`VerifyWebhookWithOptions` changes that), no signature matches or the body isn't JSON. See the
[webhooks guide](https://docs.tryiton.now/docs/guides/webhooks).

## Error handling

API and job failures are returned as `*tryiton.Error`, which carries the HTTP status code, the API error name and, when the API sends one, a stable error `Code`.

```go
urls, err := client.WaitForResult(ctx, jobID, 2*time.Second)
if err != nil {
	var apiErr *tryiton.Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Status, apiErr.Name, apiErr.Message) // e.g. 429, "OutOfCredits"
		if apiErr.Code == "OUT_OF_CREDITS" {
			// Code is optional ("" when absent) and the same in every language.
		}
	}
}
```

Branch on `Name` or `Code`, not on `Message`: the message is for people and may be translated.

Failed jobs come back from `WaitForResult` as an `*Error` with `Status` 0, `Name` `"ProcessingError"` and the job's
failure reason as `Message`.

## Notes

- Output image URLs expire 72 hours after completion. Download any results you want to keep.
- Failed jobs are never charged.

## Documentation

Full documentation, parameter reference, and guides: [docs.tryiton.now](https://docs.tryiton.now)

## Development

```bash
gofmt -l .        # must print nothing
go vet ./...
go test -race ./...
```

`testdata/sdk-cases.json` is the contract fixture shared by every TryItOn SDK. It's generated, so don't edit it here:
change `tryiton/backend/api-contract/sdk-cases.json` and run `node tryiton-sdk/sync-contract.mjs`. `contract_test.go`
runs every case against a local `httptest` server. Releases are git tags (`vX.Y.Z`); bump `Version` in `version.go`
to match and add the entry to [CHANGELOG.md](CHANGELOG.md). CI runs the checks above on Go 1.20, 1.21 and 1.22.

## License

MIT
