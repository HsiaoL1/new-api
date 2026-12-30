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
import { useQuery, useQueryClient } from '@tanstack/react-query'
import {
  useFieldArray,
  useWatch,
  useForm,
  type UseFormReturn,
} from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  sideDrawerContentClassName,
  sideDrawerHeaderClassName,
  sideDrawerFooterClassName,
  sideDrawerFormClassName,
} from '@/components/drawer-layout'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
  SheetFooter,
} from '@/components/ui/sheet'
import { Switch } from '@/components/ui/switch'
import { useUsers } from '@/features/users/components/users-provider'
import type { User } from '@/features/users/types'
import { api } from '@/lib/api'
import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import {
  type Config,
  type Connection,
  type Credentials,
  proofConfig,
  readDirect,
} from './api'

type Draft = Omit<Config, 'connections'> & {
  upstream_revoked?: boolean
  connections: (Connection & Partial<Credentials>)[]
}
const mapping = {
  code: '',
  model: '',
  topic: 'chat',
  generate: true,
  query: true,
  assets: false,
  asset_write: false,
}
const empty: Connection = {
  id: 0,
  name: '',
  base_url: '',
  asset_url: '',
  region: '',
  space: '',
  template: 'chat',
  enabled: true,
  expires_at: 0,
  hint: '',
  access_hint: '',
  models: [mapping],
}

