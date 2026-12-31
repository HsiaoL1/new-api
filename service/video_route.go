package service

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

// Resolve the video route before plugin preselection AND normal distribution.
// Retries must use the same group as the first attempt.
func ApplyVideoRoute(c *gin.Context, name string) string {
	g := common.GetContextKeyString(c, constant.ContextKeyUsingGroup)
	if p := model.Policy(c); p.VideoLine != "" && model.IsSeedance(name) {
		g = p.VideoLine
		common.SetContextKey(c, constant.ContextKeyUsingGroup, g)
		common.SetContextKey(c, constant.ContextKeyTokenGroup, g)
		common.SetContextKey(c, constant.ContextKeyTokenCrossGroupRetry, false)
	}
	return g
}

func AccountModels(groups []string, line string) []string {
	if !model.IsVideoLine(line) {
		return GetGroupsEnabledModels(groups)
	}
	selected := make([]string, 0, len(groups))
	for _, g := range groups {
		if !model.IsVideoLine(g) {
			selected = append(selected, g)
		}
	}
	names := []string{}
	for _, n := range GetGroupsEnabledModels(selected) {
		if !model.IsSeedance(n) {
			names = append(names, n)
		}
	}
	for _, n := range GetGroupsEnabledModels([]string{line}) {
		if model.IsSeedance(n) {
			names = append(names, n)
		}
	}
	return names
}
