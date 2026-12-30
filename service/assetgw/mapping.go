package assetgw

import "strings"

// This file maps between the Volcengine private-asset wire shapes (PascalCase,
// what customers send/receive) and the China Mobile AICC adapter types
// (camelCase). Volcengine is the external contract; AICC field semantics are
// authoritative for AIGC, per the agreed design.
//
// Resource identifiers: Volcengine returns "Id" (e.g. "asset-..." / "group-..."),
// which corresponds to AICC's assetId / groupId (NOT AICC's internal numeric
// id). Get/Update/Delete Actions therefore take the resource in an "Id" field.

// ─── Volcengine request shapes (parsed from the JSON body) ──────────────────

type volcCreateAssetGroupReq struct {
	GroupType   string `json:"GroupType"`
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

type volcUpdateAssetGroupReq struct {
	Id          string `json:"Id"`
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

type volcCreateAssetReq struct {
	GroupId   string `json:"GroupId"`
	URL       string `json:"URL"`
	AssetType string `json:"AssetType"`
	Name      string `json:"Name"`
}

type volcUpdateAssetReq struct {
	Id   string `json:"Id"`
	Name string `json:"Name"`
}

type volcCreateVisualValidateSessionReq struct {
	CallbackURL string `json:"CallbackURL"`
	ProjectName string `json:"ProjectName"`
}

type volcGetVisualValidateResultReq struct {
	BytedToken  string `json:"BytedToken"`
	ProjectName string `json:"ProjectName"`
}

// volcIDReq is the body for single-resource Get/Delete Actions.
type volcIDReq struct {
	Id string `json:"Id"`
}

type volcListFilter struct {
	GroupIds  []string `json:"GroupIds"`
	GroupType string   `json:"GroupType"`
	Statuses  []string `json:"Statuses"`
	Name      string   `json:"Name"`
}

type volcListReq struct {
	Filter     volcListFilter `json:"Filter"`
	PageNumber int            `json:"PageNumber"`
	PageSize   int            `json:"PageSize"`
	SortBy     string         `json:"SortBy"`
	SortOrder  string         `json:"SortOrder"`
}

// ─── Volcengine response shapes ─────────────────────────────────────────────

type volcAssetGroup struct {
	Id          string `json:"Id"`
	GroupType   string `json:"GroupType"`
	Name        string `json:"Name"`
	Title       string `json:"Title"`
	Description string `json:"Description"`
	CreateTime  string `json:"CreateTime"`
	UpdateTime  string `json:"UpdateTime"`
}

type volcAsset struct {
	Id        string `json:"Id"`
	GroupId   string `json:"GroupId"`
	AssetType string `json:"AssetType"`
	Name      string `json:"Name"`
	URL       string `json:"URL"`
	CoverURL  string `json:"CoverURL,omitempty"`
	Status    string `json:"Status"`
	// StatusReason carries the upstream failure reason (AICC errorMessage) when
	// Status is Failed. Without it a failed asset looks like a blank failure:
	// the upstream only reports the cause in this one field.
	StatusReason string     `json:"StatusReason,omitempty"`
	Error        *volcError `json:"Error,omitempty"`
	CreateTime   string     `json:"CreateTime"`
	UpdateTime   string     `json:"UpdateTime"`
}

type volcIDResult struct {
	Id string `json:"Id"`
}

type volcVisualValidateSessionResult struct {
	BytedToken  string `json:"BytedToken"`
	H5Link      string `json:"H5Link"`
	CallbackURL string `json:"CallbackURL,omitempty"`
	ProjectName string `json:"ProjectName,omitempty"`
	ExpiresIn   int    `json:"ExpiresIn,omitempty"`
}

type volcVisualValidateResult struct {
	GroupId     string `json:"GroupId"`
	ProjectName string `json:"ProjectName,omitempty"`
}

type volcListResult[T any] struct {
	TotalCount int64 `json:"TotalCount"`
	Items      []T   `json:"Items"`
	PageNumber int   `json:"PageNumber"`
	PageSize   int   `json:"PageSize"`
}

// ─── Status case mapping ────────────────────────────────────────────────────

// statusToVolc converts an AICC status (ACTIVE/PROCESSING/FAILED) to the
// Volcengine title-case form (Active/Processing/Failed).
func statusToVolc(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "ACTIVE":
		return "Active"
	case "PROCESSING":
		return "Processing"
	case "FAILED":
		return "Failed"
	default:
		return s
	}
}

// statusToAICC converts a Volcengine status filter value to the AICC uppercase
// enum.
func statusToAICC(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func statusesToAICC(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, statusToAICC(s))
	}
	return out
}

