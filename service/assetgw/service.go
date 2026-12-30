package assetgw

import (
	"context"
	"github.com/QuantumNous/new-api/common"
	"strings"

	"fmt"
	"net/http"
	"regexp"
	"time"
)

// resourceIDPattern bounds resource ids to a safe character class, defending
// the upstream URL path against traversal/injection even though ids are
// server-issued and ownership-checked.
var resourceIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// accountSelector resolves upstream AICC accounts. Select returns the primary
// shared account (new groups, list queries); Get pins to the account a resource
// was created under.
type accountSelector interface {
	Select(ctx context.Context) (AICCAccount, error)
	Get(ctx context.Context, id uint64) (AICCAccount, error)
}

// ownershipRecorder tracks which customer owns which AICC resource, enforcing
// isolation over a shared upstream account.
type ownershipRecorder interface {
	Record(ctx context.Context, userID uint64, kind, resourceID string, accountID uint64) error
	Owns(ctx context.Context, userID uint64, kind, resourceID string) (accountID uint64, ok bool, err error)
	OwnedIDs(ctx context.Context, userID uint64, kind string) ([]string, error)
	Delete(ctx context.Context, userID uint64, kind, resourceID string) error
}

type visualSessionRecorder interface {
	RecordVisualSession(ctx context.Context, rec visualSessionRecord) error
	VisualSession(ctx context.Context, userID uint64, bytedToken string) (visualSessionRecord, bool, error)
}

type migrationResolver interface {
	ResolveOld(ctx context.Context, userID uint64, kind, oldID string) (ResolvedResource, bool, error)
	ReverseNew(ctx context.Context, userID uint64, kind, newID string) (oldID string, ok bool, err error)
}

// Service orchestrates the Volcengine→AICC translation: it enforces ownership,
// pins each request to the right upstream account, calls the AICC adapter, and
// maps results back to Volcengine shapes.
type Service struct {
	accounts   accountSelector
	owners     ownershipRecorder
	sessions   visualSessionRecorder
	migrations migrationResolver
	http       *http.Client
}

func NewService(accounts accountSelector, owners ownershipRecorder, sessions visualSessionRecorder, hc *http.Client) *Service {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Service{accounts: accounts, owners: owners, sessions: sessions, http: hc}
}

func (s *Service) SetMigrationResolver(resolver migrationResolver) {
	s.migrations = resolver
}

// Handle dispatches one Volcengine Action for an authenticated customer. The
// returned value becomes the envelope Result; the apiError (if any) becomes the
// envelope Error.
func (s *Service) Handle(ctx context.Context, userID uint64, action string, body []byte) (any, *apiError) {
	switch action {
	case "CreateAssetGroup":
		return dispatch(s.createAssetGroup, ctx, userID, body)
	case "ListAssetGroups":
		return dispatch(s.listAssetGroups, ctx, userID, body)
	case "GetAssetGroup":
		return dispatch(s.getAssetGroup, ctx, userID, body)
	case "UpdateAssetGroup":
		return dispatch(s.updateAssetGroup, ctx, userID, body)
	case "DeleteAssetGroup":
		return dispatch(s.deleteAssetGroup, ctx, userID, body)
	case "CreateVisualValidateSession":
		return dispatch(s.createVisualValidateSession, ctx, userID, body)
	case "GetVisualValidateResult":
		return dispatch(s.getVisualValidateResult, ctx, userID, body)
	case "CreateAsset":
		return dispatch(s.createAsset, ctx, userID, body)
	case "ListAssets":
		return dispatch(s.listAssets, ctx, userID, body)
	case "GetAsset":
		return dispatch(s.getAsset, ctx, userID, body)
	case "UpdateAsset":
		return dispatch(s.updateAsset, ctx, userID, body)
	case "DeleteAsset":
		return dispatch(s.deleteAsset, ctx, userID, body)
	default:
		return nil, errInvalidAction(action)
	}
}

// dispatch parses the JSON body into the action's request type and runs fn,
// normalizing any error into an apiError.
func dispatch[T any](fn func(context.Context, uint64, T) (any, error), ctx context.Context, userID uint64, body []byte) (any, *apiError) {
	var req T
	if len(body) > 0 {
		if err := common.Unmarshal(body, &req); err != nil {
			return nil, errInvalidParam("invalid request body: " + err.Error())
		}
	}
	res, err := fn(ctx, userID, req)
	if err != nil {
		return nil, toAPIError(err)
	}
	return res, nil
}

