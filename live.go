package tryiton

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Live (real-time webcam) try-on. These calls run on your server with the API
// key. The end user's browser streams with the `tryiton-live` npm package,
// using the response of StartLiveSession (session-scoped credentials, never
// your API key).

// LiveConfig is live try-on availability and pricing for your account.
// SecondsPerCredit is the seconds of streaming one credit buys, MaxSeconds the
// longest session allowed, MinCredits the credits needed to start a session and
// MaxConcurrentSessions the parallel sessions allowed per account.
// RealtimeEditing is the switch, price and limits of realtime editing
// (StartLiveSession with a Prompt), or nil when the API doesn't send it.
type LiveConfig struct {
	Enabled               bool            `json:"enabled"`
	SecondsPerCredit      int             `json:"secondsPerCredit"`
	MaxSeconds            int             `json:"maxSeconds"`
	MinCredits            int             `json:"minCredits"`
	MaxConcurrentSessions int             `json:"maxConcurrentSessions"`
	RealtimeEditing       *LiveEditConfig `json:"realtimeEditing,omitempty"`
}

// LiveEditConfig is realtime editing availability, pricing and limits, as in
// LiveConfig.RealtimeEditing. SecondsPerCredit is the seconds of streaming one
// credit buys in an edit session and MinCredits the credits needed to start
// one. MaxPromptLength is the longest prompt in characters, MaxImages the most
// reference images per prompt and MinSecondsBetweenPrompts the shortest gap
// between two prompts of one session, in seconds.
type LiveEditConfig struct {
	Enabled                  bool `json:"enabled"`
	SecondsPerCredit         int  `json:"secondsPerCredit"`
	MaxSeconds               int  `json:"maxSeconds"`
	MinCredits               int  `json:"minCredits"`
	MaxConcurrentSessions    int  `json:"maxConcurrentSessions"`
	MaxPromptLength          int  `json:"maxPromptLength"`
	MaxImages                int  `json:"maxImages"`
	MinSecondsBetweenPrompts int  `json:"minSecondsBetweenPrompts"`
}

// UploadLiveReferenceParams are the inputs for UploadLiveReference. Image is a
// public URL or base64 data URL: a cap, a pair of sunglasses, a background.
// Images that show nudity are refused.
type UploadLiveReferenceParams struct {
	Image string `json:"image"`
}

// LiveReference is a reference image for realtime editing prompts. Name it in
// a prompt as <Image1> or <Image2> and pass its ID in
// StartLiveSessionParams.Images. Width and Height are nil when unknown.
type LiveReference struct {
	ID        string `json:"id"`
	Width     *int   `json:"width"`
	Height    *int   `json:"height"`
	CreatedAt string `json:"createdAt"`
}

// LiveEditInput is a realtime editing session's first prompt, as the device
// applies it. AppliedBy is "server" (primary stream: the stream already
// changed, the device does nothing) or "device" (the browser hands Prompt and
// ReferenceImage to its stream, as tryiton-live does).
type LiveEditInput struct {
	Prompt         string  `json:"prompt"`
	ReferenceImage *string `json:"referenceImage"`
	AppliedBy      string  `json:"appliedBy"`
}

// PrepareLiveGarmentParams are the inputs for PrepareLiveGarment. GarmentImage
// is a public URL or base64 data URL (a product photo on a plain background
// works best). Category is recommended (same values as FashionParams); omit it
// to let it be detected. Subcategory is e.g. "tops" for clothing.
//
// The rest are optional overrides. DetailImages are up to 3 extra views (URLs
// or data URLs) that only sharpen the generated description. Description (at
// most 200 characters) is your own description of the item, used inside the
// generated prompt. Instructions (at most 1000 characters) is your own prompt,
// used verbatim instead of the generated one. EnhancePrompt lets the stream
// model enhance the prompt (true when nil); set it with Bool(false) to turn
// that off.
type PrepareLiveGarmentParams struct {
	GarmentImage  string   `json:"garment_image"`
	Category      string   `json:"category,omitempty"`
	Subcategory   string   `json:"subcategory,omitempty"`
	DetailImages  []string `json:"detail_images,omitempty"`
	Description   string   `json:"description,omitempty"`
	Instructions  string   `json:"instructions,omitempty"`
	EnhancePrompt *bool    `json:"enhance_prompt,omitempty"`
}

// PrepareLiveOutfitParams are the inputs for PrepareLiveOutfit. GarmentIDs are
// 2 or 3 distinct prepared garment IDs (e.g. a top, trousers and shoes), in any
// order. Instructions (at most 1000 characters) replaces the generated outfit
// prompt; the items' own Instructions don't carry over. EnhancePrompt is true
// when nil; set it with Bool(false) to turn it off.
type PrepareLiveOutfitParams struct {
	GarmentIDs    []string `json:"garment_ids"`
	Instructions  string   `json:"instructions,omitempty"`
	EnhancePrompt *bool    `json:"enhance_prompt,omitempty"`
}