// maxPageSize caps a caller-supplied page size to bound upstream load.
const maxPageSize = 100

// normPage applies Volcengine's default paging (page 1, size 10) and clamps the
// page size to maxPageSize.
func normPage(pageNumber, pageSize int) (int, int) {
	if pageNumber <= 0 {
		pageNumber = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return pageNumber, pageSize
}

// ─── DTO conversion (AICC → Volcengine) ─────────────────────────────────────

func toVolcAssetGroup(g aiccAssetGroup) volcAssetGroup {
	return volcAssetGroup{
		Id:          g.GroupID,
		GroupType:   g.GroupType,
		Name:        g.GroupName,
		Title:       g.GroupName,
		Description: g.Description,
		CreateTime:  g.CreatedTime,
		UpdateTime:  g.UpdatedTime,
	}
}

func toVolcAsset(a aiccAsset) volcAsset {
	out := volcAsset{
		Id:         a.AssetID,
		GroupId:    a.GroupID,
		AssetType:  a.AssetType,
		Name:       a.AssetName,
		URL:        a.AssetURL,
		CoverURL:   a.CoverURL,
		Status:     statusToVolc(a.Status),
		CreateTime: a.CreatedTime,
		UpdateTime: a.UpdatedTime,
	}
	// AICC only reports a cause for failed assets; surfacing it on other states
	// would leak a stale reason from an earlier attempt.
	if strings.EqualFold(strings.TrimSpace(a.Status), "FAILED") {
		out.StatusReason = a.ErrorMessage
		if a.ErrorMessage != "" {
			out.Error = &volcError{Code: a.ErrorCode, Message: a.ErrorMessage}
		}
	}
	return out
}

func toVolcAssetGroups(in []aiccAssetGroup) []volcAssetGroup {
	out := make([]volcAssetGroup, 0, len(in))
	for _, g := range in {
		out = append(out, toVolcAssetGroup(g))
	}
	return out
}

func toVolcAssets(in []aiccAsset) []volcAsset {
	out := make([]volcAsset, 0, len(in))
	for _, a := range in {
		out = append(out, toVolcAsset(a))
	}
	return out
}

// ─── Request conversion (Volcengine → AICC) ─────────────────────────────────

func (r volcCreateAssetGroupReq) toAICC() aiccCreateGroupReq {
	return aiccCreateGroupReq{GroupType: r.GroupType, GroupName: r.Name, Description: r.Description}
}

func (r volcUpdateAssetGroupReq) toAICC() aiccUpdateGroupReq {
	return aiccUpdateGroupReq{GroupName: r.Name, Description: r.Description}
}

func (r volcCreateAssetReq) toAICC() aiccCreateAssetReq {
	return aiccCreateAssetReq{GroupID: r.GroupId, AssetName: r.Name, AssetURL: r.URL, AssetType: r.AssetType}
}

func (r volcUpdateAssetReq) toAICC() aiccUpdateAssetReq {
	return aiccUpdateAssetReq{AssetName: r.Name}
}

func (r volcListReq) toAICCGroups() aiccListGroupsReq {
	pn, ps := normPage(r.PageNumber, r.PageSize)
	return aiccListGroupsReq{
		PageNo:    pn,
		PageSize:  ps,
		GroupType: r.Filter.GroupType,
		GroupName: r.Filter.Name,
		GroupIDs:  r.Filter.GroupIds,
	}
}

func (r volcListReq) toAICCAssets() aiccListAssetsReq {
	pn, ps := normPage(r.PageNumber, r.PageSize)
	groupType := strings.TrimSpace(r.Filter.GroupType)
	if groupType == "" {
		groupType = "AIGC"
	}
	return aiccListAssetsReq{
		PageNo:    pn,
		PageSize:  ps,
		GroupType: groupType,
		GroupIDs:  r.Filter.GroupIds,
		Statuses:  statusesToAICC(r.Filter.Statuses),
		AssetName: r.Filter.Name,
	}
}