// adapterFor builds an adapter bound to a specific upstream account.
func (s *Service) adapterFor(acct AICCAccount) assetAdapter {
	if acct.Line == "ciyuanpulse" {
		return newCiyuanAdapter(acct, s.http)
	}
	return newAICCAdapter(acct, s.http)
}

func (s *Service) selectedLine(ctx context.Context, userID uint64) (string, error) {
	if p, ok := s.accounts.(interface {
		LineForUser(context.Context, uint64) (string, error)
	}); ok {
		return p.LineForUser(ctx, userID)
	}
	return "mobileclaw", nil
}

func (s *Service) selectForUser(ctx context.Context, userID uint64) (AICCAccount, error) {
	line, err := s.selectedLine(ctx, userID)
	if err != nil {
		return AICCAccount{}, err
	}
	if p, ok := s.accounts.(interface {
		SelectLine(context.Context, string) (AICCAccount, error)
	}); ok {
		return p.SelectLine(ctx, line)
	}
	return s.accounts.Select(ctx)
}

// requireOwn verifies userID owns the resource and returns the account it lives
// under. Non-ownership is surfaced as NotFound, matching Volcengine's "only
// resources in your own account" semantics.
func (s *Service) requireOwn(ctx context.Context, userID uint64, kind, id string) (uint64, error) {
	if id == "" {
		return 0, errInvalidParam("Id is required")
	}
	if !resourceIDPattern.MatchString(id) {
		return 0, errInvalidParam("Id has an invalid format")
	}
	acctID, ok, err := s.owners.Owns(ctx, userID, kind, id)
	if err != nil {
		return 0, errInternal(err.Error())
	}
	if !ok {
		return 0, errNotFound(fmt.Sprintf("%s %q not found", kind, id))
	}
	return acctID, nil
}

func (s *Service) resolveOwned(ctx context.Context, userID uint64, kind, id string) (ResolvedResource, error) {
	acctID, err := s.requireOwn(ctx, userID, kind, id)
	if err != nil {
		return ResolvedResource{}, err
	}
	if s.migrations != nil {
		res, ok, err := s.migrations.ResolveOld(ctx, userID, kind, id)
		if err != nil {
			return ResolvedResource{}, errInternal(err.Error())
		}
		if ok {
			return res, nil
		}
	}
	return ResolvedResource{ExternalID: id, UpstreamID: id, AccountID: acctID}, nil
}

func (s *Service) externalID(ctx context.Context, userID uint64, kind, upstreamID string) (string, error) {
	if s.migrations == nil || upstreamID == "" {
		return upstreamID, nil
	}
	oldID, ok, err := s.migrations.ReverseNew(ctx, userID, kind, upstreamID)
	if err != nil {
		return "", errInternal(err.Error())
	}
	if ok {
		return oldID, nil
	}
	return upstreamID, nil
}

// ─── Asset group actions ────────────────────────────────────────────────────

func (s *Service) createAssetGroup(ctx context.Context, userID uint64, req volcCreateAssetGroupReq) (any, error) {
	if req.GroupType == "" {
		req.GroupType = "AIGC"
	}
	acct, err := s.selectForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	g, err := s.adapterFor(acct).createAssetGroup(ctx, req.toAICC())
	if err != nil {
		return nil, err
	}
	if g.GroupID == "" {
		return nil, errInternal("upstream returned no group id")
	}
	if err := s.owners.Record(ctx, userID, ownGroup, g.GroupID, acct.ID); err != nil {
		_, _ = s.adapterFor(acct).deleteAssetGroup(ctx, g.GroupID)
		return nil, errInternal(err.Error())
	}
	return volcIDResult{Id: g.GroupID}, nil
}

