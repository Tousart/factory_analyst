import { useState } from 'react'
import { EVENT_LEVEL_LABELS, EVENT_TYPE_LABELS } from '../../api/labels'
import type { EventLevel, LogEvent } from '../../api/types'
import { formatDateTime } from '../../components/DateTimeInput'

const LEVEL_MODIFIER: Record<EventLevel, string> = {
  EVENT_LEVEL_ERROR: 'error',
  EVENT_LEVEL_WARNING: 'warning',
  EVENT_LEVEL_INFO: 'info',
  EVENT_LEVEL_UNSPECIFIED: 'info',
}

// Строка события: свёрнута — уровень, время и текст, по клику раскрываются тип, ID и атрибуты.
export function LogEventRow({ event }: { event: LogEvent }) {
  const [open, setOpen] = useState(false)

  const level = event.level ?? 'EVENT_LEVEL_UNSPECIFIED'
  const eventType = event.eventType ?? 'EVENT_TYPE_UNSPECIFIED'

  return (
    <li className={`log__item${open ? ' log__item--open' : ''}`}>
      <button type="button" className="log__head" aria-expanded={open} onClick={() => setOpen(!open)}>
        <span className={`level level--${LEVEL_MODIFIER[level]}`}>{EVENT_LEVEL_LABELS[level]}</span>
        <span className="log__time">{formatDateTime(new Date(event.createdAt))}</span>
        <span className="log__message">{event.message || '—'}</span>
        <span className="log__toggle" aria-hidden="true">
          {open ? '−' : '+'}
        </span>
      </button>

      {open && (
        <dl className="log__details">
          <dt>Тип</dt>
          <dd>
            {EVENT_TYPE_LABELS[eventType]} <code className="log__code">{eventType}</code>
          </dd>
          <dt>ID события</dt>
          <dd className="mono">{event.id}</dd>
          <dt>Атрибуты</dt>
          <dd>
            <pre className="log__json">{JSON.stringify(event.attributes ?? {}, null, 2)}</pre>
          </dd>
        </dl>
      )}
    </li>
  )
}
