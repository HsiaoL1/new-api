import { seedance } from './seedance'

// Public reference prices only. Never add these rows to account pricing or routing.
export const reviewed = '2026-12-30'
export const providers = {
  ali: {
    name: 'Alibaba Cloud',
    icon: 'Qwen.Color',
    url: 'https://www.alibabacloud.com/help/en/model-studio/model-pricing',
  },
  google: {
    name: 'Google',
    icon: 'Gemini.Color',
    url: 'https://cloud.google.com/model-garden/pricing',
  },
  runway: {
    name: 'Runway',
    icon: 'Runway',
    url: 'https://docs.dev.runwayml.com/guides/pricing/',
  },
  zim: {
    name: 'Z.ai',
    icon: 'Zhipu.Color',
    url: 'https://docs.z.ai/guides/overview/pricing',
  },
  ideogram: {
    name: 'Ideogram',
    icon: 'Ideogram',
    url: 'https://ideogram.ai/features/api-pricing',
  },
  openai: {
    name: 'OpenAI',
    icon: 'OpenAI',
    url: 'https://developers.openai.com/api/docs/pricing/',
  },
  claude: {
    name: 'Anthropic',
    icon: 'Claude.Color',
    url: 'https://platform.claude.com/docs/en/about-claude/pricing',
  },
  deep: {
    name: 'DeepSeek',
    icon: 'DeepSeek.Color',
    url: 'https://api-docs.deepseek.com/quick_start/pricing',
  },
} as const
type Provider = keyof typeof providers
export const categories = ['Video', 'Image', 'Text', 'Audio'] as const
type Category = (typeof categories)[number]
type Unit =
  | 'Per output second'
  | 'Per video'
  | 'Per image'
  | 'Per million tokens'
  | 'Per audio second'
type Quote = [name: string, price: string, spec?: string, output?: string]
function group(
  source: Provider,
  category: Category,
  unit: Unit,
  rows: Quote[]
) {
  return rows.map(([name, price, spec, output]) => ({
    ...providers[source],
    provider: providers[source].name,
    name,
    id: name,
    category,
    unit,
    price,
    output,
    spec,
    source,
  }))
}