func (s *Service) listAssetGroups(ctx context.Context, userID uint64, req volcListReq) (any, error) {
	owned, err := s.owners.OwnedIDs(ctx, userID, ownGroup)
	if err != nil {
		return nil, errInternal(err.Error())
	}
	ids, empty := intersectOwned(req.Filter.GroupIds, owned)
	pn, ps := normPage(req.PageNumber, req.PageSize)
	if empty {
		return volcListResult[volcAssetGroup]{Items: []volcAssetGroup{}, PageNumber: pn, PageSize: ps}, nil
	}
	idsByAccount, externalByUpstream, err := s.resolvedIDsByAccount(ctx, userID, ownGroup, ids)
	if err != nil {
		return nil, err
	}
	allowedSet := toSet(keys(externalByUpstream))
	items := make([]volcAssetGroup, 0, len(ids))
	var total int64
	for acctID, acctIDs := range idsByAccount {
		acct, err := s.accounts.Get(ctx, acctID)
		if err != nil {
			return nil, err
		}
		ar := req.toAICCGroups()
		ar.GroupIDs = acctIDs
		page, err := s.adapterFor(acct).listAssetGroups(ctx, ar)
		if err != nil {
			return nil, err
		}
		total += page.TotalSize
		for _, g := range page.DataRows {
			if allowedSet[g.GroupID] {
				vg := toVolcAssetGroup(g)
				if externalID := externalByUpstream[g.GroupID]; externalID != "" {
					vg.Id = externalID
				}
				items = append(items, vg)
			}
		}
	}
	return volcListResult[volcAssetGroup]{TotalCount: total, Items: items, PageNumber: pn, PageSize: ps}, nil
}

func (s *Service) getAssetGroup(ctx context.Context, userID uint64, req volcIDReq) (any, error) {
	res, err := s.resolveOwned(ctx, userID, ownGroup, req.Id)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, res.AccountID)
	if err != nil {
		return nil, err
	}
	g, err := s.adapterFor(acct).getAssetGroup(ctx, res.UpstreamID)
	if err != nil {
		return nil, err
	}
	vg := toVolcAssetGroup(g)
	vg.Id = res.ExternalID
	return vg, nil
}

func (s *Service) updateAssetGroup(ctx context.Context, userID uint64, req volcUpdateAssetGroupReq) (any, error) {
	res, err := s.resolveOwned(ctx, userID, ownGroup, req.Id)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, res.AccountID)
	if err != nil {
		return nil, err
	}
	g, err := s.adapterFor(acct).updateAssetGroup(ctx, res.UpstreamID, req.toAICC())
	if err != nil {
		return nil, err
	}
	vg := toVolcAssetGroup(g)
	vg.Id = res.ExternalID
	return vg, nil
}

func (s *Service) deleteAssetGroup(ctx context.Context, userID uint64, req volcIDReq) (any, error) {
	res, err := s.resolveOwned(ctx, userID, ownGroup, req.Id)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, res.AccountID)
	if err != nil {
		return nil, err
	}
	if _, err := s.adapterFor(acct).deleteAssetGroup(ctx, res.UpstreamID); err != nil {
		return nil, err
	}
	_ = s.owners.Delete(ctx, userID, ownGroup, req.Id)
	return struct{}{}, nil
}

// ─── Real-person visual validation actions ─────────────────────────────────

func (s *Service) createVisualValidateSession(ctx context.Context, userID uint64, req volcCreateVisualValidateSessionReq) (any, error) {
	if req.CallbackURL == "" {
		return nil, errInvalidParam("CallbackURL is required")
	}
	if s.sessions == nil {
		return nil, errInternal("visual validation session store is not configured")
	}
	projectName := req.ProjectName
	if projectName == "" {
		projectName = "default"
	}
	acct, err := s.selectForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	up, err := s.adapterFor(acct).createVisualValidateSession(ctx)
	if err != nil {
		return nil, err
	}
	if up.BytedToken == "" || up.H5Link == "" {
		return nil, errInternal("upstream returned incomplete visual validation session")
	}
	var expiresAt *time.Time
	if up.ExpiresIn > 0 {
		t := time.Now().Add(time.Duration(up.ExpiresIn) * time.Second)
		expiresAt = &t
	}
	if err := s.sessions.RecordVisualSession(ctx, visualSessionRecord{
		UserID:      userID,
		BytedToken:  up.BytedToken,
		AccountID:   acct.ID,
		CallbackURL: req.CallbackURL,
		ProjectName: projectName,
		ExpiresAt:   expiresAt,
	}); err != nil {
		return nil, errInternal(err.Error())
	}
	return volcVisualValidateSessionResult{
		BytedToken:  up.BytedToken,
		H5Link:      up.H5Link,
		CallbackURL: req.CallbackURL,
		ProjectName: projectName,
		ExpiresIn:   int(up.ExpiresIn),
	}, nil
}

