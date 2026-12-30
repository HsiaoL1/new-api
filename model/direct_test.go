package model

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDirectAuthorization(t *testing.T) {
	t.Setenv("DIRECT_CREDENTIAL_KEY", strings.Repeat("k", 32))
	dialects := []gorm.Dialector{sqlite.Open(":memory:")}
	if d := os.Getenv("SD_TEST_MYSQL"); d != "" {
		dialects = append(dialects, mysql.Open(d))
	}
	if d := os.Getenv("SD_TEST_POSTGRES"); d != "" {
		dialects = append(dialects, postgres.Open(d))
	}
	for _, dialect := range dialects {
		t.Run(dialect.Name(), func(t *testing.T) {
			db, err := gorm.Open(dialect)
			require.NoError(t, err)
			if dialect.Name() == "sqlite" {
				var version string
				require.NoError(t, db.Raw("SELECT sqlite_version()").Scan(&version).Error)
				t.Log(version)
			}
			orig := DB
			DB = db
			defer func() { DB = orig; sqlDB, _ := db.DB(); sqlDB.Close() }()
			for range 2 {
				require.NoError(t, db.AutoMigrate(&User{}, &DirectConnection{}, &DirectModel{}))
			}
			a := User{AffCode: "testa", Username: "direct_test", CustomerType: "direct", Role: 1, Status: 1, Quota: 910}
			require.NoError(t, db.Create(&a).Error)
			defer db.Where("id = ?", a.Id).Unscoped().Delete(&User{})
			defer db.Where("user_id = ?", a.Id).Delete(&DirectConnection{})
			cfg, err := DirectFor(a.Id, false)
			require.NoError(t, err)
			require.Equal(t, "normal", cfg.Type)
			in := DirectUpdate{Type: "direct", CustomerRef: "internal", Connections: []DirectEdit{{DirectConnection: DirectConnection{Name: "Test", BaseURL: "https://example.org/api/v3", Template: "seedance", Enabled: true, AssetURL: "https://example.org", Models: []DirectModel{{Code: "seedance-2.6", Model: "ep-demo", Generate: true, Query: true, Assets: true}}}, DirectSecrets: DirectSecrets{APIKey: "example-api-secret", AK: "example-access", SK: "example-secret"}}}}
			require.Error(t, SaveDirect(a.Id, 1, in))
			require.NoError(t, SaveDirect(a.Id, 10, in))
			require.ErrorIs(t, SaveDirect(a.Id, 10, in), ErrDirectConflict)
			cfg, err = DirectFor(a.Id, false)
			require.NoError(t, err)
			require.Len(t, cfg.Connections, 1)
			c := cfg.Connections[0]
			defer db.Where("connection_id = ?", c.ID).Delete(&DirectModel{})
			require.NotContains(t, c.Sealed, "example")
			b, err := common.Marshal(cfg)
			require.NoError(t, err)
			for _, s := range []string{"internal", "example-api-secret", "example-secret", c.Sealed} {
				require.NotContains(t, string(b), s)
			}
			creds, err := RevealDirect(a.Id, c.ID)
			require.NoError(t, err)
			require.Equal(t, in.Connections[0].DirectSecrets, creds)
			other := User{AffCode: "testb", Username: "direct_other", Role: 1, Status: 1}
			require.NoError(t, db.Create(&other).Error)
			defer db.Where("id = ?", other.Id).Unscoped().Delete(&User{})
			_, err = RevealDirect(other.Id, c.ID)
			require.Error(t, err)
			require.Error(t, SaveDirect(other.Id, 10, DirectUpdate{Type: "direct", Connections: []DirectEdit{{DirectConnection: c}}}))
			in.Version = 1
			in.Connections = append(in.Connections, in.Connections[0])
			require.ErrorIs(t, SaveDirect(a.Id, 10, in), ErrDirectConflict)
			in.Connections = []DirectEdit{{DirectConnection: c}}
			in.Connections[0].BaseURL = "https://changed.example"
			require.Error(t, SaveDirect(a.Id, 10, in))
			in.Connections[0] = DirectEdit{DirectConnection: c}
			in.Connections[0].APIKey = "rotated-secret"
			in.Connections[0].Models[0].Assets = false
			require.NoError(t, SaveDirect(a.Id, 10, in))
			creds, err = RevealDirect(a.Id, c.ID)
			require.NoError(t, err)
			require.Empty(t, creds.SK)
			require.Equal(t, "rotated-secret", creds.APIKey)
			in.Version = 2
			in.Connections[0].ExpiresAt = time.Now().Unix() - 1
			require.NoError(t, SaveDirect(a.Id, 10, in))
			_, err = RevealDirect(a.Id, c.ID)
			require.Error(t, err)
			require.NoError(t, SaveDirect(a.Id, 10, DirectUpdate{Type: "normal", Version: 3}))
			cfg, err = DirectFor(a.Id, true)
			require.NoError(t, err)
			require.False(t, cfg.Connections[0].Enabled)
			require.NoError(t, db.First(&a, a.Id).Error)
			require.Equal(t, 910, a.Quota)
			in.Version = 4
			in.Connections[0].ExpiresAt = 0
			in.Connections[0].Models[0].Generate = false
			in.Connections[0].Models[0].Query = false
			require.ErrorIs(t, SaveDirect(a.Id, 10, in), ErrDirectInvalid)
			in.Connections[0].Models[0].Assets = true
			in.Connections[0].DirectSecrets = DirectSecrets{AK: "example-access", SK: "example-secret"}
			require.NoError(t, SaveDirect(a.Id, 10, in))
			creds, err = RevealDirect(a.Id, c.ID)
			require.NoError(t, err)
			require.Empty(t, creds.APIKey)
			require.NoError(t, db.First(&a, a.Id).Error)
			require.NoError(t, FillDirectCounts([]*User{&a}))
			require.Equal(t, 1, a.DirectModelCount)
		})
	}
}
