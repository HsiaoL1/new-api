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
  const videoSteps = add(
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
  if (pilot) {
    const path = '/api/v3/contents/generations/tasks'
    add(
      'seedance',
      'Seedance',
      Clapperboard,
      t(
        'Video pilot · Use a key for the intended group. The same model ID can resolve to a different route in another group.'
      ),
      [
        {
          ...models,
          body: t(
            'Use sd-pilot-a for group A or sd-pilot-b for group B. Pilot charges are for testing only. Use the same key to submit and poll.'
          ),
        },
        {
          title: t('Choose a video model'),
          body: t(
            'Group A supports 2.0 and 2.5. Group B also includes Fast, Mini, Flash and 2.6. Check the list with your current key before submitting.'
          ),
          code: 'A / B\ndoubao-seedance-2.0\ndoubao-seedance-2.5\n\nB\ndoubao-seedance-2.0-fast\ndoubao-seedance-2.0-mini\ndoubao-seedance-2.5-flash\ndoubao-seedance-2.6',
        },
        {
          title: t('Short video settings'),
          body: t(
            'Start with 4 seconds at 480p. For 2.6 use 720p instead. Keep Fast, Mini and Flash at 480p or 720p. The pilot covers text prompts and polling only.'
          ),
        },
        {
          title: 'POST /api/v3/contents/generations/tasks',
          body: t(
            'Use the site root without /v1. Save the returned id as TASK_ID. A new submission creates a separate task.'
          ),
          code: request(path, {
            model: 'doubao-seedance-2.0',
            content: [{ type: 'text', text: 'A red kite in a blue sky' }],
            duration: 4,
            resolution: '480p',
            ratio: '16:9',
          }),
        },
        {
          title: 'GET /api/v3/contents/generations/tasks/{id}',
          body: t(
            'Use the same key. Poll every 10 seconds while queued or running. On success read content.video_url. On failure check error before retrying.'
          ),
          code: request(`${path}/$TASK_ID`),
        },
        fail[1],
        fail[2],
        logs,
      ],
      'api'
    )
  } else {
    add(
      'seedance',
      'Seedance',
      Clapperboard,
      example,
      [
        models,
        {
          ...videoSteps[0],
          code: request('/v1/videos', {
            model: 'doubao-seedance-1-0-pro-250528',
            prompt: 'A red kite rises above a still lake, slow camera pan',
          }),
        },
        ...videoSteps.slice(1),
        logs,
      ],
      'api'
    )
  }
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
