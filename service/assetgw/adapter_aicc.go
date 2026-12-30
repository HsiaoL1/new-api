package assetgw

import (
	"bytes"
	"context"
	"github.com/QuantumNous/new-api/common"

	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// aiccPathPrefix is the China Mobile AICC OpenAPI base path. Each Action maps
// to a REST endpoint under it.
const aiccPathPrefix = "/api/openapi-maas/exp/aicc/v2"

// maxUpstreamRespBytes caps the upstream response we buffer in memory.
const maxUpstreamRespBytes = 4 << 20 // 4 MiB

// aiccError carries a non-2xx upstream response so the mapping layer can turn
// it into a Volcengine-shaped error envelope.
type aiccError struct {
	HTTPStatus int
	Body       string
}

func (e *aiccError) Error() string {
	return fmt.Sprintf("assets: aicc upstream http %d: %s", e.HTTPStatus, e.Body)
}

// Upstream headers that identify a China Mobile AICC call. The formal envelope
// also carries "requestId"; the header is the fallback for gateway nodes that
// only set the header.
const (
	headerUpstreamRequestID = "x-request-id"
	headerUpstreamTraceID   = "global-trace-id"
)

// maxCallErrLen bounds the error text attached to one trace record so a large
// upstream body cannot bloat the access log.
const maxCallErrLen = 300

// aiccMeta captures transport-level facts about one upstream call: the ids the
// upstream assigned to it, the HTTP status, and how long it took.
type aiccMeta struct {
	RequestID  string
	TraceID    string
	HTTPStatus int
	Latency    time.Duration
}

// aiccOp labels one upstream call for tracing. Action is the Volcengine-facing
// action name (CreateAsset, GetAsset, ...); ResourceID is the upstream id the
// call targets when it is known before the call (empty for CreateAsset/List).
type aiccOp struct {
	Action     string
	ResourceID string
}

// errorText renders err for a trace record, bounded and UTF-8 safe.
func errorText(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if len(s) > maxCallErrLen {
		s = strings.ToValidUTF8(s[:maxCallErrLen], "")
	}
	return s
}

// ─── AICC request bodies (camelCase, matching the upstream OpenAPI) ──────────

type aiccCreateGroupReq struct {
	GroupType   string `json:"groupType"`
	GroupName   string `json:"groupName,omitempty"`
	Description string `json:"description,omitempty"`
}

type aiccListGroupsReq struct {
	PageNo    int      `json:"pageNo"`
	PageSize  int      `json:"pageSize"`
	GroupType string   `json:"groupType,omitempty"`
	GroupName string   `json:"groupName,omitempty"`
	GroupIDs  []string `json:"groupIds,omitempty"`
}

type aiccUpdateGroupReq struct {
	GroupName   string `json:"groupName,omitempty"`
	Description string `json:"description,omitempty"`
}

type aiccCreateAssetReq struct {
	GroupID   string `json:"groupId"`
	AssetName string `json:"assetName,omitempty"`
	AssetURL  string `json:"assetUrl"`
	AssetType string `json:"assetType"`
}

type aiccListAssetsReq struct {
	PageNo    int      `json:"pageNo"`
	PageSize  int      `json:"pageSize"`
	GroupType string   `json:"groupType,omitempty"`
	GroupIDs  []string `json:"groupIds,omitempty"`
	Statuses  []string `json:"statuses,omitempty"`
	AssetName string   `json:"assetName,omitempty"`
}

type aiccUpdateAssetReq struct {
	AssetName string `json:"assetName,omitempty"`
}

type aiccVisualSession struct {
	BytedToken string          `json:"bytedToken"`
	H5Link     string          `json:"h5Link"`
	ExpiresIn  aiccFlexibleInt `json:"expiresIn"`
}

type aiccBytedTokenReq struct {
	BytedToken string `json:"bytedToken"`
}

type aiccFlexibleInt int

func (i *aiccFlexibleInt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*i = 0
		return nil
	}
	var n int
	if err := common.Unmarshal(b, &n); err == nil {
		*i = aiccFlexibleInt(n)
		return nil
	}
	var s string
	if err := common.Unmarshal(b, &s); err != nil {
		return err
	}
	if s == "" {
		*i = 0
		return nil
	}
	var parsed int
	if _, err := fmt.Sscanf(s, "%d", &parsed); err != nil {
		return err
	}
	*i = aiccFlexibleInt(parsed)
	return nil
}

