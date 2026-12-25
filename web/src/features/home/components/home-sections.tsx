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
import { Link } from '@tanstack/react-router'
import {
  ArrowRight,
  ChartColumn,
  Globe,
  Gauge,
  KeyRound,
  Layers,
  Network,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion'
import { useTopNavLinks } from '@/hooks/use-top-nav-links'

import { HeroTerminalDemo } from './hero-terminal-demo'

export function GatewayFAQ() {
  const { t } = useTranslation()
  const questions = [
    [
      t('How do I get an API key?'),
      t(
        'Sign in, open API Keys in the console and create a key. Keep it on your server.'
      ),
    ],
    [
      t('Which models can I use?'),
      t('Check the model list and pricing for your group in Model Square.'),
    ],
    [
      t('Where can I check my costs?'),
      t(
        'Open Usage Logs to see the model, token count and cost for each request.'
      ),
    ],
  ]
  return (
    <section id='faq' className='gh-section gh-split'>
      <h2>{t('FAQ')}</h2>
      <Accordion>
        {questions.map(([question, answer]) => (
          <AccordionItem value={question} key={question}>
            <AccordionTrigger>{question}</AccordionTrigger>
            <AccordionContent>{answer}</AccordionContent>
          </AccordionItem>
        ))}
      </Accordion>
    </section>
  )
}

export function HomeSections() {
  const { t } = useTranslation()
  const pricing = useTopNavLinks().find((link) => link.href === '/pricing')
  const features = [
    {
      icon: Layers,
      title: t('Multi-protocol Compatible'),
      text: t(
        'Connect through OpenAI, Claude, Gemini, and other compatible API routes'
      ),
    },
    {
      icon: Network,
      title: t('Load Balancing'),
      text: t('Support for high concurrency with automatic load balancing'),
    },
    {
      icon: ChartColumn,
      title: t('Transparent Billing'),
      text: t('Pay-as-you-go with real-time usage monitoring'),
    },
  ]
  const security = [
    { icon: KeyRound, title: t('Model Limits'), text: t('Model Access') },
    { icon: Globe, title: t('IP Restriction'), text: t('IP Whitelist') },
    { icon: Gauge, title: t('Rate Limiting'), text: t('Requests per minute') },
  ]
  const families = [
    [t('Chat'), 'GPT · Claude · Gemini'],
    [t('Reasoning'), 'DeepSeek R1 · OpenAI o3'],
    [t('Code'), 'Qwen Coder · Codex'],
    [t('Image'), 'GPT Image · Imagen'],
    [t('Video'), 'Veo · Sora'],
    [t('Vision'), 'Qwen VL · Gemini'],
    [t('Audio'), 'Whisper · TTS'],
  ]
  const solutions = [
    [t('Chat'), 'chat/completions'],
    [t('Image'), 'images/generations'],
    [t('Audio'), 'audio/speech'],
    [t('Video'), 'videos'],
  ]
  const steps = [
    [
      t('Configure'),
      t(
        'Sign in, open API Keys in the console and create a key. Keep it on your server.'
      ),
    ],
    [
      t('Connect'),
      t(
        'Connect through OpenAI, Claude, Gemini, and other compatible API routes'
      ),
    ],
    [
      t('Monitor'),
      t('Track usage, costs and performance with real-time analytics'),
    ],
  ]
  function columns(items: typeof features) {
    return (
      <div className='gh-columns'>
        {items.map(({ icon: Icon, title, text }) => (
          <div key={title}>
            <span className='gh-symbol'>
              <Icon size={21} />
            </span>
            <h3>{title}</h3>
            <p>{text}</p>
          </div>
        ))}
      </div>
    )
  }
  return (
    <main>
      <div className='gh-section'>{columns(features)}</div>
      <section id='models' className='gh-section gh-split'>
        <div>
          <small>{t('Models')}</small>
          <h2>{t('Model Access')}</h2>
          <p>
            {t(
              'Check the model list and pricing for your group in Model Square.'
            )}
          </p>
          {pricing && (
            <Link
              className='mt-6 inline-flex items-center gap-2'
              to={pricing.requiresAuth ? '/sign-in' : '/pricing'}
            >
              {t('Model Square')}
              <ArrowRight size={16} />
            </Link>
          )}
        </div>
        <ol>
          {families.map(([type, names], index) => (
            <li key={type}>
              <small>0{index + 1}</small>
              <strong>{type}</strong>
              <span>{names}</span>
            </li>
          ))}
        </ol>
      </section>
      <section id='solutions' className='gh-section'>
        <h2>{t('Solutions')}</h2>
        <div className='gh-columns'>
          {solutions.map(([label, path]) => (
            <div key={label}>
              <h3>{label}</h3>
              <code>/v1/{path}</code>
            </div>
          ))}
        </div>
      </section>
      <section id='integration' className='gh-section gh-split'>
        <div>
          <small>{t('Docs')}</small>
          <h2>{t('Three steps to get started')}</h2>
          {steps.map(([title, text], index) => (
            <div key={title}>
              <h3>
                <small>0{index + 1}</small> {title}
              </h3>
              <p>{text}</p>
            </div>
          ))}
        </div>
        <HeroTerminalDemo />
      </section>
      <section id='security' className='gh-section'>
        <h2>{t('Data security')}</h2>
        {columns(security)}
      </section>
      <GatewayFAQ />
    </main>
  )
}
