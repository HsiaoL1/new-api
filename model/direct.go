package model

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// Direct credentials are separate from relay channels and tokens.
type DirectConnection struct {
	ID          int           `json:"id"`
	UserID      int           `json:"-" gorm:"index;not null"`
	Name        string        `json:"name" gorm:"size:128"`
	Template    string        `json:"template" gorm:"size:32"`
	BaseURL     string        `json:"base_url" gorm:"size:512"`
	AssetURL    string        `json:"asset_url" gorm:"size:512"`
	Region      string        `json:"region" gorm:"size:64"`
	Space       string        `json:"space" gorm:"size:128"`
	ResourceRef string        `json:"resource_ref,omitempty" gorm:"size:128"`
	Enabled     bool          `json:"enabled"`
	ExpiresAt   int64         `json:"expires_at"`
	Sealed      string        `json:"-" gorm:"type:text"`
	Hint        string        `json:"hint" gorm:"size:32"`
	AccessHint  string        `json:"access_hint" gorm:"size:32"`
	Models      []DirectModel `json:"models" gorm:"-"`
}

type DirectModel struct {
	ID           int    `json:"-"`
	ConnectionID int    `json:"-" gorm:"uniqueIndex:idx_direct_connection_model"`
	Code         string `json:"code" gorm:"size:96;uniqueIndex:idx_direct_connection_model"`
	Model        string `json:"model" gorm:"size:160"`
	Topic        string `json:"topic" gorm:"size:80"`
	Generate     bool   `json:"generate"`
	Query        bool   `json:"query"`
	AssetWrite   bool   `json:"asset_write"`
	Assets       bool   `json:"assets"`
}

type DirectSecrets struct {
	APIKey string `json:"api_key,omitempty"`
	AK     string `json:"ak,omitempty"`
	SK     string `json:"sk,omitempty"`
}

type DirectEdit struct {
	DirectConnection
	DirectSecrets
}

type DirectConfig struct {
	Type        string             `json:"customer_type"`
	CustomerRef string             `json:"customer_ref,omitempty"`
	Version     int                `json:"version"`
	Connections []DirectConnection `json:"connections"`
}

type DirectUpdate struct {
	UpstreamRevoked bool         `json:"upstream_revoked"`
	Type            string       `json:"customer_type"`
	CustomerRef     string       `json:"customer_ref"`
	Version         int          `json:"version"`
	Connections     []DirectEdit `json:"connections"`
}

var (
	ErrDirectConflict = errors.New("direct access configuration changed")
	ErrDirectInvalid  = errors.New("invalid direct access configuration")
	ErrDirectKey      = errors.New("direct credential encryption unavailable")
	directCode        = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,95}$`)
	directModel       = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:@+-]{0,159}$`)
)