// ─── Adapter ────────────────────────────────────────────────────────────────

// aiccAdapter speaks the China Mobile AICC asset-management REST dialect for a
// single upstream account, signing every request with the mobile-cloud V2.0
// scheme. It is stateless apart from its credentials, so a fresh adapter is
// cheap to construct per request.
type aiccAdapter struct {
	baseURL string
	cred    aiccCredential
	env     string
	http    *http.Client
	sleep   func(time.Duration)

	// Injected for deterministic tests; default to time.Now / newAICCNonce.
	now   func() time.Time
	nonce func() (string, error)
}

func newAICCAdapter(acct AICCAccount, hc *http.Client) *aiccAdapter {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &aiccAdapter{
		baseURL: strings.TrimRight(acct.BaseURL, "/"),
		cred:    acct.credential(),
		env:     acct.Env,
		http:    hc,
		sleep:   time.Sleep,
		now:     time.Now,
		nonce:   newAICCNonce,
	}
}

// do signs and executes one AICC request. body is JSON-marshalled (nil for
// GET/DELETE); it returns the raw upstream response body plus the transport
// metadata (upstream request id, status, latency) after transport-level success.
func (a *aiccAdapter) do(ctx context.Context, method, path string, body any) ([]byte, aiccMeta, error) {
	var meta aiccMeta
	var bodyBytes []byte
	if body != nil {
		b, err := common.Marshal(body)
		if err != nil {
			return nil, meta, fmt.Errorf("assets: marshal aicc request: %w", err)
		}
		bodyBytes = b
	}

	global := map[string]string{}
	if a.env != "" {
		global["env"] = a.env
	}
	nonce, err := a.nonce()
	if err != nil {
		return nil, meta, err
	}
	signed := aiccSignedQuery(a.cred, method, path, global, a.now(), nonce)
	reqURL := a.baseURL + path + "?" + signed

	var rdr io.Reader
	if bodyBytes != nil {
		rdr = bytes.NewReader(bodyBytes)
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, rdr)
	if err != nil {
		return nil, meta, fmt.Errorf("assets: build aicc request: %w", err)
	}
	if bodyBytes != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	start := time.Now()
	resp, err := a.http.Do(req)
	if err != nil {
		meta.Latency = time.Since(start)
		return nil, meta, fmt.Errorf("assets: aicc upstream unreachable: %w", err)
	}
	defer resp.Body.Close()

	meta.HTTPStatus = resp.StatusCode
	meta.RequestID = strings.TrimSpace(resp.Header.Get(headerUpstreamRequestID))
	meta.TraceID = strings.TrimSpace(resp.Header.Get(headerUpstreamTraceID))

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamRespBytes))
	meta.Latency = time.Since(start)
	if err != nil {
		return nil, meta, fmt.Errorf("assets: read aicc response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, meta, &aiccError{HTTPStatus: resp.StatusCode, Body: string(respBody)}
	}
	return respBody, meta, nil
}

// doOpen unwraps the formal AICC v2 response envelope. AICC may return HTTP
// 200 with state=ERROR, which is still an upstream failure for our callers.
// It returns the metadata of the final attempt alongside the error.
func (a *aiccAdapter) doOpen(ctx context.Context, op aiccOp, method, path string, body, out any) (aiccMeta, error) {
	var meta aiccMeta
	var err error
	for attempt := 0; attempt < aiccMaxAttempts; attempt++ {
		meta, err = a.doOpenOnce(ctx, op, attempt+1, method, path, body, out)
		if err == nil || !isTransientAICCError(err) || attempt == aiccMaxAttempts-1 {
			return meta, err
		}
		if ctx.Err() != nil {
			return meta, ctx.Err()
		}
		if a.sleep != nil {
			a.sleep(aiccRetryDelays[attempt])
		}
	}
	return meta, err
}

