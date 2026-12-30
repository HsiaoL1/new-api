package service

import (
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSeedanceView(t *testing.T) {
	task := model.Task{TaskID: "task-demo", Status: model.TaskStatusSuccess}
	task.SetData(map[string]any{"billing": 42, "platform_task_id": "upstream", "content": map[string]string{"video_url": "https://example.com/test", "secret": "private"}})
	row := SeedanceView(&task)
	assert.Equal(t, "task-demo", row["id"])
	assert.NotContains(t, row, "billing")
	assert.NotContains(t, row, "platform_task_id")
	assert.Equal(t, map[string]any{"video_url": "https://example.com/test"}, row["content"])
	task.Status = model.TaskStatusFailure
	assert.NotContains(t, SeedanceView(&task), "content")
}
func TestSeedanceHookValidation(t *testing.T) {
	for _, s := range []string{"http://example.com", "https://127.0.0.1", "https://[::1]", "https://192.168.0.1", "https://user@127.0.0.1", "https://8.8.8.8:8000"} {
		assert.False(t, ValidSeedanceHook(s), s)
	}
}