export const references = [
  ...group('runway', 'Video', 'Per output second', [
    ['gen4.5', '0.12'],
    ['gen4_turbo', '0.05'],
    ['aleph2', '0.28', 'Minimum 2 seconds'],
    ['act_two', '0.05'],
  ]),
  ...group('zim', 'Video', 'Per video', [['CogVideoX-3', '0.20']]),
  ...group('ali', 'Video', 'Per output second', [
    ['wan2.7-t2v', '0.10', '720p'],
    ['wan2.7-i2v', '0.10', '720p · Audio on'],
    ['wan2.7-r2v', '0.10', '720p · Audio on'],
    ['wan2.7-videoedit', '0.10', '720p'],
    ['wan3.0-video-prime', '0.068', '480p'],
    ['wan3.0-video', '0.05', '480p'],
    ['happywan-prime', '0.068', '480p · Without video input'],
    ['happywan', '0.05', '480p · Without video input'],
    ['happyhorse-1.1-t2v', '0.07', '480p'],
    ['happyhorse-1.1-i2v', '0.07', '480p'],
    ['happyhorse-1.1-r2v', '0.07', '480p'],
    ['happyhorse-1.0-t2v', '0.14', '720p'],
    ['happyhorse-1.0-i2v', '0.14', '720p'],
    ['happyhorse-1.0-r2v', '0.14', '720p'],
    ['happyhorse-1.0-video-edit', '0.14', '720p'],
    ['wan2.6-t2v', '0.10', '720p'],
    ['wan2.6-i2v', '0.10', '720p · Audio on'],
    ['wan2.6-r2v', '0.10', '720p · Audio on'],
    ['wan2.6-i2v-flash', '0.05', '720p · Audio on'],
    ['wan2.6-r2v-flash', '0.05', '720p · Audio on'],
    ['wan2.5-t2v-preview', '0.05', '480p'],
    ['wan2.5-i2v-preview', '0.05', '480p · Audio on'],
    ['wan2.2-t2v-plus', '0.02', '480p'],
    ['wan2.2-i2v-flash', '0.015', '480p · Silent'],
    ['wan2.2-i2v-plus', '0.02', '480p · Silent'],
    ['wan2.2-kf2v-flash', '0.015', '480p'],
    ['wan2.2-animate-move', '0.12', 'Standard'],
    ['wan2.2-animate-mix', '0.18', 'Standard'],
    ['wan2.1-t2v-plus', '0.10', '720p'],
    ['wan2.1-t2v-turbo', '0.036', '480p'],
    ['wan2.1-kf2v-plus', '0.10', '720p'],
    ['wan2.1-vace-plus', '0.10', '720p'],
  ]),
  ...group('google', 'Image', 'Per million tokens', [
    ['Gemini Nano Banana 3', '1.50', 'Image output', '30'],
    ['Gemini Nano Banana 2.1', '1.50', 'Image output', '30'],
    [
      'Gemini 3.1 Flash-Lite Image (Nano Banana 2 Lite)',
      '0.25',
      'Image output',
      '30',
    ],
    ['Gemini 3.1 Flash Image (Nano Banana 2)', '0.50', 'Image output', '60'],
    ['Gemini 3 Pro Image (Nano Banana Pro)', '2', 'Image output', '120'],
  ]),
  ...group('openai', 'Image', 'Per million tokens', [
    ['gpt-image-2.6-sunburst', '8', 'Image tokens', '30'],
    ['gpt-image-2.6-flare', '8', 'Image tokens', '30'],
  ]),
  ...group('google', 'Image', 'Per image', [
    ['Imagen 4 Ultra', '0.06'],
    ['Imagen 4', '0.04'],
    ['Imagen 4 Fast', '0.02'],
    ['Imagen 3', '0.04'],
    ['Imagen 3 Fast', '0.02'],
  ]),
  ...group('ideogram', 'Image', 'Per image', [
    ['Ideogram 4.6', '0.06', 'Medium · 1K'],
    ['Ideogram 4.5', '0.06', 'Medium · 1K'],
    ['Ideogram 4.0', '0.06', 'Default'],
    ['Ideogram 3.0', '0.03', 'Turbo'],
  ]),
  ...group('runway', 'Image', 'Per image', [
    ['gen4_image', '0.05', '720p'],
    ['gen4_image_turbo', '0.02'],
  ]),
  ...group('zim', 'Image', 'Per image', [
    ['GLM-Image', '0.015'],
    ['CogView-4', '0.01'],
  ]),
  ...group('ali', 'Image', 'Per image', [
    ['qwen-image-3.5', '0.008', '1K', '0.012'],
    ['qwen-image-3.0-pro', '0.003', '1K', '0.04'],
    ['qwen-image-3.0', '0.003', '1K', '0.03'],
    ['qwen-image-2.1-pro', '0.04'],
    ['qwen-image-2.1-turbo', '0.016'],
    ['qwen-image-2.0-pro', '0.075'],
    ['qwen-image-2.0', '0.035'],
    ['z-image-turbo', '0.015', 'prompt_extend=false'],
    ['wan2.6-t2i', '0.03'],
    ['wan2.5-t2i-preview', '0.03'],
    ['wan2.2-t2i-plus', '0.05'],
    ['wan2.2-t2i-flash', '0.025'],
    ['wan2.1-t2i-plus', '0.05'],
    ['wan2.1-t2i-turbo', '0.025'],
    ['wan2.7-image-pro', '0.075'],
    ['wan2.7-image', '0.03'],
    ['wan2.6-image', '0.03'],
    ['wan2.5-i2i-preview', '0.03'],
    ['qwen-mt-image-2.0', '0.0006'],
  ]),
  ...group('claude', 'Text', 'Per million tokens', [
    ['Claude Sonnet 4.6', '3', 'Standard', '15'],
    ['Claude Haiku 4.5', '1', 'Standard', '5'],
    ['Claude Opus 4.6', '5', 'Standard', '25'],
    ['Claude Opus 4.7', '5', 'Standard', '25'],
    ['Claude Opus 4.8', '5', 'Standard', '25'],
    ['Claude Opus 5', '5', 'Standard', '25'],
    ['Claude Sonnet 5', '2', 'Standard', '10'],
  ]),
  ...group('zim', 'Text', 'Per million tokens', [
    ['GLM-5.1', '1.40', 'Standard', '4.40'],
    ['GLM-5', '1', 'Standard', '3.20'],
    ['GLM-4.7', '0.60', 'Standard', '2.20'],
    ['GLM-4.6', '0.60', 'Standard', '2.20'],
  ]),
  ...group('deep', 'Text', 'Per million tokens', [
    ['deepseek-flash', '0.15', 'Off-peak · Cache miss', '0.60'],
    ['deepseek-v4-pro', '0.66', 'Off-peak · Cache miss', '1.98'],
  ]),
  ...group('openai', 'Text', 'Per million tokens', [
    ['gpt-6.3-astra', '8', 'Short context', '40'],
    ['gpt-6.2-sol', '2', 'Short context', '10'],
    ['gpt-6.1-terra', '1', 'Short context', '5'],
    ['gpt-6-luna', '0.10', 'Short context', '0.50'],
  ]),
  ...group('openai', 'Audio', 'Per million tokens', [
    ['gpt-realtime-2.1', '32', 'Audio tokens', '64'],
    ['gpt-realtime-2.1-mini', '10', 'Audio tokens', '20'],
    ['gpt-audio-1.5', '32', 'Audio tokens', '64'],
  ]),
  ...group('ali', 'Audio', 'Per audio second', [
    ['qwen3-asr-flash-filetrans', '0.000035'],
    ['qwen3-asr-flash', '0.000035'],
    ['fun-asr', '0.000035'],
    ['qwen3-asr-flash-realtime', '0.000090'],
  ]),
]

