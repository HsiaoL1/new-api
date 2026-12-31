package controller

import (
	"context"
	"gorm.io/gorm"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func seedanceVisible(c *gin.Context, t *model.Task) bool {
	name := t.Properties.OriginModelName
	if c.GetBool("token_model_limit_enabled") {
		v, _ := c.Get("token_model_limit")
		limits, _ := v.(map[string]bool)
		if !limits[name] {
			return false
		}
	}
	return t.Platform == "doubao" && strings.HasPrefix(name, "doubao-seedance-2.") && t.PrivateData.TokenId == c.GetInt("token_id") && t.UserId == c.GetInt("id") && model.Policy(c).TaskGroupAllowed(c.GetString("group"), t.Group)
}
func ListSeedance(c *gin.Context) {
	page, e := strconv.Atoi(c.DefaultQuery("page_num", "1"))
	size, f := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if e != nil || f != nil || page < 1 || page > 1000000 || size < 1 || size > 100 {
		c.Status(400)
		return
	}
	ids := c.QueryArray("filter.task_ids")
	if len(ids) > 100 {
		c.Status(400)
		return
	}
	query := model.DB.WithContext(c.Request.Context()).Where("user_id=? AND platform=?", c.GetInt("id"), "doubao")
	if len(ids) > 0 {
		query = query.Where("task_id IN ?", ids)
	}
	total := 0
	items := make([]map[string]any, 0, size)
	var cursor int64
	for {
		var rows []model.Task
		q := query.Session(&gorm.Session{})
		if cursor != 0 {
			q = q.Where("id < ?", cursor)
		}
		if err := q.Order("id DESC").Limit(100).Find(&rows).Error; err != nil {
			c.Status(500)
			return
		}
		for i := range rows {
			row := &rows[i]
			cursor = row.ID
			if !seedanceVisible(c, row) {
				continue
			}
			v := service.SeedanceView(row)
			if m := c.Query("filter.model"); m != "" && m != v["model"] {
				continue
			}
			if s := c.Query("filter.status"); s != "" && s != v["status"] && !(s == "pending" && v["status"] == "queued") {
				continue
			}
			if tier := c.Query("filter.service_tier"); tier != "" && tier != v["service_tier"] {
				continue
			}
			if total >= (page-1)*size && len(items) < size {
				items = append(items, v)
			}
			total++
		}
		if len(rows) < 100 {
			break
		}
	}
	c.JSON(200, gin.H{"total": total, "items": items, "page_num": page, "page_size": size})
}

var safeTaskID = regexp.MustCompile("^[A-Za-z0-9_-]{1,191}$")

func CancelSeedance(c *gin.Context) {
	task, ok, e := model.GetByTaskId(c.GetInt("id"), c.Param("task_id"))
	if e != nil {
		c.Status(500)
		return
	}
	if !ok || !seedanceVisible(c, task) {
		c.Status(404)
		return
	}
	if !slices.Contains([]model.TaskStatus{model.TaskStatusNotStart, model.TaskStatusSubmitted, model.TaskStatusQueued}, task.Status) {
		c.Status(409)
		return
	}
	ch, e := model.GetChannelById(task.ChannelId, true)
	if e != nil || ch.Type != constant.ChannelTypeDoubaoVideo || ch.ChannelInfo.IsMultiKey || !safeTaskID.MatchString(task.PrivateData.UpstreamTaskID) {
		c.Status(409)
		return
	}
	target := strings.TrimRight(ch.GetBaseURL(), "/") + "/api/v3/contents/generations/tasks/" + url.PathEscape(task.PrivateData.UpstreamTaskID)
	if !strings.HasPrefix(target, "https://") {
		c.Status(409)
		return
	}
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	send := func(method string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(c.Request.Context(), method, target, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+ch.Key)
		return client.Do(req)
	}
	// A completed resource must never be deleted as a side effect of cancelling.
	current, err := send("GET")
	if err != nil {
		c.Status(502)
		return
	}
	var remote struct {
		Status string `json:"status"`
	}
	err = common.DecodeJson(io.LimitReader(current.Body, 1<<20), &remote)
	current.Body.Close()
	if err != nil || current.StatusCode != 200 {
		c.Status(502)
		return
	}
	if remote.Status != "queued" && remote.Status != "pending" {
		c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": "TaskNotQueued"}})
		return
	}
	resp, err := send("DELETE")
	if err != nil {
		c.Status(502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 202 {
		c.Status(202)
		return
	}
	if resp.StatusCode != 204 && resp.StatusCode != 200 {
		code := "CancellationRejected"
		if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented || resp.StatusCode == http.StatusNotFound {
			code = "CancellationUnavailable"
		}
		c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": code}})
		return
	}
	// An acknowledgement alone is not evidence of a cancelled task.
	if resp.StatusCode == 200 {
		var result struct {
			Status string `json:"status"`
		}
		if common.DecodeJson(io.LimitReader(resp.Body, 1<<20), &result) != nil || (result.Status != "cancelled" && result.Status != "canceled") {
			c.Status(http.StatusAccepted)
			return
		}
	}
	from := task.Status
	task.Status = model.TaskStatusFailure
	task.FinishTime = time.Now().Unix()
	task.Progress = "100%"
	task.FailReason = "cancelled"
	task.SetData(map[string]string{"status": "cancelled"})
	won, err := task.UpdateWithStatus(from)
	if err != nil || !won {
		c.Status(409)
		return
	}
	if !service.RefundTaskQuota(context.WithoutCancel(c.Request.Context()), task, "cancelled") {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "CancellationRefundPending"}})
		return
	}
	c.JSON(200, service.SeedanceView(task))
}