func (a *aiccAdapter) doOpenOnce(ctx context.Context, op aiccOp, attempt int, method, path string, body, out any) (meta aiccMeta, err error) {
	// Record every attempt, success or failure, including parse and transport
	// errors. The deferred record runs after meta is filled, so the trace always
	// carries the ids the upstream assigned to this exact call.
	defer func() {
		aiccTraceFrom(ctx).record(aiccCall{
			Action:     op.Action,
			ResourceID: op.ResourceID,
			RequestID:  meta.RequestID,
			TraceID:    meta.TraceID,
			HTTPStatus: meta.HTTPStatus,
			Latency:    meta.Latency,
			Attempt:    attempt,
			Err:        errorText(err),
		})
	}()

	respBody, meta, err := a.do(ctx, method, path, body)
	if err != nil {
		return meta, err
	}
	var env aiccOpenResult
	if uerr := common.Unmarshal(respBody, &env); uerr != nil {
		return meta, fmt.Errorf("assets: parse aicc response: %w", uerr)
	}
	// The envelope requestId is authoritative when present.
	if env.RequestID != "" {
		meta.RequestID = env.RequestID
	}
	if strings.ToUpper(strings.TrimSpace(env.State)) != "OK" {
		detail := string(respBody)
		if detail == "" {
			detail = fmt.Sprintf("state=%s code=%s message=%s", env.State, env.ErrorCode, env.ErrorMessage)
		}
		return meta, &aiccError{HTTPStatus: http.StatusBadGateway, Body: detail}
	}
	if out != nil {
		if len(env.Body) == 0 || string(env.Body) == "null" {
			return meta, nil
		}
		if uerr := common.Unmarshal(env.Body, out); uerr != nil {
			return meta, fmt.Errorf("assets: parse aicc response: %w", uerr)
		}
	}
	return meta, nil
}

const aiccMaxAttempts = 3

var aiccRetryDelays = [...]time.Duration{100 * time.Millisecond, 300 * time.Millisecond}

func isTransientAICCError(err error) bool {
	var ae *aiccError
	if !errors.As(err, &ae) {
		return false
	}
	if strings.Contains(ae.Body, `"errorCode":"C500000"`) ||
		strings.Contains(ae.Body, `"errorCode": "C500000"`) {
		return true
	}
	if strings.Contains(ae.Body, `"state":"ERROR"`) ||
		strings.Contains(ae.Body, `"state": "ERROR"`) {
		return false
	}
	if ae.HTTPStatus == http.StatusInternalServerError ||
		ae.HTTPStatus == http.StatusBadGateway ||
		ae.HTTPStatus == http.StatusServiceUnavailable ||
		ae.HTTPStatus == http.StatusGatewayTimeout {
		return true
	}
	return false
}

// ─── Asset group endpoints ──────────────────────────────────────────────────

func (a *aiccAdapter) createAssetGroup(ctx context.Context, req aiccCreateGroupReq) (aiccAssetGroup, error) {
	var out aiccAssetGroup
	_, err := a.doOpen(ctx, aiccOp{Action: "CreateAssetGroup"}, http.MethodPost, aiccPathPrefix+"/asset-group", req, &out)
	return out, err
}

func (a *aiccAdapter) listAssetGroups(ctx context.Context, req aiccListGroupsReq) (aiccPageResult[aiccAssetGroup], error) {
	var out aiccOpenPageBody[aiccAssetGroup]
	_, err := a.doOpen(ctx, aiccOp{Action: "ListAssetGroups"}, http.MethodPost, aiccPathPrefix+"/asset-group/query", req, &out)
	return aiccPageResult[aiccAssetGroup]{TotalSize: out.Total, DataRows: out.Data}, err
}