// Bool returns a pointer to v, for optional boolean params such as
// PrepareLiveGarmentParams.EnhancePrompt.
func Bool(v bool) *bool {
	return &v
}

// LiveGarment is a garment or outfit prepared for live try-on. Pass ID to
// StartLiveSession (or to the browser's garment switch). Category is "outfit"
// for an outfit. Prompt is the stream prompt and EnhancePrompt whether the
// stream model enhances it. Items is an outfit's garment IDs, top to bottom,
// and nil for a single garment.
type LiveGarment struct {
	ID            string   `json:"id"`
	Category      string   `json:"category"`
	Subcategory   *string  `json:"subcategory"`
	Description   *string  `json:"description"`
	Prompt        string   `json:"prompt"`
	EnhancePrompt bool     `json:"enhancePrompt"`
	Items         []string `json:"items"`
	CreatedAt     string   `json:"createdAt"`
}

// StartLiveSessionParams are the optional inputs for StartLiveSession.
//
// GarmentID is a prepared garment to start with. The primary stream needs
// one at start. Without it, only the backup stream can start the session, so
// Providers must include "backup"; otherwise the start fails with 503
// LiveTryonUnavailable. Not with Prompt.
//
// Prompt starts realtime editing instead of a garment: what the stream should
// change, e.g. "turn the background into a neon city street". It's checked
// first: a prompt that isn't allowed fails with 422 PromptBlocked and holds
// nothing. Images are up to 2 reference IDs from UploadLiveReference, named
// in Prompt as <Image1> and <Image2>; only with Prompt.
//
// MaxSeconds caps the session (10 to LiveConfig.MaxSeconds). EndUserID is
// your id for the end user: one stream per end user, and a restart ends their
// previous one.
//
// AllowedOrigin is still accepted and checked, but it has no effect now:
// stream credentials are scoped to the session. It doesn't lock anything.
//
// Providers is what the browser client can play. Send tryiton-live's
// LIVE_PROVIDERS, []string{"primary", "backup"}, with tryiton-live 0.7+: the
// session starts on the primary stream, or on the backup while the primary is
// down, and can fail over to the other. Nil: the session starts on the
// primary stream only, never on the backup, but a tryiton-live 0.5+ browser
// can still move it to the backup if the primary fails to connect. Codes the
// server no longer serves are ignored, so a list holding only a retired code
// acts like nil: it doesn't turn the backup off.
type StartLiveSessionParams struct {
	GarmentID     string   `json:"garment_id,omitempty"`
	Prompt        string   `json:"prompt,omitempty"`
	Images        []string `json:"images,omitempty"`
	MaxSeconds    int      `json:"max_seconds,omitempty"`
	EndUserID     string   `json:"end_user_id,omitempty"`
	AllowedOrigin string   `json:"allowed_origin,omitempty"`
	Providers     []string `json:"providers,omitempty"`
}

// LiveSession is a live session's status and usage. Status is "active" or
// "ended"; EndReason is e.g. "user", "time_limit", "out_of_credits",
// "superseded" or "error". Seconds is the streamed seconds once ended and the
// billed seconds while running. CreditsCharged is what was charged; a refund
// doesn't change it. APIKeyID is the API key that started the session.
// Refunded is true when the credit held at start was given back for a failed
// connect, or support refunded the session; CreditsRefunded is the credits
// support refunded by hand (0 otherwise). Kind is "garment" (live try-on) or
// "edit" (realtime editing), and empty on sessions from before realtime
// editing. PromptCount is the prompts sent to a realtime editing session after
// its start, or nil when the API doesn't send it.
type LiveSession struct {
	ID              string  `json:"id"`
	Status          string  `json:"status"`
	Kind            string  `json:"kind,omitempty"`
	PromptCount     *int    `json:"promptCount,omitempty"`
	EndReason       *string `json:"endReason"`
	Seconds         int     `json:"seconds"`
	CreditsCharged  int     `json:"creditsCharged"`
	EndUserID       *string `json:"endUserId"`
	APIKeyID        *string `json:"apiKeyId"`
	Refunded        bool    `json:"refunded"`
	CreditsRefunded int     `json:"creditsRefunded"`
	CreatedAt       string  `json:"createdAt"`
	EndedAt         *string `json:"endedAt"`
}

