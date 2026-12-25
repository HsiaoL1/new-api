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
  AudioLines,
  Box,
  BrainCircuit,
  ChartNoAxesColumn,
  Eye,
  FileText,
  Film,
  Image,
  KeyRound,
  Layers,
  MessageSquare,
  ShieldCheck,
  type LucideIcon,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { useStatus } from '@/hooks/use-status'

import { apiBase } from '../public-brand'

type Node = { label: string; icon: LucideIcon }
function GatewayColumn(props: { heading: string; nodes: Node[] }) {
  return (
    <div className='gh-column'>
      <p>{props.heading}</p>
      {props.nodes.map(({ label, icon: Icon }) => (
        <div className='gh-node' key={label}>
          <span className='gh-symbol'>
            <Icon size={19} />
          </span>
          {label}
          <i aria-hidden />
        </div>
      ))}
    </div>
  )
}

export function GatewayDiagram(props: { name: string }) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const endpoint = apiBase(status?.server_address)
  const inputs = [
    { icon: Box, label: t('Foundation models') },
    { icon: BrainCircuit, label: t('Reasoning models') },
    { icon: Eye, label: t('Vision models') },
    { icon: Layers, label: t('Media models') },
  ]
  const outputs = [
    { icon: MessageSquare, label: t('Chat') },
    { icon: BrainCircuit, label: t('Reasoning') },
    { icon: Image, label: t('Image') },
    { icon: Film, label: t('Video') },
    { icon: AudioLines, label: t('Audio') },
  ]
  const benefits = [
    { icon: KeyRound, label: t('One API key'), detail: t('Model Access') },
    { icon: FileText, label: t('Usage Logs'), detail: t('Track each request') },
    {
      icon: ChartNoAxesColumn,
      label: t('Transparent Billing'),
      detail: t('Cost Tracking'),
    },
  ]
  return (
    <div className='gh-gateway'>
      <div className='gh-toolbar'>
        <div className='gh-identity'>
          <b>API</b>
          <span className='truncate'>{props.name} Gateway</span>
        </div>
        <CopyButton
          size='sm'
          value={endpoint}
          aria-label={t('Base URL')}
          className='gh-copy'
        >
          <span className='truncate'>{endpoint}</span>
        </CopyButton>
        <span className='gh-compatible'>
          <ShieldCheck size={14} />
          OpenAI SDK
        </span>
      </div>
      <div className='gh-board'>
        <div className='gh-map'>
          <svg
            viewBox='0 0 988 416'
            preserveAspectRatio='none'
            aria-hidden='true'
            className='gh-paths'
          >
            {inputs.map((node, i) => (
              <path
                key={node.label}
                d={`M310 ${119 + 70 * i} C380 ${119 + 70 * i} 395 182 457 182`}
              />
            ))}
            {outputs.map((node, i) => (
              <path
                key={node.label}
                d={`M531 182 C593 182 608 ${84 + 70 * i} 678 ${84 + 70 * i}`}
              />
            ))}
          </svg>
          <GatewayColumn heading={t('Model network')} nodes={inputs} />
          <div className='gh-core'>
            <div className='gh-hub'>API</div>
            <strong>{t('Unified endpoint')}</strong>
            <span>{t('One endpoint for all models')}</span>
          </div>
          <GatewayColumn heading={t('Capabilities')} nodes={outputs} />
        </div>
        <div className='gh-benefits'>
          {benefits.map(({ label, icon: Icon, detail }) => (
            <div key={label}>
              <span className='gh-symbol'>
                <Icon size={17} />
              </span>
              <div>
                <strong>{label}</strong>
                <p>{detail}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
