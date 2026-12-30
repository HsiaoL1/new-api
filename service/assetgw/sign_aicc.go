// Package assets implements a Volcengine-Ark-compatible private asset
// management API for AIGC (virtual portrait) material, backed by the China
// Mobile Cloud (移动云) AICC OpenAPI.
//
// Customers call this service exactly as they would call Volcengine Ark's
// private-asset Actions (CreateAsset, ListAssets, ...) using the
// volcengine-go-sdk universal client — same request/response shapes and the
// same AK/SK SigV4-style signature — so no client code changes are required.
// Internally each Action is translated into the corresponding China Mobile
// AICC REST endpoint, signed with the mobile-cloud V2.0 (HmacSHA1) scheme.
//
// This file implements the mobile-cloud V2.0 signing primitive, ported
// faithfully from the reference AiccSdkClient.java so signatures match the
// upstream byte-for-byte.
package assetgw

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"net/url"
	"sort"
	"strings"
	"time"
)

// aiccCredential holds one set of China Mobile Cloud AICC upstream credentials.
// PoolID defaults to "CIDC-CORE-00" for the formal AICC asset OpenAPI.
type aiccCredential struct {
	AccessKey string
	SecretKey string
	PoolID    string
}

const (
	aiccSignatureMethod  = "HmacSHA1"
	aiccSignatureVersion = "V2.0"
	// aiccSignatureKeyPrefix is the mobile-cloud V2.0 HMAC-SHA1 key prefix.
	aiccSignatureKeyPrefix = "BC_SIGNATURE&"
)

// shanghaiTZ is the timezone used for the V2.0 Timestamp. China has had no DST
// since 1991, so the fixed +08:00 fallback is equivalent when zoneinfo is
// unavailable (e.g. a minimal container).
var shanghaiTZ = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		return loc
	}
	return time.FixedZone("CST", 8*3600)
}()

// aiccTimestamp formats t as the mobile-cloud V2.0 timestamp: Shanghai wall
// clock with a literal "Z" suffix. This mirrors the reference client, which
// uses ZonedDateTime.now(Asia/Shanghai) with pattern yyyy-MM-dd'T'HH:mm:ss'Z'
// — note the "Z" is a literal, NOT a UTC zone designator.
func aiccTimestamp(t time.Time) string {
	return t.In(shanghaiTZ).Format("2006-01-02T15:04:05") + "Z"
}

// newAICCNonce returns a 32-char hex nonce (equivalent to a UUID with dashes
// stripped, as the reference client produces).
func newAICCNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("assets: generate AICC nonce: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// rfc3986Escape percent-encodes s per RFC 3986 (unreserved set
// A-Za-z0-9-_.~), with uppercase hex. This reproduces the reference client's
// percentEncode (Java URLEncoder followed by the +→%20, *→%2A, %7E→~ fix-ups),
// which is exactly RFC 3986. Encoding is byte-wise so multibyte UTF-8 is
// emitted as consecutive %XX, matching URLEncoder with UTF-8.
func rfc3986Escape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

// hexSHA256 returns the lowercase hex SHA-256 digest of b. Shared by the AICC
// V2.0 signer and the Volcengine V4 verifier.
func hexSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// hmacSHA1Hex returns the lowercase hex HMAC-SHA1 of data under key.
func hmacSHA1Hex(key, data string) string {
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// aiccCanonicalQuery builds the sorted, percent-encoded canonical query string
// from params. Keys are sorted by byte order, matching the Java TreeMap natural
// ordering used upstream (uppercase keys sort before lowercase).
func aiccCanonicalQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, rfc3986Escape(k)+"="+rfc3986Escape(params[k]))
	}
	return strings.Join(parts, "&")
}

// aiccSignedQuery computes the full query string (canonical signing params plus
// the appended Signature) for a mobile-cloud V2.0 signed request.
//
// ts and nonce are injected so callers can produce deterministic output in
// tests; production callers pass time.Now() and newAICCNonce(). globalQuery may
// carry routing params such as env=gray. The returned string is appended after
// "<path>?" to form the request URL.
func aiccSignedQuery(cred aiccCredential, method, path string, globalQuery map[string]string, ts time.Time, nonce string) string {
	params := make(map[string]string, len(globalQuery)+5)
	maps.Copy(params, globalQuery)
	params["AccessKey"] = cred.AccessKey
	params["Timestamp"] = aiccTimestamp(ts)
	params["SignatureMethod"] = aiccSignatureMethod
	params["SignatureVersion"] = aiccSignatureVersion
	params["SignatureNonce"] = nonce

	canonical := aiccCanonicalQuery(params)

	// The string-to-sign uses the percent-encoded, URL-decoded path (slashes
	// included) — matching percentEncode(URLDecoder.decode(path)) upstream.
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		decodedPath = path
	}
	stringToSign := strings.ToUpper(method) + "\n" +
		rfc3986Escape(decodedPath) + "\n" +
		hexSHA256([]byte(canonical))

	signature := hmacSHA1Hex(aiccSignatureKeyPrefix+cred.SecretKey, stringToSign)
	return canonical + "&Signature=" + rfc3986Escape(signature)
}
