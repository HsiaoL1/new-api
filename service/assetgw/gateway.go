package assetgw

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Only accounts explicitly bound by the operator participate in this gateway.
type route struct {
	AICCAccount
	Channels []int
}
type config struct {
	Master string
	Routes map[string]route
}

var cfg config

type AssetKey struct {
	AK        string    `gorm:"primaryKey;size:64" json:"access_key_id"`
	UserID    int       `json:"-"`
	TokenID   int       `json:"-"`
	Name      string    `json:"name"`
	Route     string    `json:"group"`
	AccountID uint64    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
type AssetOwner struct {
	UserID    uint64 `gorm:"index"`
	AccountID uint64 `gorm:"primaryKey;autoIncrement:false"`
	Kind      string `gorm:"primaryKey;size:16"`
	Resource  string `gorm:"primaryKey;size:128"`
}
type AssetNonce struct {
	Digest  string `gorm:"primaryKey;size:64"`
	Expires int64  `gorm:"index"`
}
type AssetSession struct {
	Digest            string `gorm:"primaryKey;size:64"`
	UserID, AccountID uint64
	ProjectName       string
	ExpiresAt         time.Time
}

func Init() error {
	path := os.Getenv("SDREEL_ASSET_CONFIG")
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var next config
	if common.Unmarshal(b, &next) != nil || len(next.Master) < 32 {
		return errors.New("invalid asset config")
	}
	if err = model.DB.AutoMigrate(&AssetKey{}, &AssetOwner{}, &AssetNonce{}, &AssetSession{}); err != nil {
		return err
	}
	cfg = next
	return nil
}
func (r route) Select(context.Context) (AICCAccount, error)         { return r.AICCAccount, nil }
func (r route) LineForUser(context.Context, uint64) (string, error) { return r.Line, nil }
func (r route) Get(ctx context.Context, id uint64) (AICCAccount, error) {
	if id != r.ID {
		return AICCAccount{}, errNotFound("account unavailable")
	}
	return r.Select(ctx)
}
func (r route) Record(ctx context.Context, u uint64, k, id string, a uint64) error {
	if r.ID != a || !resourceIDPattern.MatchString(id) {
		return errors.New("invalid resource")
	}
	row := AssetOwner{UserID: u, AccountID: a, Kind: k, Resource: id}
	return model.DB.WithContext(ctx).Where(&row).FirstOrCreate(&row).Error
}
func (r route) Owns(ctx context.Context, u uint64, k, id string) (uint64, bool, error) {
	var n int64
	e := model.DB.WithContext(ctx).Model(&AssetOwner{}).Where("user_id=? AND account_id=? AND kind=? AND resource=?", u, r.ID, k, id).Count(&n).Error
	return r.ID, n == 1, e
}
func (r route) OwnedIDs(ctx context.Context, u uint64, k string) ([]string, error) {
	var ids []string
	e := model.DB.WithContext(ctx).Model(&AssetOwner{}).Where("user_id=? AND account_id=? AND kind=?", u, r.ID, k).Pluck("resource", &ids).Error
	return ids, e
}
func (r route) Delete(ctx context.Context, u uint64, k, id string) error {
	return model.DB.WithContext(ctx).Where("user_id=? AND account_id=? AND kind=? AND resource=?", u, r.ID, k, id).Delete(&AssetOwner{}).Error
}
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func (r route) RecordVisualSession(ctx context.Context, v visualSessionRecord) error {
	until := time.Now().Add(time.Hour)
	if v.ExpiresAt != nil {
		until = *v.ExpiresAt
	}
	return model.DB.WithContext(ctx).Create(&AssetSession{digest(v.BytedToken), v.UserID, r.ID, v.ProjectName, until}).Error
}
func (r route) VisualSession(ctx context.Context, u uint64, t string) (visualSessionRecord, bool, error) {
	var v AssetSession
	e := model.DB.WithContext(ctx).Where("digest=? AND user_id=? AND account_id=? AND expires_at>?", digest(t), u, r.ID, time.Now()).First(&v).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return visualSessionRecord{}, false, nil
	}
	return visualSessionRecord{UserID: u, AccountID: r.ID, ProjectName: v.ProjectName, ExpiresAt: &v.ExpiresAt}, e == nil, e
}
func secret(ak string) string {
	h := hmac.New(sha256.New, []byte(cfg.Master))
	h.Write([]byte("sdreel-assets/" + ak))
	return hex.EncodeToString(h.Sum(nil))
}
func Credentials(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	u, t := c.GetInt("id"), c.GetInt("token_id")
	g := model.Policy(c).Route(c.GetString("group"))
	r, ok := cfg.Routes[g]
	if !ok || u == 0 || t == 0 {
		c.Status(403)
		return
	}
	db := model.DB.Where("user_id=? AND token_id=? AND route=?", u, t, g)
	switch c.Request.Method {
	case "POST":
		var input struct {
			Name string `json:"name"`
		}
		if c.ShouldBindJSON(&input) != nil || len(input.Name) > 64 || strings.TrimSpace(input.Name) == "" {
			c.Status(400)
			return
		}
		var raw [18]byte
		if _, err := rand.Read(raw[:]); err != nil {
			c.Status(500)
			return
		}
		key := AssetKey{AK: "AKSD" + hex.EncodeToString(raw[:]), UserID: u, TokenID: t, Name: input.Name, Route: g, AccountID: r.ID}
		if model.DB.Create(&key).Error != nil {
			c.Status(500)
			return
		}
		c.JSON(200, gin.H{"name": key.Name, "access_key_id": key.AK, "secret_access_key": secret(key.AK)})
	case "GET":
		var rows []AssetKey
		if db.Find(&rows).Error != nil {
			c.Status(500)
			return
		}
		c.JSON(200, rows)
	case "DELETE":
		result := db.Where("ak=?", c.Param("ak")).Delete(&AssetKey{})
		if result.Error != nil {
			c.Status(500)
			return
		}
		if result.RowsAffected == 0 {
			c.Status(404)
			return
		}
		c.Status(204)
	}
}