export type Entry = {
  id: string
  name: string
  provider: string
  icon?: string
  category: Category | 'Other'
  status: 'Available' | 'Private beta' | 'No resources'
  beta?: (typeof seedance)[number]
  quote?: (typeof references)[number]
}
export function catalog(
  models: { model_name: string; vendor_name?: string; vendor_icon?: string }[],
  display: Record<string, string> = {}
) {
  const live = new Map(models.map((m) => [m.model_name, m]))
  const rows: Entry[] = seedance.map((beta) => ({
    id: beta.id,
    name: `Seedance ${beta.name}`,
    provider: 'ByteDance',
    icon: 'ByteDance.Color',
    category: 'Video',
    status: live.has(beta.id) ? 'Available' : 'Private beta',
    beta,
  }))
  for (const quote of references) {
    if (display[quote.id] !== 'hide' || live.has(quote.id)) {
      rows.push({
        ...quote,
        quote,
        status: live.has(quote.id) ? 'Available' : 'No resources',
      })
    }
  }
  const known = new Set(rows.map((row) => row.id))
  for (const [id, m] of live) {
    if (!known.has(id)) {
      rows.push({
        id,
        name: id,
        provider: m.vendor_name || 'SDReel',
        icon: m.vendor_icon,
        category: 'Other',
        status: 'Available',
      })
    }
  }
  const featured = [
    'gen4.5',
    'Gemini 3.1 Flash Image (Nano Banana 2)',
    'wan2.7-t2v',
    'Imagen 4 Ultra',
    'CogVideoX-3',
    'qwen-image-3.5',
    'Ideogram 4.6',
    'gpt-image-2.6-sunburst',
    'wan2.7-i2v',
  ]
  const priority = (item: Entry) => {
    if (display[item.id] === 'pin') {
      return 100
    }
    const index = featured.indexOf(item.id)
    return index < 0 ? 0 : featured.length - index
  }
  const rank = { Available: 0, 'Private beta': 1, 'No resources': 2 }
  return rows.sort(
    (a, b) => rank[a.status] - rank[b.status] || priority(b) - priority(a)
  )
}

export function parseDisplay(raw: unknown): Record<string, string> {
  try {
    const data = typeof raw === 'string' && raw ? JSON.parse(raw) : {}
    return Object.fromEntries(
      references
        .filter((q) => data?.[q.id] === 'hide' || data?.[q.id] === 'pin')
        .map((q) => [q.id, data[q.id]])
    )
  } catch {
    return {}
  }
}