function ConnectionEditor({
  form,
  index,
  remove,
}: {
  form: UseFormReturn<Draft>
  index: number
  remove: () => void
}) {
  const { t } = useTranslation()
  const path = `connections.${index}` as const
  const c = useWatch({ control: form.control, name: path })
  const models = useFieldArray({
    control: form.control,
    name: `${path}.models`,
    keyName: 'rowKey',
  })
  const video = c.template === 'seedance'
  const inference = !video || c.models.some((m) => m.generate || m.query)
  const assets = video && c.models.some((m) => m.assets)
  const field = (
    name:
      | 'name'
      | 'base_url'
      | 'asset_url'
      | 'api_key'
      | 'ak'
      | 'sk'
      | 'space'
      | 'region'
      | 'resource_ref',
    label: string,
    placeholder = '',
    required = false
  ) => {
    const secret = ['api_key', 'sk', 'ak'].includes(name)
    return (
      <label className='grid min-w-0 gap-1.5 text-sm'>
        {label}
        <Input
          {...form.register(`${path}.${name}`)}
          placeholder={placeholder}
          required={required}
          type={secret ? 'password' : 'text'}
          minLength={secret ? 8 : undefined}
          autoComplete={secret ? 'new-password' : 'off'}
        />
      </label>
    )
  }
  return (
    <section className='bg-card space-y-4 rounded-2xl border p-4 shadow-xs'>
      <div className='flex items-center gap-3'>
        <strong className='min-w-0 flex-1 truncate'>
          {index + 1}. {c.name || t('Direct access')}
        </strong>
        <Switch
          aria-label={t('Enable')}
          checked={c.enabled}
          onCheckedChange={(v) => form.setValue(`${path}.enabled`, v)}
        />
        <Button type='button' variant='ghost' size='sm' onClick={remove}>
          {t('Remove')}
        </Button>
      </div>
      <div className='grid gap-3 sm:grid-cols-2'>
        {field('name', t('Display name'), '', true)}
        <label className='grid gap-1.5 text-sm'>
          {t('Documentation template')}
          <NativeSelect
            className='w-full'
            value={c.template}
            onChange={(e) => {
              const v = e.target.value === 'chat' ? 'chat' : 'seedance'
              form.setValue(`${path}.template`, v)
              models.replace(
                c.models.map((m) => ({
                  ...m,
                  topic: v,
                  generate: true,
                  query: true,
                  assets: false,
                  asset_write: false,
                }))
              )
            }}
          >
            <NativeSelectOption value='chat'>
              {t('OpenAI compatible')}
            </NativeSelectOption>
            <NativeSelectOption value='seedance'>
              Seedance · API v3
            </NativeSelectOption>
          </NativeSelect>
        </label>
        {field(
          'base_url',
          'Base URL',
          video ? 'https://…/api/v3' : 'https://…/v1',
          true
        )}
        {inference && field('api_key', 'API Key', c.hint, !c.hint)}
        {field('resource_ref', t('External resource ID'))}
        <label className='grid gap-1.5 text-sm'>
          {t('Expires at')}
          <Input
            type='datetime-local'
            value={
              c.expires_at
                ? new Date(
                    (c.expires_at -
                      new Date(c.expires_at * 1000).getTimezoneOffset() * 60) *
                      1000
                  )
                    .toISOString()
                    .slice(0, 16)
                : ''
            }
            onChange={(e) =>
              form.setValue(
                `${path}.expires_at`,
                e.target.value ? Date.parse(e.target.value) / 1000 : 0
              )
            }
          />
        </label>
      </div>
      {c.id > 0 && (
        <p className='text-muted-foreground text-xs'>
          {t(
            'Leave credentials blank to keep them. Replace them when changing endpoints.'
          )}
        </p>
      )}
      {models.fields.map((row, i) => {
        const prefix = `${path}.models.${i}` as const
        return (
          <div
            className='bg-muted/60 grid gap-3 rounded-xl p-3 text-sm sm:grid-cols-2'
            key={row.rowKey}
          >
            <label className='grid min-w-0 gap-1'>
              {t('Model code')}
              <Input
                required
                pattern='[a-z0-9][a-z0-9._\x2d]{0,95}'
                placeholder={video ? 'seedance-2.6' : 'deepseek-v4'}
                {...form.register(`${prefix}.code`)}
              />
            </label>
            <label className='grid min-w-0 gap-1'>
              {t('Request model ID')}
              <Input required {...form.register(`${prefix}.model`)} />
            </label>
            <label className='grid gap-1'>
              {t('Relay guide')}
              <NativeSelect
                className='w-full'
                {...form.register(`${prefix}.topic`)}
              >
                <NativeSelectOption value=''>
                  {t('Direct only')}
                </NativeSelectOption>
                {(video ? ['seedance', 'video'] : ['chat', 'vision']).map(
                  (v) => (
                    <NativeSelectOption key={v} value={v}>
                      {v}
                    </NativeSelectOption>
                  )
                )}
              </NativeSelect>
            </label>
            <div className='flex flex-wrap items-end justify-between gap-2'>
              {video &&
                (
                  [
                    ['generate', t('Generate video')],
                    ['query', t('Task status')],
                    ['assets', t('Read assets')],
                    ['asset_write', t('Create assets')],
                  ] as const
                ).map(([key, title]) => (
                  <label className='flex items-center gap-2 py-1' key={key}>
                    <Switch
                      disabled={key === 'asset_write' && !c.models[i].assets}
                      checked={c.models[i][key]}
                      onCheckedChange={(v) => {
                        form.setValue(`${prefix}.${key}`, v)
                        if (key === 'assets' && !v) {
                          form.setValue(`${prefix}.asset_write`, false)
                        }
                      }}
                    />
                    {title}
                  </label>
                ))}
              {models.fields.length > 1 && (
                <Button
                  size='sm'
                  type='button'
                  variant='ghost'
                  onClick={() => models.remove(i)}
                >
                  {t('Remove')}
                </Button>
              )}
            </div>
          </div>
        )
      })}
      <Button
        size='sm'
        type='button'
        variant='outline'
        onClick={() => models.append({ ...mapping, topic: c.template })}
      >
        + {t('Add model')}
      </Button>
      {assets && (
        <div className='grid gap-3 sm:grid-cols-2'>
          {field('asset_url', t('Asset endpoint'), 'https://…', true)}
          {field('region', t('Region'))}
          {field('ak', 'Access Key', c.access_hint, !c.access_hint)}
          {field(
            'sk',
            'Secret Key',
            c.access_hint ? '••••••' : '',
            !c.access_hint
          )}
          {field('space', t('Workspace'))}
        </div>
      )}
      <details className='text-muted-foreground space-y-2 text-xs break-all'>
        <summary className='cursor-pointer'>
          {t('Preview')} · {c.name}{' '}
          {inference && (c.api_key ? `••••${c.api_key.slice(-4)}` : c.hint)}
        </summary>
        {c.models.map((m, i) => (
          <div key={models.fields[i]?.rowKey} className='space-y-1'>
            <strong>
              {m.code} · {m.model}
            </strong>
            {(!video || m.generate) && (
              <div>
                POST {c.base_url}
                {video ? '/contents/generations/tasks' : '/chat/completions'}
                <br />
                {JSON.stringify(
                  video
                    ? {
                        model: m.model,
                        content: [{ type: 'text', text: 'Hello' }],
                      }
                    : {
                        model: m.model,
                        messages: [{ role: 'user', content: 'Hello' }],
                      }
                )}
              </div>
            )}
            {video && m.query && (
              <div>GET {c.base_url}/contents/generations/tasks/$TASK_ID</div>
            )}
            {video && m.assets && (
              <div>
                {t('Asset endpoint')} · {c.asset_url}{' '}
                {c.ak ? `••••${c.ak.slice(-4)}` : c.access_hint}
              </div>
            )}
          </div>
        ))}
      </details>
    </section>
  )
}

