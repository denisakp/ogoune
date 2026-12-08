import { describe, expect, it } from 'vitest'
import {
  notificationChannelSchema,
  channelSchemaFor,
  emptyConfigForType,
  stripBlankSecretKeys,
} from './notification-channel.schema'

describe('notificationChannelSchema', () => {
  it('accepts a valid smtp channel', () => {
    const r = notificationChannelSchema.safeParse({
      type: 'smtp',
      name: 'Ops mailbox',
      is_default: false,
      is_active: true,
      config: {
        host: 'smtp.example.com',
        port: 587,
        username: 'ops',
        password: 'p4ss',
        sender: 'noreply@example.com',
        recipient: 'ops@example.com',
      },
    })
    expect(r.success).toBe(true)
  })

  it('rejects smtp without sender email', () => {
    const r = notificationChannelSchema.safeParse({
      type: 'smtp',
      name: 'x',
      config: {
        host: 'smtp.example.com',
        port: 587,
        username: 'ops',
        password: 'p',
        sender: 'not-an-email',
        recipient: 'ops@example.com',
      },
    })
    expect(r.success).toBe(false)
  })

  it('accepts a valid slack channel', () => {
    const r = notificationChannelSchema.safeParse({
      type: 'slack',
      name: 'oncall',
      config: {
        webhook_url: 'https://hooks.slack.com/services/T/B/X',
        channel: 'oncall',
      },
    })
    expect(r.success).toBe(true)
  })

  it('rejects slack with non-slack webhook host', () => {
    const r = notificationChannelSchema.safeParse({
      type: 'slack',
      name: 'oncall',
      config: {
        webhook_url: 'https://example.com/hook',
        channel: 'oncall',
      },
    })
    expect(r.success).toBe(false)
  })

  it('accepts a valid webhook channel, with or without a signing secret', () => {
    for (const config of [
      { url: 'https://ops.example.com/hook' },
      { url: 'https://ops.example.com/hook', secret: 's3cret' },
    ]) {
      const r = notificationChannelSchema.safeParse({ type: 'webhook', name: 'Ops', config })
      expect(r.success).toBe(true)
    }
  })

  it('drops the method and headers a webhook never used', () => {
    const r = notificationChannelSchema.safeParse({
      type: 'webhook',
      name: 'Ops',
      config: { url: 'https://ops.example.com/hook', method: 'PUT', headers: [{ name: 'X', value: 'y' }] },
    })
    expect(r.success).toBe(true)
    if (r.success) expect(r.data.config).toEqual({ url: 'https://ops.example.com/hook' })
  })

  it('rejects webhook with invalid URL', () => {
    const r = notificationChannelSchema.safeParse({
      type: 'webhook',
      name: 'bad',
      config: { url: 'not-a-url' },
    })
    expect(r.success).toBe(false)
  })

  it('create mode requires the smtp password', () => {
    const r = channelSchemaFor('create').safeParse({
      type: 'smtp',
      name: 'Ops mailbox',
      config: {
        host: 'smtp.example.com',
        port: 587,
        username: 'ops',
        password: '',
        sender: 'noreply@example.com',
        recipient: 'ops@example.com',
      },
    })
    expect(r.success).toBe(false)
  })

  it('edit mode accepts an smtp channel with a blank (masked) password', () => {
    const r = channelSchemaFor('edit').safeParse({
      type: 'smtp',
      name: 'Ops mailbox',
      config: {
        host: 'smtp.example.com',
        port: 587,
        username: 'ops',
        // password omitted — masked by GET, left blank on edit
        sender: 'noreply@example.com',
        recipient: 'ops@example.com',
      },
    })
    expect(r.success).toBe(true)
  })

  it('emptyConfigForType returns sane defaults for each type', () => {
    const s = emptyConfigForType('smtp') as { port: number }
    expect(s.port).toBe(587)
    const sl = emptyConfigForType('slack') as { channel: string }
    expect(sl.channel).toBe('')
    expect(emptyConfigForType('webhook')).toEqual({ url: '', secret: '' })
  })

  it.each([
    ['slack', { webhook_url: 'https://hooks.slack.com/services/T/B/X', channel: 'oncall' }],
    ['webhook', { url: 'https://ops.example.com/hook' }],
  ] as const)('%s: the URL is required on create, optional on edit', (type, full) => {
    const blank = Object.fromEntries(Object.entries(full).map(([k, v]) => [k, k === 'channel' ? v : '']))
    const create = channelSchemaFor('create').safeParse({ type, name: 'c', config: blank })
    expect(create.success).toBe(false)

    // GET masks the URL: it comes back absent, or blank, and must not block saving.
    const { webhook_url: _w, url: _u, ...rest } = full as Record<string, string>
    for (const config of [blank, rest]) {
      expect(channelSchemaFor('edit').safeParse({ type, name: 'c', config }).success).toBe(true)
    }
  })

  it('edit mode still validates a URL that is typed', () => {
    const slack = channelSchemaFor('edit').safeParse({
      type: 'slack',
      name: 'c',
      config: { webhook_url: 'https://example.com/not-slack', channel: 'oncall' },
    })
    expect(slack.success).toBe(false)
    const hook = channelSchemaFor('edit').safeParse({ type: 'webhook', name: 'c', config: { url: 'nope' } })
    expect(hook.success).toBe(false)
  })
})

