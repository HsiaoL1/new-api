package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func AdminDirect(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	role := c.GetInt("role")
	if err != nil || id <= 0 || role < common.RoleAdminUser {
		writeAccountStatusError(c, 403, "Access denied")
		return
	}
	user, err := model.GetUserById(id, false)
	if err != nil || !canManageTargetRole(role, user.Role) {
		writeAccountStatusError(c, 403, "Access denied")
		return
	}
	if c.Request.Method == http.MethodGet {
		config, err := model.DirectFor(id, true)
		if err != nil {
			writeAccountStatusError(c, 500, "Please try again later.")
			return
		}
		common.ApiSuccess(c, config)
		return
	}
	var in model.DirectUpdate
	if common.DecodeJson(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20), &in) != nil || in.Type == "direct" && in.Connections == nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	proof := requireAdminUserProof(c, service.VerificationScopeDirectWrite, service.AdminUserContext{UserID: id})
	if proof == nil {
		return
	}
	err = model.SaveDirect(id, role, in)
	switch {
	case errors.Is(err, model.ErrDirectConflict):
		writeAccountStatusError(c, 409, "Duplicate model or configuration changed. Refresh and retry.")
	case errors.Is(err, model.ErrDirectInvalid):
		writeAccountStatusError(c, 400, "Check models, HTTPS endpoints and credentials. Replace credentials when changing endpoints.")
	case errors.Is(err, model.ErrDirectKey):
		writeAccountStatusError(c, 503, "Direct credential encryption unavailable")
	case err != nil:
		writeAccountStatusError(c, 500, "Please try again later.")
	default:
		recordManageAuditFor(c, id, "user.direct_update", map[string]any{
			"customer_type": in.Type, "version": in.Version + 1,
			"connections": len(in.Connections), "verification_method": proof.Method,
			"upstream_revoked": in.UpstreamRevoked,
		})
		common.ApiSuccess(c, true)
	}
}

func MyDirect(c *gin.Context) {
	config, err := model.DirectFor(c.GetInt("id"), false)
	if err != nil {
		writeAccountStatusError(c, 500, "Please try again later.")
		return
	}
	common.ApiSuccess(c, config)
}

func RevealDirect(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	uid := c.GetInt("id")
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	audit := map[string]any{"connection_id": id, "success": false}
	defer recordUserSecurityAudit(c, uid, "user.direct_read", audit)
	proof := requireAdminUserProof(c, service.VerificationScopeDirectRead, service.DirectReadContext{ConnectionID: id})
	if proof == nil {
		return
	}
	keys, err := model.RevealDirect(uid, id)
	if err != nil {
		writeAccountStatusError(c, 403, "Access denied")
		return
	}
	audit["success"] = true
	audit["verification_method"] = proof.Method
	common.ApiSuccess(c, keys)
}

func DirectDocs(c *gin.Context) {
	config, err := model.DirectFor(c.GetInt("id"), false)
	if err != nil {
		writeAccountStatusError(c, 500, "Please try again later.")
		return
	}
	for _, conn := range config.Connections {
		for _, m := range conn.Models {
			if m.Code == c.Param("modelCode") {
				common.ApiSuccess(c, gin.H{"version": config.Version, "sections": directSections(conn, m, c.Query("lang") == "en")})
				return
			}
		}
	}
	writeAccountStatusError(c, 404, "Access denied")
}

type directSection struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Code  string `json:"code,omitempty"`
}

