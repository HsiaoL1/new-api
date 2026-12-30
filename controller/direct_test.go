package controller

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDirectProofAndDocs(t *testing.T) {
	user, identity := setupSecurityEnrollmentTest(t)
	t.Setenv("DIRECT_CREDENTIAL_KEY", strings.Repeat("D", 32))
	require.NoError(t, model.DB.AutoMigrate(&model.DirectConnection{}, &model.DirectModel{}))
	cfg := model.DirectUpdate{Type: "direct", Connections: []model.DirectEdit{{
		DirectConnection: model.DirectConnection{Enabled: true, Name: "Video", Template: "seedance", BaseURL: "https://example.org/api/v3", AssetURL: "https://assets.example.org",
			Models: []model.DirectModel{{Code: "video-2.6", Model: "ep-video", Generate: true}, {Code: "video-2.0", Model: "ep-other", Query: true, Assets: true}}},
		DirectSecrets: model.DirectSecrets{APIKey: "direct-private-key", AK: "private-access-id", SK: "private-secret-key"},
	}}}
	require.NoError(t, model.SaveDirect(user.Id, common.RoleAdminUser, cfg))
	out, err := model.DirectFor(user.Id, false)
	require.NoError(t, err)
	id := out.Connections[0].ID
	doc := func(code string, status int) string {
		res := securityEnrollmentRequest("GET", "/api/user/self/direct-docs/"+code+"?lang=en", "", "", identity, func(c *gin.Context) {
			c.Params = gin.Params{{Key: "modelCode", Value: code}}
			DirectDocs(c)
		})
		require.Equal(t, status, res.Code)
		for _, key := range []string{"direct-private-key", "private-access-id", "private-secret-key"} {
			require.NotContains(t, res.Body.String(), key)
		}
		return res.Body.String()
	}
	doc("video", 404)
	first := doc("video-2.6", 200)
	require.Contains(t, first, "ep-video")
	require.NotContains(t, first, "DIRECT_SK")
	require.NotContains(t, first, "TASK_ID")
	second := doc("video-2.0", 200)
	require.Contains(t, second, "DIRECT_SK")
	require.Contains(t, second, "TASK_ID")
	require.NotContains(t, second, "Create an asset")
	require.NotContains(t, second, "ep-video")
	proof := func(target int) string {
		return issueSecurityEnrollmentProof(t, identity, service.VerificationOperation{Scope: service.VerificationScopeDirectRead, Context: []byte(fmt.Sprintf(`{"connection_id":%d}`, target))}, "password")
	}
	read := func(token string, status int) string {
		r := securityEnrollmentRequest("POST", "/api/user/self/direct-connections/"+strconv.Itoa(id)+"/reveal", "{}", token, identity, withAccessTokenID(RevealDirect, id))
		require.Equal(t, status, r.Code)
		return r.Body.String()
	}
	read("", 403)
	read(proof(id+1), 403)
	token := proof(id)
	require.Contains(t, read(token, 200), "direct-private-key")
	read(token, 403)
	require.NoError(t, model.SaveDirect(user.Id, common.RoleAdminUser, model.DirectUpdate{Type: "normal", Version: 1}))
	doc("video-2.6", 404)
	read(proof(id), 403)
}
