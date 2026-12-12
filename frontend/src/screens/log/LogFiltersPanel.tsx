import { useState, type FormEvent } from 'react'
import { EVENT_LEVEL_LABELS, EVENT_TYPE_LABELS } from '../../api/labels'
import type { EventLevel, EventType, LogPeriod } from '../../api/types'
import { Panel } from '../../components/Panel'
import type { LogFilters } from './useLogFeed'

const LEVELS: EventLevel[] = ['EVENT_LEVEL_INFO', 'EVENT_LEVEL_WARNING', 'EVENT_LEVEL_ERROR']

const EVENT_TYPES = (Object.keys(EVENT_TYPE_LABELS) as EventType[]).filter((t) => t !== 'EVENT_TYPE_UNSPECIFIED')

// Варианты периода: последние N секунд, диапазон или без ограничения.
const PERIODS = [
  { key: '300', title: '5 мин' },
  { key: '600', title: '10 мин' },
  { key: '1800', title: '30 мин' },
  { key: '3600', title: '1 ч' },
  { key: '86400', title: 'Сутки' },
  { key: 'range', title: 'Диапазон' },
  { key: 'all', title: 'Всё время' },
] as const

type PeriodKey = (typeof PERIODS)[number]['key']

// Фильтры ленты по умолчанию: все уровни и типы за последний час.
export const DEFAULT_LOG_FILTERS: LogFilters = {
  levels: [],
  eventTypes: [],
  period: { kind: 'last', seconds: 3600 },
}

interface LogFiltersPanelProps {
  onApply: (filters: LogFilters) => void
}

// Панель фильтров журнала. Фильтры применяются кнопкой «Показать».
export function LogFiltersPanel({ onApply }: LogFiltersPanelProps) {
  const [levels, setLevels] = useState<EventLevel[]>([])
  const [eventTypes, setEventTypes] = useState<EventType[]>([])
  const [message, setMessage] = useState('')
  const [periodKey, setPeriodKey] = useState<PeriodKey>('3600')
  // Границы диапазона в формате datetime-local, в местном времени.
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')

  const rangeInvalid = periodKey === 'range' && from !== '' && to !== '' && from > to

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (rangeInvalid) return

    let period: LogPeriod
    if (periodKey === 'all') {
      period = { kind: 'all' }
    } else if (periodKey === 'range') {
      period = {
        kind: 'range',
        from: from ? new Date(from).toISOString() : undefined,
        to: to ? new Date(to).toISOString() : undefined,
      }
    } else {
      period = { kind: 'last', seconds: Number(periodKey) }
    }

    onApply({ levels, eventTypes, message: message === '' ? undefined : message, period })
  }

  return (
    <Panel
      index="01"
      title="Фильтры"
      endpoint="GET /v1/log_events/get"
      description="Без выбранных уровней и типов показываются все. Текст ищется по точному совпадению."
    >
      <form className="filters" onSubmit={onSubmit}>
        <div className="field">
          <span className="field__label">Уровень</span>
          <Chips options={LEVELS} selected={levels} labels={EVENT_LEVEL_LABELS} onChange={setLevels} />
        </div>

        <div className="field">
          <span className="field__label">Тип события</span>
          <Chips options={EVENT_TYPES} selected={eventTypes} labels={EVENT_TYPE_LABELS} onChange={setEventTypes} />
        </div>

        <label className="field">
          <span className="field__label">Текст события (message)</span>
          <input
            className="input"
            placeholder="например, invalid cell data"
            value={message}
            onChange={(e) => setMessage(e.target.value)}
          />
        </label>

        <div className="field">
          <span className="field__label">Период</span>
          <div className="chips">
            {PERIODS.map((p) => (
              <button
                key={p.key}
                type="button"
                className={`chip${p.key === periodKey ? ' chip--on' : ''}`}
                aria-pressed={p.key === periodKey}
                onClick={() => setPeriodKey(p.key)}
              >
                {p.title}
              </button>
            ))}
          </div>
        </div>

        {periodKey === 'range' && (
          <div className="grid">
            <label className="field">
              <span className="field__label">От</span>
              <input className="input" type="datetime-local" step="1" value={from} onChange={(e) => setFrom(e.target.value)} />
            </label>
            <label className="field">
              <span className="field__label">До</span>
              <input className="input" type="datetime-local" step="1" value={to} onChange={(e) => setTo(e.target.value)} />
            </label>
          </div>
        )}
        {rangeInvalid && <p className="hint hint--warn">Начало диапазона позже конца.</p>}

        <div className="row">
          <button className="btn btn--primary" type="submit" disabled={rangeInvalid}>
            Показать
          </button>
        </div>
      </form>
    </Panel>
  )
}

interface ChipsProps<T extends string> {
  options: T[]
  selected: T[]
  labels: Record<T, string>
  onChange: (selected: T[]) => void
}

// Набор переключателей с множественным выбором.
function Chips<T extends string>({ options, selected, labels, onChange }: ChipsProps<T>) {
  const toggle = (value: T) =>
    onChange(selected.includes(value) ? selected.filter((v) => v !== value) : [...selected, value])

  return (
    <div className="chips">
      {options.map((value) => {
        const on = selected.includes(value)
        return (
          <button
            key={value}
            type="button"
            className={`chip${on ? ' chip--on' : ''}`}
            aria-pressed={on}
            onClick={() => toggle(value)}
          >
            {labels[value]}
          </button>
        )
      })}
    </div>
  )
}
