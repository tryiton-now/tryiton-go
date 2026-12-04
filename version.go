package tryiton

// Version is the SDK version, sent in the User-Agent header. Keep it in sync
// with the release tag (v2.4.0 → "2.4.0").
const Version = "2.5.2"

// userAgent identifies the SDK on every request, e.g. "tryiton-go/2.4.0".
const userAgent = "tryiton-go/" + Version
