package assetgw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/QuantumNous/new-api/common"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// assetAdapter keeps the existing ownership and account pinning independent
// of the upstream wire format.
type assetAdapter interface {
	createAssetGroup(context.Context, aiccCreateGroupReq) (aiccAssetGroup, error)
	listAssetGroups(context.Context, aiccListGroupsReq) (aiccPageResult[aiccAssetGroup], error)
	getAssetGroup(context.Context, string) (aiccAssetGroup, error)
	updateAssetGroup(context.Context, string, aiccUpdateGroupReq) (aiccAssetGroup, error)
	deleteAssetGroup(context.Context, string) (bool, error)
	createVisualValidateSession(context.Context) (aiccVisualSession, error)
	getAssetGroupByBytedToken(context.Context, aiccBytedTokenReq) (string, error)
	createAsset(context.Context, aiccCreateAssetReq) (string, error)
	listAssets(context.Context, aiccListAssetsReq) (aiccPageResult[aiccAsset], error)
	getAsset(context.Context, string) (aiccAsset, error)
	updateAsset(context.Context, string, aiccUpdateAssetReq) (aiccAsset, error)
	deleteAsset(context.Context, string) (bool, error)
}

type ciyuanAdapter struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func newCiyuanAdapter(acct AICCAccount, hc *http.Client) *ciyuanAdapter {
	return &ciyuanAdapter{baseURL: strings.TrimRight(acct.BaseURL, "/"), apiKey: acct.AccessKey, http: hc}
}

func (a *ciyuanAdapter) call(ctx context.Context, action string, body any, out any) (err error) {
	start := time.Now()
	meta := aiccMeta{}
	defer func() {
		aiccTraceFrom(ctx).record(aiccCall{Action: action, RequestID: meta.RequestID,
			HTTPStatus: meta.HTTPStatus, Latency: time.Since(start), Attempt: 1, Err: errorText(err)})
	}()
	payload, err := common.Marshal(body)
	if err != nil {
		return err
	}
	endpoint := a.baseURL + "/api/v1/private/sd2/assets?Action=" + url.QueryEscape(action) + "&Version=2024-01-01"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	meta.HTTPStatus = resp.StatusCode
	meta.RequestID = resp.Header.Get("X-Request-ID")
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamRespBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxUpstreamRespBytes {
		return errInternal("ciyuan response too large")
	}
	var envelope struct {
		ResponseMetadata struct {
			RequestID string     `json:"RequestId"`
			Error     *volcError `json:"Error"`
		} `json:"ResponseMetadata"`
		Result json.RawMessage `json:"Result"`
	}
	if err := common.Unmarshal(raw, &envelope); err != nil {
		return &aiccError{HTTPStatus: resp.StatusCode, Body: fmt.Sprintf("invalid response: %v", err)}
	}
	if envelope.ResponseMetadata.RequestID != "" {
		meta.RequestID = envelope.ResponseMetadata.RequestID
	}
	if e := envelope.ResponseMetadata.Error; e != nil {
		return &apiError{HTTPStatus: resp.StatusCode, Code: e.Code, Message: e.Message}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &aiccError{HTTPStatus: resp.StatusCode, Body: string(raw)}
	}
	if out != nil && len(envelope.Result) > 0 {
		if err := common.Unmarshal(envelope.Result, out); err != nil {
			return fmt.Errorf("decode ciyuan %s: %w", action, err)
		}
	}
	return nil
}