func (a *aiccAdapter) getAssetGroup(ctx context.Context, groupID string) (aiccAssetGroup, error) {
	var out aiccAssetGroup
	_, err := a.doOpen(ctx, aiccOp{Action: "GetAssetGroup", ResourceID: groupID}, http.MethodGet, aiccPathPrefix+"/asset-group/"+url.PathEscape(groupID), nil, &out)
	return out, err
}

func (a *aiccAdapter) updateAssetGroup(ctx context.Context, groupID string, req aiccUpdateGroupReq) (aiccAssetGroup, error) {
	var out aiccAssetGroup
	_, err := a.doOpen(ctx, aiccOp{Action: "UpdateAssetGroup", ResourceID: groupID}, http.MethodPut, aiccPathPrefix+"/asset-group/"+url.PathEscape(groupID), req, &out)
	return out, err
}

func (a *aiccAdapter) deleteAssetGroup(ctx context.Context, groupID string) (bool, error) {
	_, err := a.doOpen(ctx, aiccOp{Action: "DeleteAssetGroup", ResourceID: groupID}, http.MethodDelete, aiccPathPrefix+"/asset-group/"+url.PathEscape(groupID), nil, nil)
	return err == nil, err
}

// ─── Real-person visual validation endpoints ───────────────────────────────

func (a *aiccAdapter) createVisualValidateSession(ctx context.Context) (aiccVisualSession, error) {
	var out aiccVisualSession
	_, err := a.doOpen(ctx, aiccOp{Action: "CreateVisualValidateSession"}, http.MethodPost, aiccPathPrefix+"/real-person-auth/sessions", map[string]any{}, &out)
	return out, err
}

func (a *aiccAdapter) getAssetGroupByBytedToken(ctx context.Context, req aiccBytedTokenReq) (string, error) {
	var out string
	_, err := a.doOpen(ctx, aiccOp{Action: "GetVisualValidateResult"}, http.MethodPost, aiccPathPrefix+"/real-person-auth/asset-group/by-byted-token", req, &out)
	return out, err
}

// ─── Asset endpoints ────────────────────────────────────────────────────────

func (a *aiccAdapter) createAsset(ctx context.Context, req aiccCreateAssetReq) (string, error) {
	var out string
	_, err := a.doOpen(ctx, aiccOp{Action: "CreateAsset"}, http.MethodPost, aiccPathPrefix+"/asset", req, &out)
	return out, err
}

func (a *aiccAdapter) listAssets(ctx context.Context, req aiccListAssetsReq) (aiccPageResult[aiccAsset], error) {
	var out aiccOpenPageBody[aiccAsset]
	_, err := a.doOpen(ctx, aiccOp{Action: "ListAssets"}, http.MethodPost, aiccPathPrefix+"/asset/query", req, &out)
	return aiccPageResult[aiccAsset]{TotalSize: out.Total, DataRows: out.Data}, err
}

func (a *aiccAdapter) getAsset(ctx context.Context, assetID string) (aiccAsset, error) {
	var out aiccAsset
	_, err := a.doOpen(ctx, aiccOp{Action: "GetAsset", ResourceID: assetID}, http.MethodGet, aiccPathPrefix+"/asset/"+url.PathEscape(assetID), nil, &out)
	return out, err
}

func (a *aiccAdapter) updateAsset(ctx context.Context, assetID string, req aiccUpdateAssetReq) (aiccAsset, error) {
	var out aiccAsset
	_, err := a.doOpen(ctx, aiccOp{Action: "UpdateAsset", ResourceID: assetID}, http.MethodPut, aiccPathPrefix+"/asset/"+url.PathEscape(assetID), req, &out)
	return out, err
}

func (a *aiccAdapter) deleteAsset(ctx context.Context, assetID string) (bool, error) {
	_, err := a.doOpen(ctx, aiccOp{Action: "DeleteAsset", ResourceID: assetID}, http.MethodDelete, aiccPathPrefix+"/asset/"+url.PathEscape(assetID), nil, nil)
	return err == nil, err
}
