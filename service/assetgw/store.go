package assetgw

import "time"
import "encoding/json"

type AICCAccount struct {
	ID                                               uint64
	Line, BaseURL, AccessKey, SecretKey, PoolID, Env string
}
type visualSessionRecord struct {
	UserID                   uint64
	BytedToken               string
	AccountID                uint64
	CallbackURL, ProjectName string
	ExpiresAt                *time.Time
}

const (
	ownAsset = "asset"
	ownGroup = "group"
)

type aiccOpenResult struct {
	RequestID    string          `json:"requestId"`
	State        string          `json:"state"`
	ErrorCode    string          `json:"errorCode"`
	ErrorMessage string          `json:"errorMessage"`
	Body         json.RawMessage `json:"body"`
}

type aiccOpenPageBody[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`
}

type aiccPageResult[T any] struct {
	TotalSize int64
	DataRows  []T
}

type aiccAssetGroup struct {
	ID          string `json:"id"`
	GroupID     string `json:"groupId"`
	GroupType   string `json:"groupType"`
	GroupName   string `json:"groupName"`
	Description string `json:"description"`
	CreatedTime string `json:"createdTime"`
	UpdatedTime string `json:"updatedTime"`
}

type aiccAsset struct {
	ID           string `json:"id"`
	AssetID      string `json:"assetId"`
	GroupID      string `json:"groupId"`
	AssetName    string `json:"assetName"`
	AssetType    string `json:"assetType"`
	AssetURL     string `json:"assetUrl"`
	CoverURL     string `json:"coverUrl"`
	Status       string `json:"status"`
	ErrorMessage string `json:"errorMessage"`
	ErrorCode    string `json:"errorCode"`
	CreatedTime  string `json:"createdTime"`
	UpdatedTime  string `json:"updatedTime"`
}
type ResolvedResource struct {
	ExternalID string
	UpstreamID string
	AccountID  uint64
	Mapped     bool
}

func (a AICCAccount) credential() aiccCredential {
	return aiccCredential{AccessKey: a.AccessKey, SecretKey: a.SecretKey, PoolID: a.PoolID}
}