func ciyuanGroup(g volcAssetGroup) aiccAssetGroup {
	return aiccAssetGroup{GroupID: g.Id, GroupType: g.GroupType, GroupName: g.Name, Description: g.Description,
		CreatedTime: g.CreateTime, UpdatedTime: g.UpdateTime}
}
func ciyuanAsset(v struct {
	volcAsset
	Error *volcError `json:"Error"`
}) aiccAsset {
	msg := v.StatusReason
	code := ""
	if v.Error != nil {
		msg = v.Error.Message
		code = v.Error.Code
	}
	return aiccAsset{AssetID: v.Id, GroupID: v.GroupId, AssetName: v.Name, AssetType: v.AssetType,
		AssetURL: v.URL, CoverURL: v.CoverURL, Status: v.Status, ErrorMessage: msg, ErrorCode: code,
		CreatedTime: v.CreateTime, UpdatedTime: v.UpdateTime}
}
func (a *ciyuanAdapter) createAssetGroup(ctx context.Context, r aiccCreateGroupReq) (aiccAssetGroup, error) {
	var v volcAssetGroup
	var id volcIDResult
	err := a.call(ctx, "CreateAssetGroup", volcCreateAssetGroupReq{GroupType: r.GroupType, Name: r.GroupName, Description: r.Description}, &id)
	v.Id, v.GroupType, v.Name = id.Id, r.GroupType, r.GroupName
	return ciyuanGroup(v), err
}
func (a *ciyuanAdapter) listAssetGroups(ctx context.Context, r aiccListGroupsReq) (aiccPageResult[aiccAssetGroup], error) {
	var v volcListResult[volcAssetGroup]
	if r.GroupType == "" {
		r.GroupType = "AIGC"
	}
	err := a.call(ctx, "ListAssetGroups", volcListReq{PageNumber: r.PageNo, PageSize: r.PageSize,
		Filter: volcListFilter{GroupIds: r.GroupIDs, GroupType: r.GroupType, Name: r.GroupName}}, &v)
	out := aiccPageResult[aiccAssetGroup]{TotalSize: v.TotalCount}
	for _, item := range v.Items {
		out.DataRows = append(out.DataRows, ciyuanGroup(item))
	}
	return out, err
}
func (a *ciyuanAdapter) getAssetGroup(ctx context.Context, id string) (aiccAssetGroup, error) {
	var v volcAssetGroup
	err := a.call(ctx, "GetAssetGroup", volcIDReq{Id: id}, &v)
	return ciyuanGroup(v), err
}
func (a *ciyuanAdapter) updateAssetGroup(ctx context.Context, id string, r aiccUpdateGroupReq) (aiccAssetGroup, error) {
	var v volcAssetGroup
	err := a.call(ctx, "UpdateAssetGroup", volcUpdateAssetGroupReq{Id: id, Name: r.GroupName, Description: r.Description}, &v)
	if err == nil && v.Id == "" {
		return a.getAssetGroup(ctx, id)
	}
	return ciyuanGroup(v), err
}
func (a *ciyuanAdapter) deleteAssetGroup(ctx context.Context, id string) (bool, error) {
	err := a.call(ctx, "DeleteAssetGroup", volcIDReq{Id: id}, nil)
	return err == nil, err
}
func (a *ciyuanAdapter) createVisualValidateSession(context.Context) (aiccVisualSession, error) {
	return aiccVisualSession{}, errInvalidAction("CreateVisualValidateSession (not enabled for this account)")
}
func (a *ciyuanAdapter) getAssetGroupByBytedToken(context.Context, aiccBytedTokenReq) (string, error) {
	return "", errInvalidAction("GetVisualValidateResult (not enabled for this account)")
}
func (a *ciyuanAdapter) createAsset(ctx context.Context, r aiccCreateAssetReq) (string, error) {
	var v volcIDResult
	err := a.call(ctx, "CreateAsset", volcCreateAssetReq{GroupId: r.GroupID, URL: r.AssetURL, AssetType: r.AssetType, Name: r.AssetName}, &v)
	return v.Id, err
}
func (a *ciyuanAdapter) listAssets(ctx context.Context, r aiccListAssetsReq) (aiccPageResult[aiccAsset], error) {
	var v struct {
		TotalCount int64 `json:"TotalCount"`
		Items      []struct {
			volcAsset
			Error *volcError `json:"Error"`
		} `json:"Items"`
	}
	statuses := make([]string, 0, len(r.Statuses))
	for _, status := range r.Statuses {
		statuses = append(statuses, statusToVolc(status))
	}
	err := a.call(ctx, "ListAssets", volcListReq{PageNumber: r.PageNo, PageSize: r.PageSize,
		Filter: volcListFilter{GroupIds: r.GroupIDs, GroupType: r.GroupType, Statuses: statuses, Name: r.AssetName}}, &v)
	out := aiccPageResult[aiccAsset]{TotalSize: v.TotalCount}
	for _, item := range v.Items {
		out.DataRows = append(out.DataRows, ciyuanAsset(item))
	}
	return out, err
}
func (a *ciyuanAdapter) getAsset(ctx context.Context, id string) (aiccAsset, error) {
	var v struct {
		volcAsset
		Error *volcError `json:"Error"`
	}
	err := a.call(ctx, "GetAsset", volcIDReq{Id: id}, &v)
	return ciyuanAsset(v), err
}
func (a *ciyuanAdapter) updateAsset(ctx context.Context, id string, r aiccUpdateAssetReq) (aiccAsset, error) {
	var v struct {
		volcAsset
		Error *volcError `json:"Error"`
	}
	err := a.call(ctx, "UpdateAsset", volcUpdateAssetReq{Id: id, Name: r.AssetName}, &v)
	if err == nil && v.Id == "" {
		return a.getAsset(ctx, id)
	}
	return ciyuanAsset(v), err
}
func (a *ciyuanAdapter) deleteAsset(ctx context.Context, id string) (bool, error) {
	err := a.call(ctx, "DeleteAsset", volcIDReq{Id: id}, nil)
	return err == nil, err
}