function Editor({
  config,
  user,
  close,
}: {
  config: Config
  user: User
  close: () => void
}) {
  const { t } = useTranslation()
  const { requestVerification, triggerRefresh } = useUsers()
  const client = useQueryClient()
  const form = useForm<Draft>({ defaultValues: config })
  const rows = useFieldArray({
    control: form.control,
    name: 'connections',
    keyName: 'rowKey',
  })
  const direct =
    useWatch({ control: form.control, name: 'customer_type' }) === 'direct'
  const connections = useWatch({ control: form.control, name: 'connections' })
  const rotating =
    direct && connections.some((c) => c.id && (c.api_key || c.ak || c.sk))
  const submit = form.handleSubmit(async (data) => {
    try {
      const proof = await requestVerification({
        scope: 'admin.user.direct',
        context: { user_id: user.id },
        title: t('Direct access'),
        description: t(
          'Confirm your identity before changing the account {{username}}.',
          { username: user.username }
        ),
      })
      if (!proof) return
      const response = await api.put(
        `/api/user/${user.id}/direct-connections`,
        data.customer_type === 'normal' ? { ...data, connections: [] } : data,
        proofConfig(proof.proof_token)
      )
      requireServerSuccess(response.data)
      void client.invalidateQueries({ queryKey: ['direct'] })
      triggerRefresh()
      toast.success(t('Saved'))
      close()
    } catch (e) {
      handleServerError(e)
    }
  })
  return (
    <form onSubmit={submit} className='flex min-h-0 flex-1 flex-col'>
      <div className={sideDrawerFormClassName()}>
        <div className='grid gap-4 text-sm sm:grid-cols-2'>
          <label className='grid gap-1'>
            {t('Customer type')}
            <NativeSelect
              className='w-full'
              {...form.register('customer_type')}
            >
              <NativeSelectOption value='normal'>
                {t('Standard customer')}
              </NativeSelectOption>
              <NativeSelectOption value='direct'>
                {t('Direct customer')}
              </NativeSelectOption>
            </NativeSelect>
          </label>
          <label className='grid gap-1'>
            {t('External customer ID')}
            <Input {...form.register('customer_ref')} />
          </label>
        </div>
        {direct &&
          rows.fields.map((row, i) => (
            <ConnectionEditor
              key={row.rowKey}
              index={i}
              form={form}
              remove={() => rows.remove(i)}
            />
          ))}
        {direct && (
          <Button
            variant='outline'
            type='button'
            onClick={() => rows.append(empty)}
          >
            + {t('Add connection')}
          </Button>
        )}
        {rotating && (
          <label className='flex items-center gap-2 text-sm'>
            <input type='checkbox' required />
            {t('Confirm credential replacement')}
          </label>
        )}
        {config.connections.length > 0 && (
          <label className='flex items-center gap-2 text-sm'>
            <input type='checkbox' {...form.register('upstream_revoked')} />
            {t('Revocation or rotation completed upstream')}
          </label>
        )}
        <p className='text-muted-foreground text-sm'>
          {t(
            'Use dedicated credentials only. Disabling access here does not revoke upstream keys.'
          )}
        </p>
      </div>
      <SheetFooter className={sideDrawerFooterClassName()}>
        <Button variant='outline' type='button' onClick={close}>
          {t('Cancel')}
        </Button>
        <Button type='submit' disabled={form.formState.isSubmitting}>
          {t('Save')}
        </Button>
      </SheetFooter>
    </form>
  )
}

export function DirectAdmin({
  user,
  close,
}: {
  user: User
  close: () => void
}) {
  const { t } = useTranslation()
  const query = useQuery({
    queryKey: ['direct', 'admin', user.id],
    queryFn: ({ signal }) =>
      readDirect<Config>(`${user.id}/direct-connections`, signal),
    gcTime: 0,
    refetchOnWindowFocus: false,
    retry: false,
  })
  return (
    <Sheet
      open
      onOpenChange={(v) => {
        if (!v) close()
      }}
    >
      <SheetContent className={sideDrawerContentClassName('sm:max-w-[680px]')}>
        <SheetHeader className={sideDrawerHeaderClassName()}>
          <SheetTitle>{t('Direct access')}</SheetTitle>
          <SheetDescription>
            {user.username} · #{user.id}
          </SheetDescription>
        </SheetHeader>
        {query.data ? (
          <Editor config={query.data} user={user} close={close} />
        ) : (
          <div className='p-5'>
            {query.isError ? t('Access denied') : t('Loading...')}
          </div>
        )}
      </SheetContent>
    </Sheet>
  )
}