// ListLiveSessionsParams are the optional filters for ListLiveSessions. Limit
// is the page size, 1 to 100 (0: the API's default, 20). Cursor is the
// NextCursor of the previous page. Status is "active" or "ended". EndReason
// is e.g. "user", "error", "out_of_credits" or "time_limit". APIKeyID keeps
// the sessions started with that key. Refunded keeps only refunded sessions.
// Empty values are left out.
type ListLiveSessionsParams struct {
	Limit     int
	Cursor    string
	Status    string
	EndReason string
	APIKeyID  string
	Refunded  bool
}

// LiveSessionPage is one page of ListLiveSessions, newest first. NextCursor
// is the Cursor for the next (older) page, and nil on the last page.
type LiveSessionPage struct {
	Sessions   []LiveSession `json:"sessions"`
	NextCursor *string       `json:"nextCursor"`
}

// LiveConnection is the media connection the browser opens. Provider is
// "primary" or "backup": the stream the session uses. Token is always empty
// now (null on the wire). Stream is what the browser joins, passed on
// unchanged. Failover is "backup" for a session on the primary stream: it may
// switch to the backup stream if the primary fails to connect. It's nil for a
// session that started on the backup stream, which can still fail over to the
// primary stream.
//
// Stream and Failover are filled when Providers held "primary" or "backup".
// For an integration that sends no Providers or older codes, the API answers
// the shape it was built for, which Vidu, Ikawn and Backup hold. Those three
// are deprecated: use Stream and Failover.
type LiveConnection struct {
	Provider string          `json:"provider"`
	Model    string          `json:"model"`
	Token    string          `json:"token"`
	Stream   json.RawMessage `json:"stream,omitempty"`
	Failover *string         `json:"failover,omitempty"`

	// Deprecated: Stream holds this for the streams Providers named.
	Vidu *LiveViduConnection `json:"vidu,omitempty"`
	// Deprecated: Stream holds this for the streams Providers named.
	Ikawn *LiveIkawnConnection `json:"ikawn,omitempty"`
	// Deprecated: use Failover.
	Backup *string `json:"backup"`
}

// MarshalJSON writes an empty Token as null, the way the API sends it, so a
// start response passed on to the browser keeps its shape. A connection that
// carries a Stream is written in the Providers-named shape (no deprecated
// keys, Failover as null when there is none).
func (c LiveConnection) MarshalJSON() ([]byte, error) {
	var token *string
	if c.Token != "" {
		token = &c.Token
	}
	if len(c.Stream) > 0 {
		return json.Marshal(struct {
			Provider string          `json:"provider"`
			Model    string          `json:"model"`
			Token    *string         `json:"token"`
			Stream   json.RawMessage `json:"stream"`
			Failover *string         `json:"failover"`
		}{c.Provider, c.Model, token, c.Stream, c.Failover})
	}
	type wire LiveConnection
	return json.Marshal(struct {
		wire
		Token *string `json:"token"`
	}{wire(c), token})
}

// LiveViduConnection is what the browser joins the primary stream with.
type LiveViduConnection struct {
	RTC       LiveViduRTC `json:"rtc"`
	RenderUID string      `json:"renderUid"`
}

// LiveViduRTC is the primary stream's RTC channel credential for the browser.
type LiveViduRTC struct {
	Token  string `json:"token"`
	UserID string `json:"userId"`
}

// LiveIkawnConnection is what the browser plays the backup stream with.
// Session is passed on to the browser unchanged.
type LiveIkawnConnection struct {
	Session json.RawMessage `json:"session"`
}

// LiveGarmentInput is a garment's stream input.
type LiveGarmentInput struct {
	Prompt         string `json:"prompt"`
	EnhancePrompt  bool   `json:"enhancePrompt"`
	ReferenceImage string `json:"referenceImage"`
}

// LiveSessionGarment is the first garment of a session, with its stream input.
type LiveSessionGarment struct {
	LiveGarment
	Input *LiveGarmentInput `json:"input,omitempty"`
}

// LiveSessionStart is the response of StartLiveSession. Its JSON tags match the
// API response, so json.Marshal(start) reproduces the body to send to the
// browser, which passes it to connectLiveTryOn from `tryiton-live`.
// ClientSecret is the session-scoped secret the browser uses for billing
// heartbeats. Garment is nil unless StartLiveSessionParams.GarmentID was set.
// Edit is a realtime editing session's first prompt, as the device applies
// it, and nil for a try-on session.
type LiveSessionStart struct {
	OK               bool                `json:"ok"`
	Session          LiveSession         `json:"session"`
	ClientSecret     string              `json:"clientSecret"`
	Connection       LiveConnection      `json:"connection"`
	SecondsPerCredit int                 `json:"secondsPerCredit"`
	MaxSeconds       int                 `json:"maxSeconds"`
	SecondsLeft      int                 `json:"secondsLeft"`
	Garment          *LiveSessionGarment `json:"garment"`
	Edit             *LiveEditInput      `json:"edit,omitempty"`
}

