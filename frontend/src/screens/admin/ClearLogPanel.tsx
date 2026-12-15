import { useState } from 'react'
import { deleteLogEvents } from '../../api/client'
import { EVENT_LEVEL_LABELS } from '../../api/labels'
import type { EventLevel } from '../../api/types'
import {
  checkRange,
  DateRangeFields,
  fillEmptyRange,
  hasRangeErrors,
  rangeErrorText,
  rangeToIso,
  type DateRange,
} from '../../components/DateRangeFields'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'

const LEVELS: EventLevel[] = ['EVENT_LEVEL_INFO', 'EVENT_LEVEL_WARNING', 'EVENT_LEVEL_ERROR']

export function ClearLogPanel() {
  const [levels, setLevels] = useState<EventLevel[]>([])
  // false — за всё время.
  const [useRange, setUseRange] = useState(false)
  const [range, setRange] = useState<DateRange>({ from: '', to: '' })
  const { run, pending, done, error } = useAction(deleteLogEvents)

  const errors = useRange ? checkRange(range) : {}
  const invalid = hasRangeErrors(errors)

  const toggleLevel = (l: EventLevel) =>
    setLevels(levels.includes(l) ? levels.filter((v) => v !== l) : [...levels, l])

  // При выборе диапазона пустые границы заполняются: последний час.
  const selectRange = (on: boolean) => {
    setUseRange(on)
    if (on) setRange(fillEmptyRange(range))
  }

  const onClick = () => {
    if (invalid) return

    const levelsText = levels.length === 0 ? 'всех уровней' : `уровней: ${levels.map((l) => EVENT_LEVEL_LABELS[l]).join(', ')}`
    const periodText = !useRange
      ? 'за всё время'
      : [range.from && `с ${range.from}`, range.to && `по ${range.to}`].filter(Boolean).join(' ') || 'за всё время'
    if (!window.confirm(`Удалить события журнала ${levelsText} ${periodText}? Отменить это нельзя.`)) return

    run({ levels, range: useRange ? rangeToIso(range) : undefined })
  }

  return (
    <Panel
      index="03"
      title="Очистка журнала"
      endpoint="POST /v1/log_events/delete"
      description="Удаляет события журнала выбранных уровней за выбранный период. Без выбранных уровней — все уровни. Сам вызов ручки записывается в журнал уже после очистки. Алерты не меняются."
    >
      <div className="field">
        <span className="field__label">Уровень</span>
        <div className="chips">
          {LEVELS.map((level) => {
            const on = levels.includes(level)
            return (
              <button
                key={level}
                type="button"
                className={`chip${on ? ' chip--on' : ''}`}
                aria-pressed={on}
                onClick={() => toggleLevel(level)}
              >
                {EVENT_LEVEL_LABELS[level]}
              </button>
            )
          })}
        </div>
      </div>

      <div className="field">
        <span className="field__label">Период</span>
        <div className="chips">
          {[
            { on: false, title: 'Всё время' },
            { on: true, title: 'Диапазон' },
          ].map((p) => (
            <button
              key={p.title}
              type="button"
              className={`chip${p.on === useRange ? ' chip--on' : ''}`}
              aria-pressed={p.on === useRange}
              onClick={() => selectRange(p.on)}
            >
              {p.title}
            </button>
          ))}
        </div>
      </div>

      {useRange && (
        <DateRangeFields range={range} errors={errors} onChange={(patch) => setRange((r) => ({ ...r, ...patch }))} />
      )}
      {invalid && <p className="hint hint--warn">{rangeErrorText(errors)}</p>}

      <div className="row">
        <button className="btn btn--danger" type="button" onClick={onClick} disabled={pending || invalid}>
          {pending ? 'Очистка…' : 'Очистить журнал'}
        </button>
      </div>
      {error && <Notice kind="error">{error}</Notice>}
      {done && <Notice kind="ok">События удалены.</Notice>}
    </Panel>
  )
}
