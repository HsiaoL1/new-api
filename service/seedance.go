package service

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

// Use the same public projection for lists, callbacks and native lookups.
func SeedanceView(t *model.Task) map[string]any {
	var raw map[string]any
	_ = common.Unmarshal(t.Data, &raw)
	status := map[model.TaskStatus]string{model.TaskStatusSuccess: "succeeded", model.TaskStatusFailure: "failed", model.TaskStatusInProgress: "running"}[t.Status]
	if status == "" {
		status = "queued"
	}
	if s, _ := raw["status"].(string); status == "failed" && (s == "cancelled" || s == "expired") {
		status = s
	}
	out := map[string]any{"id": t.TaskID, "model": t.Properties.OriginModelName, "status": status, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt}
	for _, k := range []string{"duration", "resolution", "ratio", "seed", "generate_audio", "service_tier", "framespersecond", "draft", "output_format"} {
		if v, ok := raw[k]; ok {
			out[k] = v
		}
	}
	if status == "succeeded" {
		for k, fields := range map[string][]string{"usage": {"total_tokens", "completion_tokens"}, "content": {"video_url", "last_frame_url"}} {
			if src, ok := raw[k].(map[string]any); ok {
				dst := map[string]any{}
				for _, f := range fields {
					if v, ok := src[f]; ok {
						dst[f] = v
					}
				}
				out[k] = dst
			}
		}
	}
	if status == "failed" {
		out["error"] = map[string]string{"code": "GenerationFailed", "message": "Video generation failed"}
	}
	return out
}

func ValidSeedanceHook(raw string) bool {
	u, e := url.Parse(raw)
	return len(raw) <= 2048 && e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && (u.Port() == "" || u.Port() == "443") && common.ValidateURLWithFetchSetting(raw, true, false, false, false, nil, nil, []string{"443"}, true) == nil
}

// Recheck the exact address at dial time. Never send credentials, follow
// redirects or use proxy environment variables for a user-provided endpoint.
func deliverSeedance(ctx context.Context, t *model.Task) bool {
	dest := t.PrivateData.SeedanceHook
	if !ValidSeedanceHook(dest) {
		return false
	}
	rules, err := common.NewSSRFProtectionFromFetchSetting(false, false, false, nil, nil, []string{"443"}, true)
	if err != nil {
		return false
	}
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || port != "443" {
			return nil, errors.New("invalid port")
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if ip.Zone != "" || !ip.IP.IsGlobalUnicast() || !rules.IsIPAccessAllowed(ip.IP) {
				continue
			}
			return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		}
		return nil, errors.New("no public address")
	}}
	client := &http.Client{Timeout: 6 * time.Second, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	b, e := common.Marshal(SeedanceView(t))
	if e != nil {
		return false
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, dest, bytes.NewReader(b))
	if e != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", t.TaskID)
	res, e := client.Do(req)
	if e != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode >= 200 && res.StatusCode < 300
}

func dispatchSeedanceHooks(ctx context.Context) {
	var tasks []model.Task
	now := time.Now().Unix()
	db := model.DB.WithContext(ctx)
	if db.Where("hook_due > 0 AND hook_due <= ? AND status IN ?", now, []model.TaskStatus{model.TaskStatusSuccess, model.TaskStatusFailure}).Order("hook_due").Limit(5).Find(&tasks).Error != nil {
		return
	}
	for _, t := range tasks {
		if !strings.HasPrefix(t.Properties.OriginModelName, "doubao-seedance-2.") {
			continue
		}
		lease := time.Now().Unix() + 60
		if db.Model(&model.Task{}).Where("id=? AND hook_due=?", t.ID, t.HookDue).UpdateColumn("hook_due", lease).RowsAffected != 1 {
			continue
		}
		attempt := t.HookAttempts + 1
		next := int64(0)
		if !deliverSeedance(ctx, &t) && attempt < 3 {
			next = time.Now().Unix() + int64(attempt)*30
		}
		db.Model(&model.Task{}).Where("id=? AND hook_due=?", t.ID, lease).UpdateColumns(map[string]any{"hook_due": next, "hook_attempts": attempt})
	}
}