// GetLiveConfig fetches live try-on availability and pricing for your account.
func (c *Client) GetLiveConfig(ctx context.Context) (*LiveConfig, error) {
	var cfg LiveConfig
	if err := c.do(ctx, http.MethodGet, "/live/config", nil, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// PrepareLiveGarment prepares a garment for live try-on. Do it once per product
// ahead of time (e.g. at catalog sync): it's cached per image and category, so
// starting a session or switching garments later is instant.
func (c *Client) PrepareLiveGarment(ctx context.Context, p PrepareLiveGarmentParams) (*LiveGarment, error) {
	var out struct {
		Garment LiveGarment `json:"garment"`
	}
	if err := c.do(ctx, http.MethodPost, "/live/garments", p, &out); err != nil {
		return nil, err
	}
	return &out.Garment, nil
}

// PrepareLiveOutfit combines 2 or 3 prepared garments into one outfit the
// stream applies at once. The outfit is a LiveGarment (Category "outfit"):
// pass its ID wherever a garment ID goes (StartLiveSession, the browser's
// garment switch). It's cached per set of garments and overrides, in any order.
func (c *Client) PrepareLiveOutfit(ctx context.Context, p PrepareLiveOutfitParams) (*LiveGarment, error) {
	var out struct {
		Outfit LiveGarment `json:"outfit"`
	}
	if err := c.do(ctx, http.MethodPost, "/live/outfits", p, &out); err != nil {
		return nil, err
	}
	return &out.Outfit, nil
}

// UploadLiveReference uploads a reference image for realtime editing prompts.
// It's free. The same image again returns the same reference; one unused for
// 30 days is deleted.
func (c *Client) UploadLiveReference(ctx context.Context, p UploadLiveReferenceParams) (*LiveReference, error) {
	var out struct {
		Reference LiveReference `json:"reference"`
	}
	if err := c.do(ctx, http.MethodPost, "/live/references", p, &out); err != nil {
		return nil, err
	}
	return &out.Reference, nil
}

// StartLiveSession starts a live session for one end user and holds the first
// credit. Send the result to the browser unchanged (json.Marshal reproduces the
// API body); it streams with connectLiveTryOn from the `tryiton-live` package.
// The browser needs tryiton-live 0.4+ to play the primary stream, 0.5+ for
// the backup stream and failover, and 0.7+ to send the "primary" and "backup"
// codes. Start without a GarmentID only with
// Providers including "backup" (see StartLiveSessionParams). For realtime
// editing, send a Prompt (and Images) instead of a GarmentID.
func (c *Client) StartLiveSession(ctx context.Context, p StartLiveSessionParams) (*LiveSessionStart, error) {
	var start LiveSessionStart
	if err := c.do(ctx, http.MethodPost, "/live/sessions", p, &start); err != nil {
		return nil, err
	}
	return &start, nil
}

// GetLiveSession fetches a live session's status and usage.
func (c *Client) GetLiveSession(ctx context.Context, sessionID string) (*LiveSession, error) {
	return c.liveSession(ctx, http.MethodGet, "/live/sessions/"+url.PathEscape(sessionID), nil)
}

// ListLiveSessions lists your API live sessions, newest first, one page at a
// time. Pass the page's NextCursor as Cursor to get the next one.
func (c *Client) ListLiveSessions(ctx context.Context, p ListLiveSessionsParams) (*LiveSessionPage, error) {
	q := url.Values{}
	if p.Limit != 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.EndReason != "" {
		q.Set("end_reason", p.EndReason)
	}
	if p.APIKeyID != "" {
		q.Set("api_key_id", p.APIKeyID)
	}
	// refunded=false doesn't filter, so only true is sent.
	if p.Refunded {
		q.Set("refunded", "true")
	}
	path := "/live/sessions"
	if len(q) > 0 {
		path += "?" + q.Encode() // sorted by key
	}

	var page LiveSessionPage
	if err := c.do(ctx, http.MethodGet, path, nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// StopLiveSession ends a live session from your server (e.g. the user left).
// It is idempotent.
func (c *Client) StopLiveSession(ctx context.Context, sessionID string) (*LiveSession, error) {
	return c.liveSession(ctx, http.MethodPost, "/live/sessions/"+url.PathEscape(sessionID)+"/stop", struct{}{})
}

func (c *Client) liveSession(ctx context.Context, method, path string, body any) (*LiveSession, error) {
	var out struct {
		Session LiveSession `json:"session"`
	}
	if err := c.do(ctx, method, path, body, &out); err != nil {
		return nil, err
	}
	return &out.Session, nil
}
