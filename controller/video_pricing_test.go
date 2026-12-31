package controller

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVideoPriceIsolation(t *testing.T) {
	rows := []model.Pricing{
		{ModelName: "doubao-seedance-2.0", EnableGroup: []string{model.VideoA, model.VideoB}},
		{ModelName: "doubao-seedance-2.6", EnableGroup: []string{model.VideoB}},
	}
	for _, line := range []string{model.VideoA, model.VideoB, ""} {
		groups := map[string]string{model.VideoA: "A", model.VideoB: "B"}
		ratios := map[string]float64{model.VideoA: 1, model.VideoB: 1}
		p := model.RelayPolicy{VideoLine: line, DiscountBps: 9000}
		got := customerPricing(filterPricingByUsableGroups(rows, groups), groups, ratios, p)
		if line == model.VideoA {
			require.Len(t, got, 1)
		} else {
			require.Len(t, got, 2)
		}
		require.Equal(t, []string{"Hezta"}, got[0].EnableGroup)
		require.Len(t, ratios, 1)
		require.InDelta(t, 0.9, ratios["Hezta"]*0.95, 1e-9)
		require.Len(t, rows[0].EnableGroup, 2)
	}
}

func TestAdminSwitchKeepsAccountAndRates(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.AuditLog{}))
	u := model.User{Id: 241, Username: "routing-user", Role: common.RoleCommonUser, Group: "default", Status: common.UserStatusEnabled, Password: "not-used"}
	require.NoError(t, db.Create(&u).Error)
	require.NoError(t, db.Create(&[]model.Ability{
		{Group: model.VideoA, Model: "doubao-seedance-2.0", ChannelId: 1, Enabled: true},
		{Group: model.VideoB, Model: "doubao-seedance-2.6", ChannelId: 2, Enabled: true},
		{Group: "default", Model: "chat", ChannelId: 3, Enabled: true},
	}).Error)
	for _, line := range []string{model.VideoA, model.VideoB} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Set("role", common.RoleAdminUser)
		c.Set("id", 1)
		c.Request = httptest.NewRequest("PUT", "/api/user/", strings.NewReader(`{"id":241,"username":"routing-user","group":"default","relay_policy":{"video_line":"`+line+`","discount_bps":9200}}`))
		UpdateUser(c)
		require.Contains(t, rec.Body.String(), `"success":true`)
		cache, err := model.GetUserCache(u.Id)
		require.NoError(t, err)
		cache.WriteContext(c)
		p := model.Policy(c)
		require.Equal(t, line, p.VideoLine)
		require.Equal(t, 9200, p.DiscountBps)
		require.Empty(t, p.ForGroup(model.TextPilot).VideoLine)
		require.Equal(t, line, service.ApplyVideoRoute(c, "doubao-seedance-2.0"))
		expected := "doubao-seedance-2.0"
		if line == model.VideoB {
			expected = "doubao-seedance-2.6"
		}
		require.ElementsMatch(t, []string{"chat", expected}, service.AccountModels([]string{"default", model.VideoB}, p.VideoLine))
	}
}
