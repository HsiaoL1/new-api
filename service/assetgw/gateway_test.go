package assetgw

import (
	"context"
	"github.com/QuantumNous/new-api/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"testing"
)

func TestAssetIsolation(t *testing.T) {
	old, conf := model.DB, cfg
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	t.Cleanup(func() { model.DB = old; cfg = conf; sql, _ := db.DB(); sql.Close() })
	model.DB = db
	require.NoError(t, db.AutoMigrate(&AssetOwner{}))
	a := route{AICCAccount{ID: 3}, []int{1, 2}}
	cfg.Routes = map[string]route{"a": a, "b": {AICCAccount{ID: 4}, []int{3}}}
	ctx := context.Background()
	require.NoError(t, a.Record(ctx, 1, ownAsset, "asset-1", 3))
	require.Error(t, a.Record(ctx, 2, ownAsset, "asset-1", 3))
	payload := []byte(`{"content":[{"image_url":{"url":"asset://asset-1"}}]}`)
	assert.NoError(t, CheckReferences(ctx, 1, 2, "a", payload))
	assert.Error(t, CheckReferences(ctx, 2, 2, "a", payload))
	assert.Error(t, CheckReferences(ctx, 1, 3, "b", payload))
	assert.Error(t, CheckReferences(ctx, 1, 3, "a", payload))
	require.NoError(t, a.Delete(ctx, 1, ownAsset, "asset-1"))
	assert.Error(t, CheckReferences(ctx, 1, 1, "a", payload))
}