func directCipher() (cipher.AEAD, error) {
	// Never use the randomly generated startup fallback for durable secrets.
	secret := os.Getenv("DIRECT_CREDENTIAL_KEY")
	if secret == "" {
		secret = os.Getenv("CRYPTO_SECRET")
	}
	if len(secret) < 32 {
		return nil, ErrDirectKey
	}
	key := sha256.Sum256([]byte("sdreel/direct/v1\x00" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (c DirectConnection) binding() []byte {
	return fmt.Appendf(nil, "direct/v1/%d/%d/%s/%s/%s", c.UserID, c.ID, c.Template, c.BaseURL, c.AssetURL)
}

func (c DirectConnection) decrypt() (DirectSecrets, error) {
	var creds DirectSecrets
	a, err := directCipher()
	if err != nil {
		return creds, err
	}
	b, err := base64.StdEncoding.DecodeString(c.Sealed)
	if err != nil {
		return creds, ErrDirectKey
	}
	raw, err := a.Open(nil, nil, b, c.binding())
	if err != nil || common.Unmarshal(raw, &creds) != nil {
		return DirectSecrets{}, ErrDirectKey
	}
	return creds, nil
}

func (c *DirectConnection) encrypt(s DirectSecrets) error {
	a, err := directCipher()
	if err != nil {
		return err
	}
	raw, err := common.Marshal(s)
	if err != nil {
		return err
	}
	c.Sealed = base64.StdEncoding.EncodeToString(a.Seal(nil, nil, raw, c.binding()))
	c.Hint = ""
	if s.APIKey != "" {
		c.Hint = "••••" + s.APIKey[len(s.APIKey)-4:]
	}
	c.AccessHint = ""
	if s.AK != "" {
		c.AccessHint = "••••" + s.AK[len(s.AK)-4:]
	}
	return nil
}

func validDirectURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= 512 && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && !strings.ContainsAny(raw, "\"'$\x60\\# \t\n\r") && u.String() == raw
}

func validDirectSecret(s string) bool {
	return len(s) >= 8 && len(s) <= 4096 && !strings.ContainsFunc(s, func(r rune) bool { return r < 33 || r > 126 })
}

func (c *DirectConnection) validate(s *DirectSecrets, seen map[string]bool) error {
	c.Name = strings.TrimSpace(c.Name)
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	c.AssetURL = strings.TrimRight(c.AssetURL, "/")
	if c.Name == "" || len(c.Name) > 128 || !validDirectURL(c.BaseURL) || c.ExpiresAt < 0 || len(c.Models) == 0 || len(c.Models) > 64 || len(c.ResourceRef) > 128 || len(c.Space) > 128 || len(c.Region) > 64 {
		return ErrDirectInvalid
	}
	if c.Template != "chat" && c.Template != "seedance" {
		return ErrDirectInvalid
	}
	assets, inference := false, c.Template == "chat"
	local := map[string]bool{}
	for i := range c.Models {
		m := &c.Models[i]
		if c.Template == "chat" {
			m.Generate = true
			m.Query = false
		}
		if !directCode.MatchString(m.Code) || !directModel.MatchString(m.Model) || local[m.Code] {
			return ErrDirectInvalid
		}
		if m.Topic != "" {
			switch c.Template {
			case "chat":
				if m.Topic != "chat" && m.Topic != "vision" {
					return ErrDirectInvalid
				}
			case "seedance":
				if m.Topic != "video" && m.Topic != "seedance" {
					return ErrDirectInvalid
				}
			}
		}
		if m.AssetWrite && !m.Assets {
			return ErrDirectInvalid
		}
		if c.Template == "seedance" && !m.Generate && !m.Query && !m.Assets {
			return ErrDirectInvalid
		}
		inference = inference || m.Generate || m.Query
		local[m.Code] = true
		if c.Enabled && (c.ExpiresAt == 0 || c.ExpiresAt > time.Now().Unix()) {
			if seen[m.Code] {
				return ErrDirectConflict
			}
			seen[m.Code] = true
		}
		assets = assets || m.Assets
	}
	if !inference {
		s.APIKey = ""
	} else if !validDirectSecret(s.APIKey) {
		return ErrDirectInvalid
	}
	if assets {
		if c.Template != "seedance" || !validDirectURL(c.AssetURL) || !validDirectSecret(s.AK) || !validDirectSecret(s.SK) {
			return ErrDirectInvalid
		}
	} else {
		c.AssetURL, c.Space, c.Region = "", "", ""
		s.AK, s.SK = "", ""
	}
	return nil
}

func readDirect(tx *gorm.DB, u User, admin bool) (DirectConfig, error) {
	out := DirectConfig{Type: u.CustomerType, Version: u.DirectVersion, Connections: []DirectConnection{}}
	if admin {
		out.CustomerRef = u.AIPlatformCustomerID
	} else if u.CustomerType != "direct" || u.Status != common.UserStatusEnabled {
		return out, nil
	}
	q := tx.Where("user_id = ?", u.Id)
	if !admin {
		q = q.Where("enabled = ? AND (expires_at = 0 OR expires_at > ?)", true, time.Now().Unix())
	}
	if err := q.Order("id").Find(&out.Connections).Error; err != nil {
		return out, err
	}
	ids := make([]int, 0, len(out.Connections))
	for i := range out.Connections {
		c := &out.Connections[i]
		if !admin {
			c.ResourceRef = ""
		}
		ids = append(ids, c.ID)
	}
	if len(ids) > 0 {
		var models []DirectModel
		if err := tx.Where("connection_id IN ?", ids).Order("id").Find(&models).Error; err != nil {
			return out, err
		}
		for i := range out.Connections {
			c := &out.Connections[i]
			for _, m := range models {
				if m.ConnectionID == c.ID {
					c.Models = append(c.Models, m)
				}
			}
		}
	}
	return out, nil
}

func DirectFor(id int, admin bool) (out DirectConfig, err error) {
	if id <= 0 {
		return out, ErrDirectInvalid
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		var u User
		if e := tx.First(&u, id).Error; e != nil {
			return e
		}
		var e error
		out, e = readDirect(tx, u, admin)
		if e != nil {
			return e
		}
		var current int
		if e = tx.Model(&User{}).Where("id = ?", id).Select("direct_version").Scan(&current).Error; e != nil {
			return e
		}
		if current != out.Version {
			return ErrDirectConflict
		}
		return nil
	})
	return
}

func SaveDirect(id, actorRole int, in DirectUpdate) error {
	if id <= 0 || actorRole < common.RoleAdminUser || in.Version < 0 || len(in.CustomerRef) > 128 || len(in.Connections) > 32 || (in.Type != "direct" && in.Type != "normal") {
		return ErrDirectInvalid
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		var u User
		if err := lockForUpdate(tx).First(&u, id).Error; err != nil {
			return err
		}
		if actorRole != common.RoleRootUser && actorRole <= u.Role {
			return ErrDirectInvalid
		}
		if u.DirectVersion != in.Version {
			return ErrDirectConflict
		}
		update := tx.Table("users").Where("id = ? AND direct_version = ?", id, in.Version).Updates(map[string]any{"customer_type": in.Type, "ai_platform_customer_id": in.CustomerRef, "direct_version": in.Version + 1})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return ErrDirectConflict
		}
		if in.Type == "normal" {
			return tx.Model(&DirectConnection{}).Where("user_id = ?", id).Update("enabled", false).Error
		}
		old, err := readDirect(tx, u, true)
		if err != nil {
			return err
		}
		byID := map[int]DirectConnection{}
		for _, item := range old.Connections {
			byID[item.ID] = item
		}
		seen := map[string]bool{}
		for _, edit := range in.Connections {
			c, s := edit.DirectConnection, edit.DirectSecrets
			c.UserID = id
			if c.ID != 0 {
				prev, ok := byID[c.ID]
				if !ok {
					return ErrDirectInvalid
				}
				delete(byID, c.ID)
				prior, err := prev.decrypt()
				if err != nil {
					return err
				}
				if s.APIKey == "" {
					if prev.BaseURL == strings.TrimRight(c.BaseURL, "/") && prev.Template == c.Template {
						s.APIKey = prior.APIKey
					}
				}
				if s.AK == "" && s.SK == "" {
					if prev.AssetURL == strings.TrimRight(c.AssetURL, "/") {
						s.AK, s.SK = prior.AK, prior.SK
					}
				} else if s.AK == "" || s.SK == "" {
					return ErrDirectInvalid
				}
			}
			if err := c.validate(&s, seen); err != nil {
				return err
			}
			if c.ID == 0 {
				if err := tx.Create(&c).Error; err != nil {
					return err
				}
			}
			if err := c.encrypt(s); err != nil {
				return err
			}
			if err := tx.Save(&c).Error; err != nil {
				return err
			}
			if err := tx.Where("connection_id = ?", c.ID).Delete(&DirectModel{}).Error; err != nil {
				return err
			}
			for i := range c.Models {
				c.Models[i].ID = 0
				c.Models[i].ConnectionID = c.ID
			}
			if err := tx.Create(&c.Models).Error; err != nil {
				return err
			}
		}
		for _, prev := range byID {
			if err := tx.Where("connection_id = ?", prev.ID).Delete(&DirectModel{}).Error; err != nil {
				return err
			}
			if err := tx.Delete(&prev).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func RevealDirect(userID, connectionID int) (DirectSecrets, error) {
	config, err := DirectFor(userID, false)
	if err != nil {
		return DirectSecrets{}, err
	}
	for _, c := range config.Connections {
		if c.ID == connectionID {
			return c.decrypt()
		}
	}
	return DirectSecrets{}, gorm.ErrRecordNotFound
}

// FillDirectCounts batches the active grants for the current page of users.
func FillDirectCounts(users []*User) error {
	byID := map[int]*User{}
	ids := []int{}
	for _, u := range users {
		if u.CustomerType == "direct" && u.Status == common.UserStatusEnabled {
			byID[u.Id] = u
			ids = append(ids, u.Id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var counts []struct {
		UserID int
		Total  int
	}
	err := DB.Table("direct_connections AS dc").Joins("JOIN direct_models AS dm ON dm.connection_id = dc.id").Where("dc.user_id IN ? AND dc.enabled = ? AND (dc.expires_at = 0 OR dc.expires_at > ?)", ids, true, time.Now().Unix()).Select("dc.user_id, COUNT(*) AS total").Group("dc.user_id").Scan(&counts).Error
	if err != nil {
		return err
	}
	for _, row := range counts {
		byID[row.UserID].DirectModelCount = row.Total
	}
	return nil
}
