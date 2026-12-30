package assetgw

import (
	"bytes"
	"net/http"
	"testing"
	"time"
)

// Golden vector produced by the official volcengine SDK
// (github.com/volcengine/volc-sdk-golang/base, Credentials.Sign) over a fixed
// request. Verifying it here proves byte-for-byte compatibility with the
// signature the customer's volcengine-go-sdk universal client emits.
const (
	gvAccessKey = "AKTESTID"
	gvSecretKey = "SKTESTSECRET"
	gvBody      = `{"GroupId":"group-1","URL":"https://x/y.jpg","AssetType":"Image"}`
	gvXDate     = "20260626T020000Z"
	gvXCS       = "6febc52e186c42061c2c81fd262b40e5dc70f5b0ac67fbd2e9720fc0ac73df37"
	gvAuth      = "HMAC-SHA256 Credential=AKTESTID/20260626/cn-beijing/ark/request, " +
		"SignedHeaders=content-type;host;x-content-sha256;x-date, " +
		"Signature=f8672b5ddc2395c02944665613ef4a3dc872512522b1392339fd6af5b30b55e1"
)

// goldenRequest rebuilds the signed request exactly as it would arrive at the
// server.
func goldenRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequest("POST",
		"https://example.com/?Action=CreateAsset&Version=2024-01-01",
		bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "example.com"
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("X-Date", gvXDate)
	req.Header.Set("X-Content-Sha256", gvXCS)
	req.Header.Set("Authorization", gvAuth)
	return req
}

func goldenNow() time.Time {
	ts, _ := time.Parse(volcDateFormat, gvXDate)
	return ts
}

func TestParseVolcAuthHeader(t *testing.T) {
	a, err := parseVolcAuthHeader(gvAuth)
	if err != nil {
		t.Fatal(err)
	}
	if a.AccessKeyID != gvAccessKey {
		t.Errorf("AccessKeyID = %q", a.AccessKeyID)
	}
	if a.Date != "20260626" || a.Region != "cn-beijing" || a.Service != "ark" {
		t.Errorf("scope = %q/%q/%q", a.Date, a.Region, a.Service)
	}
	if got := len(a.SignedHeaders); got != 4 {
		t.Errorf("SignedHeaders len = %d, want 4", got)
	}
	if a.Signature != "f8672b5ddc2395c02944665613ef4a3dc872512522b1392339fd6af5b30b55e1" {
		t.Errorf("Signature = %q", a.Signature)
	}
}

func TestVerifyVolcSignature_GoldenVector(t *testing.T) {
	req := goldenRequest(t, gvBody)
	auth, err := parseVolcAuthHeader(req.Header.Get("Authorization"))
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyVolcSignature(req, auth, gvSecretKey, []byte(gvBody), goldenNow()); err != nil {
		t.Fatalf("golden vector failed to verify: %v", err)
	}
}

func TestVerifyVolcSignature_Rejections(t *testing.T) {
	auth, err := parseVolcAuthHeader(gvAuth)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("wrong secret", func(t *testing.T) {
		req := goldenRequest(t, gvBody)
		if err := verifyVolcSignature(req, auth, "WRONGSECRET", []byte(gvBody), goldenNow()); err == nil {
			t.Fatal("expected signature mismatch")
		}
	})

	t.Run("tampered body", func(t *testing.T) {
		tampered := `{"GroupId":"group-2","URL":"https://x/y.jpg","AssetType":"Image"}`
		req := goldenRequest(t, tampered)
		// X-Content-Sha256 still advertises the original hash → integrity check fires.
		if err := verifyVolcSignature(req, auth, gvSecretKey, []byte(tampered), goldenNow()); err == nil {
			t.Fatal("expected body hash / signature mismatch")
		}
	})

	t.Run("stale timestamp", func(t *testing.T) {
		req := goldenRequest(t, gvBody)
		late := goldenNow().Add(30 * time.Minute)
		if err := verifyVolcSignature(req, auth, gvSecretKey, []byte(gvBody), late); err == nil {
			t.Fatal("expected timestamp window error")
		}
	})
}