func (s *Service) getVisualValidateResult(ctx context.Context, userID uint64, req volcGetVisualValidateResultReq) (any, error) {
	if req.BytedToken == "" {
		return nil, errInvalidParam("BytedToken is required")
	}
	if s.sessions == nil {
		return nil, errInternal("visual validation session store is not configured")
	}
	rec, ok, err := s.sessions.VisualSession(ctx, userID, req.BytedToken)
	if err != nil {
		return nil, errInternal(err.Error())
	}
	if !ok {
		return nil, errNotFound("visual validation session not found")
	}
	acct, err := s.accounts.Get(ctx, rec.AccountID)
	if err != nil {
		return nil, err
	}
	groupID, err := s.adapterFor(acct).getAssetGroupByBytedToken(ctx, aiccBytedTokenReq{BytedToken: req.BytedToken})
	if err != nil {
		return nil, err
	}
	if groupID == "" {
		return nil, errNotFound("visual validation group not ready")
	}
	if err := s.owners.Record(ctx, userID, ownGroup, groupID, rec.AccountID); err != nil {
		return nil, errInternal(err.Error())
	}
	projectName := rec.ProjectName
	if projectName == "" {
		projectName = req.ProjectName
	}
	return volcVisualValidateResult{GroupId: groupID, ProjectName: projectName}, nil
}

// ─── Asset actions ──────────────────────────────────────────────────────────

func (s *Service) createAsset(ctx context.Context, userID uint64, req volcCreateAssetReq) (any, error) {
	switch {
	case req.GroupId == "":
		return nil, errInvalidParam("GroupId is required")
	case !strings.HasPrefix(req.URL, "https://") || common.ValidateURLWithFetchSetting(req.URL, true, false, false, false, nil, nil, []string{"443"}, true) != nil:
		return nil, errInvalidParam("URL is required")
	case req.AssetType == "":
		return nil, errInvalidParam("AssetType is required")
	}
	// The asset must go into a group the customer owns, under that group's
	// upstream account.
	groupRes, err := s.resolveOwned(ctx, userID, ownGroup, req.GroupId)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, groupRes.AccountID)
	if err != nil {
		return nil, err
	}
	line, err := s.selectedLine(ctx, userID)
	if err != nil {
		return nil, err
	}
	if acct.Line != "" && acct.Line != line {
		return nil, errInvalidParam("素材组不适用于当前账号，请重新创建素材组")
	}
	if pool, ok := s.accounts.(interface {
		HasVideoRoute(context.Context, string, uint64) (bool, error)
	}); ok {
		available, err := pool.HasVideoRoute(ctx, line, acct.ID)
		if err != nil {
			return nil, errInternal(err.Error())
		}
		if !available {
			return nil, errInvalidParam("该素材组暂不可用于视频生成，请使用新素材组或联系平台支持")
		}
	}
	upReq := req
	upReq.GroupId = groupRes.UpstreamID
	id, err := s.adapterFor(acct).createAsset(ctx, upReq.toAICC())
	if err != nil {
		return nil, err
	}
	if id == "" {
		return nil, errInternal("upstream returned no asset id")
	}
	if err := s.owners.Record(ctx, userID, ownAsset, id, acct.ID); err != nil {
		_, _ = s.adapterFor(acct).deleteAsset(ctx, id)
		return nil, errInternal(err.Error())
	}
	return volcIDResult{Id: id}, nil
}

