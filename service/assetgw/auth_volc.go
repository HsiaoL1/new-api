package assetgw

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Volcengine V4 (HMAC-SHA256) request signature, server-side verification.
//
// The algorithm is reproduced exactly from volc-sdk-golang/base/sign.go
// (Sign4 + hashedCanonicalRequestV4 + stringToSignV4 + signingKeyV4) so that a
// request signed by the official volcengine-go-sdk universal client verifies
// here byte-for-byte — letting customers point that SDK at this service with no
// code changes.

const (
	volcAlgorithm  = "HMAC-SHA256"
	volcDateFormat = "20060102T150405Z"
	// volcMaxSkew bounds X-Date drift; combined with the replay cache this caps
	// how long a captured request can be reused.
	volcMaxSkew = 5 * time.Minute
)

// volcAuth is a parsed Volcengine V4 Authorization header.
type volcAuth struct {
	AccessKeyID     string
	CredentialScope string // "<date>/<region>/<service>/request"
	Date            string
	Region          string
	Service         string
	SignedHeaders   []string
	Signature       string
}

// parseVolcAuthHeader parses an Authorization header of the form:
//
//	HMAC-SHA256 Credential=<AK>/<date>/<region>/<service>/request, SignedHeaders=a;b;c, Signature=<hex>
func parseVolcAuthHeader(h string) (volcAuth, error) {
	var a volcAuth
	h = strings.TrimSpace(h)
	if !strings.HasPrefix(h, volcAlgorithm+" ") {
		return a, fmt.Errorf("unsupported authorization algorithm")
	}
	rest := strings.TrimSpace(strings.TrimPrefix(h, volcAlgorithm+" "))
	for part := range strings.SplitSeq(rest, ",") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, "Credential="):
			cred := strings.TrimPrefix(part, "Credential=")
			ak, scope, found := strings.Cut(cred, "/")
			if !found {
				return a, fmt.Errorf("malformed Credential")
			}
			a.AccessKeyID = ak
			a.CredentialScope = scope
			scopeParts := strings.Split(a.CredentialScope, "/")
			if len(scopeParts) != 4 || scopeParts[3] != "request" {
				return a, fmt.Errorf("malformed credential scope")
			}
			a.Date, a.Region, a.Service = scopeParts[0], scopeParts[1], scopeParts[2]
		case strings.HasPrefix(part, "SignedHeaders="):
			a.SignedHeaders = strings.Split(strings.TrimPrefix(part, "SignedHeaders="), ";")
		case strings.HasPrefix(part, "Signature="):
			a.Signature = strings.TrimPrefix(part, "Signature=")
		}
	}
	if a.AccessKeyID == "" || a.Signature == "" || len(a.SignedHeaders) == 0 {
		return a, fmt.Errorf("incomplete authorization header")
	}
	return a, nil
}

func hmacSHA256Raw(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

// volcSigningKey derives the V4 signing key: HMAC chain over date→region→
// service→"request", seeded with the secret access key.
func volcSigningKey(secret, date, region, service string) []byte {
	kDate := hmacSHA256Raw([]byte(secret), date)
	kRegion := hmacSHA256Raw(kDate, region)
	kService := hmacSHA256Raw(kRegion, service)
	return hmacSHA256Raw(kService, "request")
}

// normURI percent-encodes each path segment (RFC 3986) while preserving the
// slashes, matching volc-sdk normuri.
func normURI(p string) string {
	if p == "" {
		return "/"
	}
	segs := strings.Split(p, "/")
	for i := range segs {
		segs[i] = rfc3986Escape(segs[i])
	}
	return strings.Join(segs, "/")
}

// normQuery reproduces volc-sdk normquery: url.Values.Encode (sorted, escaped)
// with "+" rewritten to "%20".
func normQuery(v url.Values) string {
	return strings.ReplaceAll(v.Encode(), "+", "%20")
}

// canonicalHeaderValue normalizes a single signed header value the way the SDK
// does: trimmed, and for Host the :80/:443 port is dropped.
func canonicalHeaderValue(r *http.Request, key string) string {
	if key == "host" {
		host := r.Host
		if i := strings.LastIndexByte(host, ':'); i >= 0 {
			if port := host[i+1:]; port == "80" || port == "443" {
				host = host[:i]
			}
		}
		return strings.TrimSpace(host)
	}
	return strings.TrimSpace(r.Header.Get(key))
}

// verifyVolcSignature recomputes the V4 signature over r using secret and
// compares it (constant time) against the client-provided signature. body is
// the already-read request body; now is the reference time for freshness.
//
// Body integrity is enforced by the signature itself: the canonical request's
// trailing payload hash is computed from the actual body, so any tampering
// changes the hash and invalidates the signature regardless of the
// X-Content-Sha256 header.
func verifyVolcSignature(r *http.Request, auth volcAuth, secret string, body []byte, now time.Time) error {
	// Require the security-relevant headers to be covered by the signature, so
	// X-Date (replay window) and Host cannot be tampered post-signing.
	signedSet := make(map[string]bool, len(auth.SignedHeaders))
	for _, h := range auth.SignedHeaders {
		signedSet[h] = true
	}
	for _, required := range []string{"host", "x-date"} {
		if !signedSet[required] {
			return fmt.Errorf("required header %q not signed", required)
		}
	}

	xDate := r.Header.Get("X-Date")
	ts, err := time.Parse(volcDateFormat, xDate)
	if err != nil {
		return fmt.Errorf("invalid or missing X-Date")
	}
	if d := now.UTC().Sub(ts); d > volcMaxSkew || d < -volcMaxSkew {
		return fmt.Errorf("request timestamp outside acceptable window")
	}
	if auth.Date != xDate[:8] {
		return fmt.Errorf("credential scope date mismatch")
	}

	bodyHash := hexSHA256(body)
	if got := r.Header.Get("X-Content-Sha256"); got != "" &&
		subtle.ConstantTimeCompare([]byte(got), []byte(bodyHash)) != 1 {
		return fmt.Errorf("body hash mismatch")
	}

	var hb strings.Builder
	for _, key := range auth.SignedHeaders {
		hb.WriteString(key)
		hb.WriteByte(':')
		if key == "x-content-sha256" {
			hb.WriteString(bodyHash)
		} else {
			hb.WriteString(canonicalHeaderValue(r, key))
		}
		hb.WriteByte('\n')
	}
	signedHeaders := strings.Join(auth.SignedHeaders, ";")

	canonicalRequest := strings.Join([]string{
		r.Method,
		normURI(r.URL.Path),
		normQuery(r.URL.Query()),
		hb.String(),
		signedHeaders,
		bodyHash,
	}, "\n")

	stringToSign := strings.Join([]string{
		volcAlgorithm,
		xDate,
		auth.CredentialScope,
		hexSHA256([]byte(canonicalRequest)),
	}, "\n")

	signingKey := volcSigningKey(secret, auth.Date, auth.Region, auth.Service)
	expected := hex.EncodeToString(hmacSHA256Raw(signingKey, stringToSign))

	if subtle.ConstantTimeCompare([]byte(expected), []byte(auth.Signature)) != 1 {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}