func directSections(conn model.DirectConnection, m model.DirectModel, en bool) []directSection {
	tr := func(zh, english string) string {
		if en {
			return english
		}
		return zh
	}
	auth := ` -H "Authorization: Bearer $DIRECT_API_KEY"`
	post := func(path, body string) string {
		return "curl '" + conn.BaseURL + path + "' \\\n " + auth + " \\\n  -H 'Content-Type: application/json' \\\n  -d '" + body + "'"
	}
	sections := []directSection{{"Base URL", tr("从「API 密钥 → 直连凭据」获取本组密钥，在服务端设置环境变量 DIRECT_API_KEY。", "Get this connection’s key under API Keys → Direct credentials. Set DIRECT_API_KEY on your server."), conn.BaseURL}}
	if conn.Template == "seedance" && !m.Generate && !m.Query {
		sections = nil
	}
	switch conn.Template {
	case "chat":
		sections = append(sections, directSection{tr("发送对话请求", "Send a chat request"), tr("将 model 设置为下方模型 ID。从响应的 choices[0].message.content 读取回复。", "Use the model ID below. Read choices[0].message.content from the response."), post("/chat/completions", `{"model":"`+m.Model+`","messages":[{"role":"user","content":"Hello"}]}`)})
	case "seedance":
		path := "/contents/generations/tasks"
		if m.Generate {
			sections = append(sections, directSection{tr("创建视频任务", "Create a video task"), tr("提交文本提示，保存响应中的 id。", "Submit a prompt and save the returned id."), post(path, `{"model":"`+m.Model+`","content":[{"type":"text","text":"A red kite in a blue sky"}]}`)})
		}
		if m.Query {
			sections = append(sections,
				directSection{tr("查询任务", "Check task status"), tr("将返回的 id 设为 TASK_ID，间隔轮询 status。成功后读取 content.video_url；失败时查看 error。", "Set TASK_ID to the returned id and poll status at intervals. Read content.video_url on success or error on failure."), `curl "` + conn.BaseURL + path + `/$TASK_ID"` + auth})
		}
		if m.Assets {
			sections = append(sections, directSection{tr("素材管理", "Asset management"), tr("设置 ASSET_URL、DIRECT_AK 和 DIRECT_SK，使用专属 AK/SK 签名。如果开通时指定了环境，再设置 ASSET_ENV。素材引用格式为 asset://素材ID。", "Set ASSET_URL, DIRECT_AK and DIRECT_SK. Set ASSET_ENV only if an environment was assigned. Reference assets as asset://ID."), conn.AssetURL + "\nPOST /api/openapi-maas/exp/aicc/v2/asset-group/query\nPOST /api/openapi-maas/exp/aicc/v2/asset/query\nGET  /api/openapi-maas/exp/aicc/v2/asset/{id}"},
				directSection{tr("素材请求签名", "Signing asset requests"), tr("以素材组查询为例。每次生成新的随机串和时间戳，签名包含实际路径及全部查询参数，不包含请求体。", "Example group query. Use a fresh nonce and timestamp. Sign the actual path and query parameters, excluding the body."), assetExample})
			if m.AssetWrite {
				sections = append(sections, directSection{tr("添加素材", "Create an asset"), tr("使用已授权素材组的 ID 和可访问的素材地址。将签名示例的路径和请求体替换为下列值，再生成签名。", "Use an authorized group ID and accessible URL. Replace the signing example’s path and body before signing."), `POST /api/openapi-maas/exp/aicc/v2/asset
{"groupId":"GROUP_ID","assetName":"sample","assetUrl":"https://example.org/photo.jpg","assetType":"ASSET_TYPE"}`})
			}
		}
	}
	return append(sections, directSection{tr("请求失败时", "Troubleshooting"), tr("401 请检查密钥与地址是否属于同一组。403 请核对授权范围。404 请检查请求路径与模型或任务 ID。429 请延长重试间隔。", "401 — check the key and endpoint. 403 — check permissions. 404 — verify the path and model or task ID. 429 — back off before retrying."), ""})
}

const assetExample = `import datetime, hashlib, hmac, os, secrets, requests
from urllib.parse import quote, urlencode

path = "/api/openapi-maas/exp/aicc/v2/asset-group/query"
now = datetime.datetime.now(datetime.timezone(datetime.timedelta(hours=8)))
params = {
    "AccessKey": os.environ["DIRECT_AK"],
    "SignatureMethod": "HmacSHA1",
    "SignatureVersion": "V2.0",
    "SignatureNonce": secrets.token_hex(16),
    "Timestamp": now.strftime("%Y-%m-%dT%H:%M:%SZ")
}
if os.getenv("ASSET_ENV"):
    params["env"] = os.environ["ASSET_ENV"]
query = urlencode(sorted(params.items()), quote_via=quote)
message = "POST\n" + quote(path, safe="") + "\n" + hashlib.sha256(query.encode()).hexdigest()
key = ("BC_SIGNATURE&" + os.environ["DIRECT_SK"]).encode()
signature = hmac.new(key, message.encode(), hashlib.sha1).hexdigest()
url = os.environ["ASSET_URL"].rstrip("/") + path
res = requests.post(url + "?" + query + "&Signature=" + signature,
                    json={"pageNo": 1, "pageSize": 10}, timeout=30)
print(res.status_code)`