describe('stripBlankSecretKeys', () => {
  it('drops blank/absent secret keys so the backend preserves the stored value', () => {
    const out = stripBlankSecretKeys({
      host: 'smtp.example.com',
      password: '',
      auth_token: undefined,
      username: 'ops',
    })
    expect(out).not.toHaveProperty('password')
    expect(out).not.toHaveProperty('auth_token')
    expect(out).toEqual({ host: 'smtp.example.com', username: 'ops' })
  })

  it('keeps a newly typed non-empty secret', () => {
    const out = stripBlankSecretKeys({ username: 'ops', password: 'n3w' })
    expect(out.password).toBe('n3w')
  })

  it('treats a blank Slack / webhook URL as a masked secret to keep', () => {
    expect(stripBlankSecretKeys({ webhook_url: '', channel: 'oncall' })).toEqual({ channel: 'oncall' })
    expect(stripBlankSecretKeys({ url: '', secret: '' })).toEqual({})
    expect(stripBlankSecretKeys({ url: 'https://ops.example.com/h' })).toEqual({ url: 'https://ops.example.com/h' })
  })

  it('leaves non-secret keys untouched', () => {
    const out = stripBlankSecretKeys({ channel: '', display_name: 'Ogoune' })
    expect(out).toEqual({ channel: '', display_name: 'Ogoune' })
  })
})

describe('pagerduty channel schema', () => {
  const base = { type: 'pagerduty', name: 'pager', is_default: false, is_active: true }

  it('requires a routing key on create', () => {
    const r = channelSchemaFor('create').safeParse({
      ...base,
      config: { routing_key: '', region: 'us', severity: 'critical' },
    })
    expect(r.success).toBe(false)
  })

  it('accepts a blank routing key on edit', () => {
    const r = channelSchemaFor('edit').safeParse({
      ...base,
      config: { routing_key: '', region: 'eu', severity: 'error' },
    })
    expect(r.success).toBe(true)
  })

  it('accepts a valid create payload', () => {
    const r = channelSchemaFor('create').safeParse({
      ...base,
      config: { routing_key: 'abc123', region: 'eu', severity: 'warning' },
    })
    expect(r.success).toBe(true)
  })

  it('rejects a bad region or severity', () => {
    expect(
      channelSchemaFor('create').safeParse({
        ...base,
        config: { routing_key: 'k', region: 'ap', severity: 'critical' },
      }).success,
    ).toBe(false)
    expect(
      channelSchemaFor('create').safeParse({
        ...base,
        config: { routing_key: 'k', region: 'us', severity: 'fatal' },
      }).success,
    ).toBe(false)
  })

  it('has US / critical defaults and a blank key stripped on update', () => {
    expect(emptyConfigForType('pagerduty')).toEqual({
      routing_key: '',
      region: 'us',
      severity: 'critical',
    })
    expect(
      stripBlankSecretKeys({ routing_key: '', region: 'eu', severity: 'critical' }),
    ).toEqual({ region: 'eu', severity: 'critical' })
  })
})
