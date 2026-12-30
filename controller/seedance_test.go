package controller

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type seedanceTransport func(*http.Request) (*http.Response, error)

func (f seedanceTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSeedanceScopedQueue(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	old, transport := model.DB, http.DefaultTransport
	t.Cleanup(func() { model.DB = old; http.DefaultTransport = transport; conn, _ := db.DB(); conn.Close() })
	model.DB = db
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.Task{}))
	base := "https://example.com"
	ch := model.Channel{Id: 1, Key: "test", BaseURL: &base, Type: constant.ChannelTypeDoubaoVideo}
	require.NoError(t, db.Create(&ch).Error)
	task := model.Task{TaskID: "task-1", Status: model.TaskStatusQueued, Group: "pilot", UserId: 7, ChannelId: 1, Platform: "doubao", PrivateData: model.TaskPrivateData{UpstreamTaskID: "external", TokenId: 4}, Properties: model.Properties{OriginModelName: "doubao-seedance-2.0"}}
	require.NoError(t, db.Create(&task).Error)
	state := "running"
	deletions := 0
	deleteStatus := 405
	http.DefaultTransport = seedanceTransport(func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, base+"/api/v3/contents/generations/tasks/external", req.URL.String())
		if req.Method == "DELETE" {
			deletions++
			return &http.Response{StatusCode: deleteStatus, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"` + state + `"}`))}, nil
	})
	call := func(token int, handler gin.HandlerFunc) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/?page_size=1", nil)
		c.Set("id", 7)
		c.Set("group", "pilot")
		c.Set("token_id", token)
		c.Params = gin.Params{{Key: "task_id", Value: "task-1"}}
		handler(c)
		c.Writer.WriteHeaderNow()
		return w
	}
	assert.Contains(t, call(4, ListSeedance).Body.String(), "task-1")
	assert.NotContains(t, call(5, ListSeedance).Body.String(), "task-1")
	assert.Equal(t, 404, call(5, CancelSeedance).Code)
	assert.Equal(t, 409, call(4, CancelSeedance).Code)
	assert.Zero(t, deletions)
	state = "queued"
	assert.Contains(t, call(4, CancelSeedance).Body.String(), "CancellationUnavailable")
	deleteStatus = 200
	assert.Equal(t, 202, call(4, CancelSeedance).Code)
	assert.Contains(t, call(4, ListSeedance).Body.String(), "queued")
	deleteStatus = 204
	assert.Equal(t, 200, call(4, CancelSeedance).Code)
	assert.Equal(t, 409, call(4, CancelSeedance).Code)
	assert.Equal(t, 3, deletions)
	assert.Contains(t, call(4, ListSeedance).Body.String(), "cancelled")
}