const version = "2024-01-01"

func Signed(c *gin.Context) {
	auth, e := parseVolcAuthHeader(c.GetHeader("Authorization"))
	deny := func() { c.AbortWithStatusJSON(401, gin.H{"error": "Invalid asset credentials"}) }
	if e != nil || len(cfg.Master) < 32 || auth.Service != "ark" || auth.Region != "cn-beijing" || c.Query("Version") != version || !resourceIDPattern.MatchString(c.Query("Action")) {
		deny()
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	if e != nil || verifyVolcSignature(c.Request, auth, secret(auth.AccessKeyID), b, time.Now()) != nil {
		deny()
		return
	}
	var k AssetKey
	if model.DB.First(&k, "ak=?", auth.AccessKeyID).Error != nil {
		deny()
		return
	}
	t, e := model.GetTokenByIds(k.TokenID, k.UserID)
	r, ok := cfg.Routes[k.Route]
	user, userErr := model.GetUserCache(k.UserID)
	if e != nil || userErr != nil || !ok || r.ID != k.AccountID || (model.RelayPolicy{VideoLine: user.VideoLine}).ForGroup(t.Group).Route(t.Group) != k.Route {
		deny()
		return
	}
	now := time.Now()
	if model.DB.Where("expires < ?", now.Unix()).Delete(&AssetNonce{}).Error != nil || model.DB.Create(&AssetNonce{digest(strings.ToLower(auth.Signature)), now.Add(2 * volcMaxSkew).Unix()}).Error != nil {
		deny()
		return
	}
	c.Set("asset_key", k)
	c.Set("asset_body", b)
	c.Request.Header.Set("Authorization", "Bearer sk-"+t.Key)
}
func Handle(c *gin.Context) {
	k := c.MustGet("asset_key").(AssetKey)
	if k.UserID != c.GetInt("id") || k.TokenID != c.GetInt("token_id") || k.Route != model.Policy(c).Route(c.GetString("group")) {
		c.Status(403)
		return
	}
	r := cfg.Routes[k.Route]
	client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	action := c.Query("Action")
	id := common.GetUUID()
	v, e := NewService(r, r, r, client).Handle(c.Request.Context(), uint64(k.UserID), action, c.MustGet("asset_body").([]byte))
	if e != nil {
		e.Message = e.Code
		c.JSON(e.HTTPStatus, newErrorEnvelope(id, "", action, version, e))
		return
	}
	c.JSON(200, newResultEnvelope(id, "", action, version, v))
}

// Check the actual outgoing JSON after mapping and plugin transformations.
func CheckReferences(ctx context.Context, uid, channel int, group string, body []byte) error {
	r, ok := cfg.Routes[group]
	bound := false
	for _, id := range r.Channels {
		if id == channel {
			bound = true
		}
	}
	var value any
	if common.Unmarshal(body, &value) != nil {
		return errors.New("invalid video request")
	}
	var check func(any) error
	check = func(v any) error {
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				if err := check(item); err != nil {
					return err
				}
			}
		case map[string]any:
			for _, item := range x {
				if err := check(item); err != nil {
					return err
				}
			}
		case string:
			if !strings.Contains(strings.ToLower(x), "asset://") {
				return nil
			}
			id, has := strings.CutPrefix(x, "asset://")
			if ok && bound && has && resourceIDPattern.MatchString(id) {
				_, owned, err := r.Owns(ctx, uint64(uid), ownAsset, id)
				if err == nil && owned {
					return nil
				}
			}
			return errors.New("asset not available for this account and route")
		}
		return nil
	}
	return check(value)
}
