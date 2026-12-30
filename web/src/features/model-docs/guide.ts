/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import {
  House,
  Building,
  Book,
  BadgeDollarSign,
  Wallet,
  List,
  KeyRound,
  Link2,
  Image,
  Clapperboard,
  MessagesSquare,
  AudioLines,
  Scale,
  Plug,
  CircleHelp,
  ChartNoAxesColumn,
  ScanEye,
  FileCode,
  Palette,
  Receipt,
  type LucideIcon,
} from 'lucide-react'

import { seedance } from '../pricing/seedance'
import { docsTranslator } from './translations'

export type Section = {
  title: string
  body: string
  code?: string
  href?: string
  label?: string
}
export type Article = {
  id: string
  label: string
  icon: LucideIcon
  group: string
  tab: string
  title: string
  summary: string
  sections: Section[]
}
export function getGuide(
  english: boolean,
  base: string,
  pilot = false,
  textModels: string[] = []
) {
  const t = docsTranslator(english)
  const site = base.slice(0, -3)
  const request = (path: string, payload?: object) =>
    [
      `curl "${site}${path}"`,
      '-H "Authorization: Bearer $SDREEL_API_KEY"',
      ...(payload
        ? [
            "-H 'Content-Type: application/json'",
            `-d '${JSON.stringify(payload, null, 2)}'`,
          ]
        : []),
    ].join(' \\\n  ')
  const model = 'YOUR_MODEL_ID'
  const messages = [{ role: 'user', content: 'Hello, SDReel!' }]
  const chat = request('/v1/chat/completions', { model, messages })
  const keys = {
    title: t('Create an API key'),
    body: t(
      'Create a key in the console. Save it as SDREEL_API_KEY on the server. Never put it in a browser bundle or commit it.'
    ),
    href: '/keys',
    label: t('Manage keys'),
  }
  const models = {
    title: t('List available models'),
    body: t(
      'Copy an id from data for a model that supports the endpoint. Replace YOUR_MODEL_ID in each example.'
    ),
    code: request('/v1/models'),
    href: '/pricing',
    label: t('Model catalog'),
  }
  const send = {
    title: t('Send your first request'),
    body: t(
      'Use a chat model in this shell command. Read choices[0].message.content for the reply and usage for token counts.'
    ),
    code: chat,
  }
  const cost = {
    title: t('Pricing and billing'),
    body: t(
      'Look up the model and key group. Check input, output and cache rates for metered usage or the unit price for per-request billing.'
    ),
    href: '/pricing',
    label: t('View pricing'),
  }
  const logs = {
    title: t('Check usage logs'),
    body: t(
      'Filter logs by time, model or key. Check billed usage and confirm whether a timed-out task was created before retrying.'
    ),
    href: '/usage-logs',
    label: t('Usage logs'),
  }
  const sdk = {
    title: t('OpenAI SDK'),
    body: t(
      'Install the openai package in Python. Set base_url to the address below with exactly one /v1 suffix.'
    ),
    code: `import os
from openai import OpenAI

client = OpenAI(
    base_url="${base}",
    api_key=os.environ["SDREEL_API_KEY"],
)
result = client.chat.completions.create(
    model="YOUR_MODEL_ID",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(result.choices[0].message.content)`,
  }
  const fail = [
    {
      title: t('Why 401 or 403?'),
      body: t(
        'Check the Bearer prefix, space and full key. Verify expiry, IP allowlist, quota and model limits.'
      ),
    },
    {
      title: t('Why is the model missing?'),
      body: t(
        'Use GET /v1/models with this key. Verify case, group and endpoint support. A display name may differ from the API ID.'
      ),
    },
    {
      title: t('How do I handle timeouts and 429?'),
      body: t(
        'Reduce concurrency and honor Retry-After. Poll the existing ID for submitted generation tasks.'
      ),
    },
    {
      title: t('Which API address should I use?'),
      body: t(
        'Use this base URL for OpenAI clients. Append the endpoint path for raw HTTP requests.'
      ),
      code: base,
    },
  ]
  const articles: Article[] = []
  let group = t('Getting started')
  function add(
    id: string,
    label: string,
    icon: LucideIcon,
    summary: string,
    sections: Section[],
    tab = 'home',
    title = label
  ) {
    articles.push({ id, label, icon, summary, sections, group, tab, title })
    return sections
  }
  add(
    'home',
    t('Home'),
    House,
    t(
      'Get started with SDReel. Create a key, select a model, send your first request and explore text, image and video pricing.'
    ),
    [
      {
        title: t('Why SDReel'),
        body: t(
          'Use one service for multiple model types, keys and logs. Keep existing OpenAI calls and update the base URL, key and model ID.'
        ),
      },
      cost,
      keys,
      models,
      send,
      {
        title: t('Popular guides'),
        body: t(
          'Explore image generation and asynchronous video jobs in the sidebar.'
        ),
        href: '/docs?topic=image',
        label: t('Generate images'),
      },
      {
        title: t('Use these docs with a coding assistant'),
        body: t(
          'Copy this page as Markdown from the menu above. Share variable names only, never credentials or private request logs.'
        ),
      },
      sdk,
      logs,
      ...fail,
    ],
    'home',
    t('SDReel API documentation and examples')
  )
  add(
    'platform',
    t('Platform'),
    Building,
    t('Endpoints, authentication and access.'),
    [fail[3], keys, models]
  )
  add(
    'api',
    t('API reference'),
    Book,
    t('List models, call the chat endpoint and read the response.'),
    [keys, models, send, sdk, ...fail],
    'api'
  )
  add(
    'pricing',
    cost.title,
    BadgeDollarSign,
    t('Prices depend on your group, model and billing method.'),
    [
      cost,
      {
        title: t('Estimate cost'),
        body: t(
          'For per-million rates, multiply input and output counts by their respective rates, sum and divide by one million. Check separate cache, tool and media charges.'
        ),
      },
      logs,
    ],
    'pricing'
  )
  add(
    'balance',
    t('Quota API'),
    Wallet,
    t('Inspect the current API key’s quota.'),
    [
      {
        title: 'GET /api/usage/token/',
        body: t(
          'Read data.total_available and data.total_used. unlimited_quota applies to the key. Quota units are not cash balances.'
        ),
        code: request('/api/usage/token/'),
      },
      cost,
    ]
  )
  add(
    'logs',
    t('Logs API'),
    List,
    t('Retrieve request records for this key.'),
    [
      {
        title: 'GET /api/log/token',
        body: t(
          'Authenticate with the model key. Process records server-side to protect private data.'
        ),
        code: request('/api/log/token'),
      },
      logs,
    ]
  )
  add(
    'keys',
    t('Token management API'),
    KeyRound,
    t('Isolate projects and rotate credentials.'),
    [
      keys,
      {
        title: 'GET /api/token/',
        body: t(
          'Requires console authentication, not a model key. Manage groups and expiry from the keys page. Verify a replacement before revoking the old key.'
        ),
      },
      logs,
    ]
  )
  add('links', t('Resources'), Link2, t('Console shortcuts.'), [
    keys,
    models,
    cost,
    logs,
  ])
  group = t('Image generation and editing')
  add(
    'charges',
    t('Charges and retries'),
    Receipt,
    t('Review failed and duplicate requests.'),
    [logs, cost, fail[2]]
  )
  add(
    'status',
    t('Model availability'),
    ChartNoAxesColumn,
    t(
      'The public catalog shows configured models, not uptime. Verify access using your key.'
    ),
    [models, fail[1]]
  )
  const image = {
    title: 'POST /v1/images/generations',
    body: t(
      'Use an image model. Read data[0].url or data[0].b64_json. Save temporary results promptly.'
    ),
    code: request('/v1/images/generations', {
      model,
      prompt: 'A lighthouse at dawn',
      n: 1,
    }),
  }
  add(
    'image',
    t('Image generation'),
    Image,
    image.body,
    [models, image, logs],
    'api'
  )
  add(
    'edits',
    t('Image editing'),
    Palette,
    t('Upload an image and prompt as multipart/form-data.'),
    [
      {
        title: 'POST /v1/images/edits',
        body: t(
          'Choose an edit model and replace input.png. Let curl set the multipart boundary.'
        ),
        code: `curl "${base}/images/edits" -H "Authorization: Bearer $SDREEL_API_KEY" -F model=YOUR_MODEL_ID -F image=@input.png -F "prompt=Add soft morning light"`,
      },
      logs,
    ],
    'api'
  )
  const example = t(
    'These IDs are examples. Check your key and group before using a model and substitute the configured ID.'
  )
  const geminiPath = '/v1beta/models/gemini-2.5-flash-image:generateContent'
  add(
    'nano-banana',
    'Nano Banana',
    Image,
    example,
    [
      models,
      {
        title: 'Gemini · generateContent',
        body: t(
          'Use the Gemini protocol. Inspect candidates[0].content.parts for inlineData and decode the image using its mimeType.'
        ),
        code: request(geminiPath, {
          contents: [
            {
              role: 'user',
              parts: [{ text: 'Draw an orange sailboat on a blue sea' }],
            },
          ],
          generationConfig: { responseModalities: ['TEXT', 'IMAGE'] },
        }),
      },
      logs,
    ],
    'api'
  )
  for (const [id, name, modelId, prompt] of [
    [
      'gpt-image',
      'GPT Image',
      'gpt-image-1',
      'A clean emerald product photograph on a white background',
    ],
    [
      'flux',
      'FLUX',
      'black-forest-labs/FLUX.1-schnell',
      'Cinematic forest path with morning mist',
    ],
    [
      'seedream',
      'Seedream',
      'doubao-seedream-4-0-250828',
      'Editorial poster with a white crane over a mountain lake',
    ],
  ]) {
    add(
      id,
      name,
      Image,
      example,
      [
        models,
        {
          ...image,
          code: request('/v1/images/generations', { model: modelId, prompt }),
        },
        cost,
        logs,
      ],
      'api'
    )
  }
  group = t('Video generation')
  add(
    'video',
    t('Video tasks'),
    Clapperboard,
    t(
      'For models supporting the /v1/videos protocol. Fields depend on the provider.'
    ),
    [
      {
        title: 'POST /v1/videos',
        body: t(
          'Save the task ID. Some models also require size, duration or an image.'
        ),
        code: request('/v1/videos', {
          model,
          prompt: 'Slow tracking shot over a green valley',
        }),
      },
      {
        title: 'GET /v1/videos/{id}',
        body: t(
          'Replace TASK_ID, poll every few seconds and retrieve the completed video using its URL or content endpoint.'
        ),
        code: request('/v1/videos/TASK_ID'),
      },
      fail[2],
    ],
    'api'
  )

  const path = '/api/v3/contents/generations/tasks'
  const lang = (zh: string, en: string) => (english ? en : zh)
  const section = (title: string, body: string, code?: string) => ({
    title,
    body,
    code,
  })
  const payload = {
    model: 'doubao-seedance-2.0',
    content: [{ type: 'text', text: 'A red kite in a blue sky' }],
    duration: 4,
    resolution: '480p',
    ratio: '16:9',
  }
  const quick = lang('快速开始', 'Quick start')
  const media = lang('首尾帧与多模态参考', 'Frames and multimodal references')
  const tasks = lang('任务状态与排错', 'Task status and troubleshooting')
  const assets = lang('素材管理与真人认证', 'Assets and identity verification')
  const rates = lang('规格与计费', 'Specifications and pricing')
  const link = (id: string) =>
    '/docs?topic=' + id + '&lang=' + (english ? 'en' : 'zh')
  group = 'Seedance 2.0 / 2.5 / 2.6'
  add(
    'seedance',
    quick,
    Clapperboard,
    pilot
      ? t(
          'Video pilot · Use a key for the intended group. The same model ID can resolve to a different route in another group.'
        )
      : lang(
          '从一段文字生成第一条视频。当前为内测，提交前先确认令牌可用的模型。',
          'Generate a short clip from text. Check your key for access during the beta.'
        ),
    [
      keys,
      {
        ...models,
        body: pilot
          ? t(
              'Use sd-pilot-a for group A or sd-pilot-b for group B. Pilot charges are for testing only. Use the same key to submit and poll.'
            )
          : lang(
              '在返回的 data 中找到模型 ID。列表为空时请先确认授权。',
              'Find the model ID in data. Check access if the list is empty.'
            ),
      },
      section(
        t('Choose a video model'),
        lang(
          '下列为目录规格。实际可用型号以当前令牌为准。2.6 从 720p 起，4K 需单独授权。',
          'These are catalog limits. Check your key for access. 2.6 starts at 720p. 4K requires separate approval.'
        ),
        seedance
          .map((m) => [m.id, m.time + ' s', m.sizes].join('  ·  '))
          .join('\n')
      ),
      section(
        'POST ' + path,
        t(
          'Use the site root without /v1. Save the returned id as TASK_ID. A new submission creates a separate task.'
        ),
        request(path, payload)
      ),
      section(
        'GET ' + path + '/{id}',
        t(
          'Use the same key. Poll every 10 seconds while queued or running. On success read content.video_url. On failure check error before retrying.'
        ),
        request(path + '/$TASK_ID')
      ),
      section(
        'Python 3',
        lang(
          '安装 requests。只提交一次，保存任务 ID，超时后可继续查询。',
          'Install requests. Keep the task ID to resume polling after a timeout.'
        ),
        `import os, time, requests
url = "${site}${path}"
headers = {"Authorization": "Bearer " + os.environ["SDREEL_API_KEY"]}
job = requests.post(url, headers=headers, json=${JSON.stringify(payload)}, timeout=30)
job.raise_for_status()
task = job.json()["id"]
print(task)
for _ in range(90):
    time.sleep(10)
    result = requests.get(url + "/" + task, headers=headers, timeout=30)
    result.raise_for_status()
    data = result.json()
    if data["status"] == "succeeded":
        print(data["content"]["video_url"])
        break
    if data["status"] in ("failed", "cancelled", "expired"):
        print(data.get("error", data["status"]))
        break`
      ),
      section(
        'Node.js 18+',
        lang(
          '使用 .mjs 文件和内置 fetch。请在服务端运行。',
          'Run this .mjs file server-side with built-in fetch.'
        ),
        `const url = "${site}${path}"
const headers = { Authorization: "Bearer " + process.env.SDREEL_API_KEY, "Content-Type": "application/json" }
async function call(path, init) {
  const res = await fetch(url + path, { headers, signal: AbortSignal.timeout(30000), ...init })
  if (!res.ok) throw Error(await res.text())
  return res.json()
}
const {id} = await call("", {method: "POST", body: JSON.stringify(${JSON.stringify(payload)})})
console.log(id)
for (let i=0; i<90; i++) {
  await new Promise(resolve=>setTimeout(resolve, 10000))
  const job = await call("/" + id)
  if (["succeeded","failed","cancelled","expired"].includes(job.status)) {
    console.log(job.content?.video_url ?? job.error ?? job.status)
    break
  }
}`
      ),
      {
        title: media,
        body: lang(
          '让同一场景从首帧过渡到尾帧，或加入图片、视频与声音参考。',
          'Guide a transition or add image, video and audio references.'
        ),
        href: link('seedance-media'),
        label: media,
      },
    ],
    'api',
    'Seedance · ' + quick
  )
  const ref = (kind: string, role: string, file: string) => ({
    type: kind,
    [kind]: { url: 'https://example.com/' + file },
    role,
  })
  const sample = (...refs: object[]) =>
    request(path, {
      ...payload,
      content: [
        { type: 'text', text: 'A wide shot of the coast at sunrise' },
        ...refs,
      ],
    })
  const first = ref('image_url', 'first_frame', 'start.jpg')
  add(
    'seedance-media',
    media,
    Image,
    lang(
      '将示例地址替换为有权使用、服务端可读取的 HTTPS 文件。组合能力因模型和授权而异。',
      'Replace placeholder URLs with accessible HTTPS files you may use. Support varies by model and key.'
    ),
    [
      section(
        lang('图生视频', 'Image to video'),
        lang(
          '用 first_frame 指定起始画面。',
          'Set the opening image with first_frame.'
        ),
        sample(first)
      ),
      section(
        lang('首尾帧过渡', 'Frame transition'),
        lang(
          '同时提供 first_frame 和 last_frame，提示词说明运动过程。',
          'Provide both frames and describe the motion.'
        ),
        sample(first, ref('image_url', 'last_frame', 'end.jpg'))
      ),
      section(
        lang('多模态参考', 'Multimodal references'),
        lang(
          '参考模式和首尾帧模式分开使用。音频请搭配图像或视频。视频输入会影响单价。',
          'Use references separately from frame controls. Pair audio with visuals. Video input changes pricing.'
        ),
        sample(
          ref('image_url', 'reference_image', 'scene.jpg'),
          ref('video_url', 'reference_video', 'motion.mp4'),
          ref('audio_url', 'reference_audio', 'sound.mp3')
        )
      ),
      section(
        lang('输出参数', 'Output parameters'),
        lang(
          'duration 为秒数，resolution 为清晰度，ratio 可选 16:9、9:16、1:1。generate_audio 控制配音，seed 固定随机种子但不保证完全复现。',
          'duration is in seconds. Use resolution and ratio (16:9, 9:16, 1:1). generate_audio controls audio. A fixed seed does not guarantee an identical result.'
        )
      ),
    ],
    'api'
  )
  add(
    'seedance-tasks',
    tasks,
    List,
    lang(
      '查询时使用创建任务的令牌。',
      'Poll with the same key used to submit.'
    ),
    [
      section(
        lang('排队与生成', 'Queue and generation'),
        lang(
          'pending、queued、running 时每 10 秒查询一次。网络中断后继续查原任务，重复提交可能再次计费。',
          'Poll pending, queued or running jobs every 10 seconds. Resume with the same ID to avoid another charge.'
        ),
        request(path + '/$TASK_ID')
      ),
      section(
        lang('下载结果', 'Download'),
        lang(
          'succeeded 后及时保存 content.video_url 指向的文件。链接可能过期。',
          'Save content.video_url promptly after success. Links may expire.'
        ),
        JSON.stringify(
          {
            id: 'TASK_ID',
            status: 'succeeded',
            content: { video_url: 'https://example.com/output.mp4' },
          },
          null,
          2
        )
      ),
      section(
        lang('失败处理', 'Failures'),
        lang(
          'failed 时查看 error。401 检查密钥，403 检查权限，429 降低频率。素材隐私错误请确认授权，不要反复提交。',
          'Inspect error on failure. Check credentials for 401 and access for 403. Back off on 429. Verify consent for privacy errors.'
        )
      ),
      section(
        lang('查询任务列表', 'List tasks'),
        lang(
          '仅返回当前令牌的任务。page_num 从 1 开始，每页最多 100 条。可选 filter.model、filter.status、filter.service_tier 和可重复的 filter.task_ids。',
          'Lists tasks for this key only. Pages start at 1 and hold up to 100 items. Filter by filter.model, filter.status, filter.service_tier or repeated filter.task_ids.'
        ),
        request(path + '?page_num=1&page_size=10&filter.status=succeeded')
      ),
      section(
        lang('取消排队任务', 'Cancel a queued job'),
        lang(
          '仅尝试取消尚未开始的任务。409 表示当前无法取消，202 表示等待确认，请继续查询。已完成的任务不会因此删除。',
          'Only pending jobs can be cancelled. A 409 means unavailable, 202 means pending confirmation. Continue polling. Completed results are retained.'
        ),
        request(path + '/$TASK_ID') + ' -X DELETE'
      ),
      section(
        lang('完成回调', 'Completion webhook'),
        lang(
          '创建时传 callback_url，使用公开 HTTPS 地址（443）。平台向该地址 POST 最终任务状态，以任务 id 去重。返回 2xx 确认，投递失败共尝试三次。回调仅作通知，业务处理前请用原令牌查询核对。',
          'Send a public HTTPS callback_url on port 443. We POST final status up to three times until a 2xx acknowledgement. Deduplicate by id and verify with the original key before acting.'
        ),
        request(path, {
          ...payload,
          callback_url: 'https://example.com/hooks/video',
        })
      ),
    ],
    'api'
  )
  add(
    'seedance-pricing',
    rates,
    BadgeDollarSign,
    lang(
      '区分参考视频输入和输出视频。',
      'Distinguish reference video input from generated output.'
    ),
    [
      {
        ...section(
          lang('参考基准价', 'Reference rates'),
          lang(
            '每百万 Token，人民币，480p / 720p。左列含视频输入，右列不含。仅提供图片属于右列。',
            'CNY per million tokens at 480p / 720p. With video input on the left, without on the right. Images alone count as no video.'
          ),
          seedance
            .map((m) => m.id + '   ¥' + m.video + ' / ¥' + m.other)
            .join('\n')
        ),
        href: '/pricing',
        label: t('Model catalog'),
      },
      section(
        lang('高清与 4K 基准价', 'HD and 4K rates'),
        lang(
          '仅限授权规格，单位和列顺序同上。',
          'Subject to access. Same units and column order as above.'
        ),
        '2.0   · 1080p  ¥31 / ¥51  ·  4K  ¥16 / ¥26\n2.5 / 2.6  · 1080p  ¥46 / ¥77  ·  4K  ¥19 / ¥31'
      ),
      section(
        lang('核对消费', 'Review charges'),
        lang(
          '测试组按实际计费 Token ÷ 1,000,000 × 基准价 × 95% 计算人民币金额，再按定价汇率换算站内额度。提交时预扣，完成后请在调用日志核对。',
          'Beta rate in CNY = billable tokens × reference rate × 95% / 1,000,000. The pricing exchange rate converts CNY to site credit. Check settled usage in the logs.'
        )
      ),
    ],
    'api'
  )
  group = lang('素材管理', 'Asset management')
  add(
    'seedance-assets',
    assets,
    ScanEye,
    lang(
      '测试组可管理新素材。签发凭证时请使用目标视频线路的令牌，素材不可跨线路使用。',
      'Pilot access only. Issue credentials with your video key. Assets cannot be shared across routes.'
    ),
    [
      section(
        lang('凭证与素材组', 'Credentials and groups'),
        lang(
          '视频 API Key 用于生成，素材 AK/SK 用于服务端签名。素材组与视频应属于同一账号和线路。',
          'Use an API key for video and signed server requests with asset credentials. Match the group to the account and route.'
        )
      ),
      section(
        lang('签发、查询和吊销', 'Issue, list and revoke'),
        lang(
          'SecretAccessKey 只在创建时返回。GET 列出当前令牌的凭证，DELETE 需指定要吊销的 AK。',
          'Save the secret at creation. GET lists credentials for this key. DELETE revokes the specified access key.'
        ),
        [
          request('/api/me/aicc-credentials', { name: 'video-test' }),
          request('/api/me/aicc-credentials'),
          request('/api/me/aicc-credentials/$ASSET_AK') + ' -X DELETE',
        ].join('\n\n')
      ),
      section(
        lang('V4 签名 · Go SDK', 'V4 signing · Go SDK'),
        lang(
          '使用 volcengine-go-sdk 的 universal 客户端。所有 Action 都向站点根路径发送签名 POST，服务 ark，区域 cn-beijing。',
          'Sign POST requests to the site root with the volcengine-go-sdk universal client. Use service ark and region cn-beijing.'
        ),
        `cfg := volcengine.NewConfig().
  WithCredentials(credentials.NewStaticCredentials(os.Getenv("ASSET_AK"), os.Getenv("ASSET_SK"), "")).
  WithRegion("cn-beijing").WithEndpoint("${site}")
sess, err := session.NewSession(cfg)
if err != nil { panic(err) }
client := universal.New(sess)
result, err := client.DoCall(universal.RequestUniversal{
  ServiceName:"ark", Action:"CreateAssetGroup", Version:"2024-01-01",
  HttpMethod:universal.POST, ContentType:universal.ApplicationJSON,
}, &map[string]any{"GroupType":"AIGC","Name":"demo"})`
      ),
      section(
        lang('素材组与素材操作', 'Group and asset actions'),
        lang(
          '保存创建结果中的 Id。以下是每个 Action 对应的请求体示例。先删素材再删组。',
          'Keep the returned Id. Example action bodies follow. Delete assets before their group.'
        ),
        `CreateAssetGroup  {"Name":"demo","GroupType":"AIGC"}
ListAssetGroups   {"PageNumber":1,"PageSize":10}
GetAssetGroup     {"Id":"GROUP_ID"}
UpdateAssetGroup  {"Id":"GROUP_ID","Name":"studio"}
CreateAsset       {"GroupId":"GROUP_ID","Name":"scene","AssetType":"Image","URL":"https://example.com/scene.jpg"}
ListAssets        {"Filter":{"GroupIds":["GROUP_ID"]},"PageNumber":1,"PageSize":10}
GetAsset          {"Id":"ASSET_ID"}
UpdateAsset       {"Id":"ASSET_ID","Name":"scene-2"}
DeleteAsset       {"Id":"ASSET_ID"}
DeleteAssetGroup  {"Id":"GROUP_ID"}`
      ),
      section(
        lang('真人认证', 'Identity verification'),
        lang(
          '仅限已开通的账号。CreateVisualValidateSession 传 CallbackURL，经本人同意完成 H5 认证，再用 BytedToken 调用 GetVisualValidateResult 取得 GroupId。',
          'Where enabled, obtain consent, complete H5 verification and retrieve GroupId.'
        )
      ),
      section(
        lang('入库、查询与引用', 'Create, poll and reference'),
        lang(
          '参考图片高度请控制在 300–6000 像素。创建素材后轮询 GetAsset，等到 Active 后使用 asset://素材ID。临时预览链接可能失效。旧站素材尚未迁移。',
          'Use images 300–6000 pixels tall. Poll GetAsset until Active and use asset://ID. Preview links can expire. Legacy assets have not migrated.'
        )
      ),
    ],
    'api'
  )
  group = t('Text and multimodal APIs')
  if (pilot && textModels.length > 0) {
    const textModel =
      textModels.find((id) => id.startsWith('deepseek-')) ?? textModels[0]
    add(
      'pilot-chat',
      t('Text pilot'),
      MessagesSquare,
      t(
        'Text pilot · Check the model list with your text key. A subscription alone does not grant access.'
      ),
      [
        {
          ...models,
          body: t(
            'Use the sd-pilot-text key. Available model IDs are listed below.'
          ),
          code: textModels.join('\n'),
        },
        {
          title: 'POST /v1/chat/completions',
          body: t(
            'Use this example only when the exact ID appears in your list. Read choices[0].message.content and usage from the response.'
          ),
          code: request('/v1/chat/completions', {
            model: textModel,
            messages,
            max_tokens: 64,
            stream: false,
          }),
        },
        fail[0],
        fail[1],
        fail[2],
      ],
      'api'
    )
  }
  add(
    'claude',
    'Claude Messages',
    MessagesSquare,
    t(
      'For models exposing the Anthropic Messages protocol, read the text blocks in content and inspect stop_reason.'
    ),
    [
      models,
      {
        title: 'POST /v1/messages',
        body: t(
          'Set max_tokens and send the conversation as messages. Put system instructions in the top-level system field.'
        ),
        code: request('/v1/messages', { model, max_tokens: 512, messages }),
      },
      logs,
    ],
    'api'
  )
  add(
    'chat',
    t('Text generation'),
    MessagesSquare,
    t('Conversation history and streaming.'),
    [
      send,
      {
        title: t('Streaming'),
        body: t(
          'Read SSE data lines, append choices[0].delta.content and stop at [DONE].'
        ),
        code: request('/v1/chat/completions', {
          model,
          messages,
          stream: true,
        }),
      },
    ],
    'api'
  )
  add(
    'vision',
    t('Vision'),
    ScanEye,
    t('Send an image and a question together.'),
    [
      {
        title: 'POST /v1/chat/completions',
        body: t(
          'Replace the sample URL with a public image that does not require login.'
        ),
        code: request('/v1/chat/completions', {
          model,
          messages: [
            {
              role: 'user',
              content: [
                { type: 'text', text: 'Describe this image' },
                {
                  type: 'image_url',
                  image_url: { url: 'https://example.com/image.png' },
                },
              ],
            },
          ],
        }),
      },
    ],
    'api'
  )
  add(
    'audio',
    t('Speech synthesis'),
    AudioLines,
    t('Generate audio from text.'),
    [
      {
        title: 'POST /v1/audio/speech',
        body: t('Choose a supported voice and save the binary response.'),
        code: `${request('/v1/audio/speech', { model, input: 'Hello!', voice: 'alloy' })} --fail --output speech.mp3`,
      },
    ],
    'api'
  )
  group = t('Guides')
  add(
    'compare',
    t('Model comparison'),
    Scale,
    t('Compare task fit, latency and cost.'),
    [
      {
        title: t('Text and reasoning'),
        body: t(
          'For chat, compare first-token latency and input price. For code and analysis, test context length, tools and accuracy.'
        ),
      },
      {
        title: t('Images and video'),
        body: t(
          'Match generation or editing capabilities first. Compare total cost per usable asset at the same resolution, duration and count.'
        ),
      },
      cost,
      logs,
    ],
    'compare'
  )
  add(
    'tools',
    t('Tool setup'),
    Plug,
    t('Connect an OpenAI-compatible client to SDReel.'),
    [
      {
        title: t('Client settings'),
        body: t(
          'Choose an OpenAI-compatible provider, enter the base URL and key, then test an allowed model. Remove /v1 if the client appends it.'
        ),
        code: base,
      },
      sdk,
      models,
    ],
    'tools'
  )
  add(
    'faq',
    t('FAQ'),
    CircleHelp,
    t('Troubleshoot authentication, setup and rate limits.'),
    [...fail, logs],
    'faq'
  )
  add('python', 'Python SDK', FileCode, sdk.body, [keys, sdk, fail[1]], 'tools')
  return articles
}