func (s *Service) listAssets(ctx context.Context, userID uint64, req volcListReq) (any, error) {
	// Isolation boundary for assets is the owning group: customers only see
	// assets inside groups they created.
	owned, err := s.owners.OwnedIDs(ctx, userID, ownGroup)
	if err != nil {
		return nil, errInternal(err.Error())
	}
	ids, empty := intersectOwned(req.Filter.GroupIds, owned)
	pn, ps := normPage(req.PageNumber, req.PageSize)
	if empty {
		return volcListResult[volcAsset]{Items: []volcAsset{}, PageNumber: pn, PageSize: ps}, nil
	}
	idsByAccount, externalGroupByUpstream, err := s.resolvedIDsByAccount(ctx, userID, ownGroup, ids)
	if err != nil {
		return nil, err
	}
	allowedSet := toSet(keys(externalGroupByUpstream))
	items := make([]volcAsset, 0, len(ids))
	var total int64
	for acctID, acctIDs := range idsByAccount {
		acct, err := s.accounts.Get(ctx, acctID)
		if err != nil {
			return nil, err
		}
		ar := req.toAICCAssets()
		ar.GroupIDs = acctIDs
		page, err := s.adapterFor(acct).listAssets(ctx, ar)
		if err != nil {
			return nil, err
		}
		total += page.TotalSize
		for _, a := range page.DataRows {
			if allowedSet[a.GroupID] {
				va := toVolcAsset(a)
				if externalID, err := s.externalID(ctx, userID, ownAsset, va.Id); err != nil {
					return nil, err
				} else {
					va.Id = externalID
				}
				if externalGroupID := externalGroupByUpstream[va.GroupId]; externalGroupID != "" {
					va.GroupId = externalGroupID
				}
				items = append(items, va)
			}
		}
	}
	return volcListResult[volcAsset]{TotalCount: total, Items: items, PageNumber: pn, PageSize: ps}, nil
}

func (s *Service) getAsset(ctx context.Context, userID uint64, req volcIDReq) (any, error) {
	res, err := s.resolveOwned(ctx, userID, ownAsset, req.Id)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, res.AccountID)
	if err != nil {
		return nil, err
	}
	a, err := s.adapterFor(acct).getAsset(ctx, res.UpstreamID)
	if err != nil {
		return nil, err
	}
	va := toVolcAsset(a)
	va.Id = res.ExternalID
	if externalGroupID, err := s.externalID(ctx, userID, ownGroup, va.GroupId); err != nil {
		return nil, err
	} else {
		va.GroupId = externalGroupID
	}
	return va, nil
}

func (s *Service) updateAsset(ctx context.Context, userID uint64, req volcUpdateAssetReq) (any, error) {
	res, err := s.resolveOwned(ctx, userID, ownAsset, req.Id)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, res.AccountID)
	if err != nil {
		return nil, err
	}
	a, err := s.adapterFor(acct).updateAsset(ctx, res.UpstreamID, req.toAICC())
	if err != nil {
		return nil, err
	}
	va := toVolcAsset(a)
	va.Id = res.ExternalID
	if externalGroupID, err := s.externalID(ctx, userID, ownGroup, va.GroupId); err != nil {
		return nil, err
	} else {
		va.GroupId = externalGroupID
	}
	return va, nil
}

func (s *Service) deleteAsset(ctx context.Context, userID uint64, req volcIDReq) (any, error) {
	res, err := s.resolveOwned(ctx, userID, ownAsset, req.Id)
	if err != nil {
		return nil, err
	}
	acct, err := s.accounts.Get(ctx, res.AccountID)
	if err != nil {
		return nil, err
	}
	if _, err := s.adapterFor(acct).deleteAsset(ctx, res.UpstreamID); err != nil {
		return nil, err
	}
	_ = s.owners.Delete(ctx, userID, ownAsset, req.Id)
	return struct{}{}, nil
}

// ─── Ownership filter helpers ───────────────────────────────────────────────

func toSet(ids []string) map[string]bool {
	m := make(map[string]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// intersectOwned restricts a customer-supplied GroupIds filter to the set the
// customer actually owns. When the customer supplies no filter, the owned set
// is used. empty=true means the result is provably empty (skip the upstream
// call): either the customer owns nothing, or asked only for unowned groups.
func intersectOwned(requested, owned []string) (ids []string, empty bool) {
	if len(owned) == 0 {
		return nil, true
	}
	if len(requested) == 0 {
		return owned, false
	}
	ownedSet := toSet(owned)
	out := make([]string, 0, len(requested))
	for _, id := range requested {
		if ownedSet[id] {
			out = append(out, id)
		}
	}
	return out, len(out) == 0
}

func (s *Service) resolvedIDsByAccount(ctx context.Context, userID uint64, kind string, ids []string) (map[uint64][]string, map[string]string, error) {
	out := make(map[uint64][]string)
	externalByUpstream := make(map[string]string, len(ids))
	for _, id := range ids {
		res, err := s.resolveOwned(ctx, userID, kind, id)
		if err != nil {
			return nil, nil, err
		}
		out[res.AccountID] = append(out[res.AccountID], res.UpstreamID)
		externalByUpstream[res.UpstreamID] = res.ExternalID
	}
	return out, externalByUpstream, nil
}
