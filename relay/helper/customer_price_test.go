package helper

import (
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCustomerDiscountReplacesVideoBaseline(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	u := model.UserBase{DiscountBps: 9000}
	u.WriteContext(c)
	info := &relaycommon.RelayInfo{UsingGroup: "default", UserGroup: "default", OriginModelName: "doubao-seedance-2.0"}
	ratio := HandleGroupRatio(c, info)
	require.InDelta(t, 25.2, 28*0.95*ratio.GroupRatio, 1e-9)
	info.OriginModelName = "chat"
	require.InDelta(t, 0.9, HandleGroupRatio(c, info).GroupRatio, 1e-9)
}
