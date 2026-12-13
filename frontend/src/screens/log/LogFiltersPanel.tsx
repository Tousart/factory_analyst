import { EVENT_LEVEL_LABELS, EVENT_TYPE_LABELS } from '../../api/labels'
import type { EventLevel, EventType } from '../../api/types'
import { Panel } from '../../components/Panel'
import { EVENT_TYPES, LEVELS, type LogFilterDraft } from './filters'

interface LogFiltersPanelProps {
  draft: LogFilterDraft
  onChange: (patch: Partial<LogFilterDraft>) => void
}

// Боковая панель фильтров журнала: уровень, типы и текст. Применяются кнопкой «Обновить».
export function LogFiltersPanel({ draft, onChange }: LogFiltersPanelProps) {
  const toggleLevel = (l: EventLevel) =>
    onChange({ levels: draft.levels.includes(l) ? draft.levels.filter((v) => v !== l) : [...draft.levels, l] })
  const toggleType = (t: EventType) =>
    onChange({
      eventTypes: draft.eventTypes.includes(t) ? draft.eventTypes.filter((v) => v !== t) : [...draft.eventTypes, t],
    })

  return (
    <Panel
      index="02"
      title="Фильтры"
      endpoint="по кнопке «Обновить»"
      description="Без выбранных уровней и типов показываются все. Текст ищется по точному совпадению."
    >
      <div className="filters">
        <div className="field">
          <span className="field__label">Уровень</span>
          <div className="chips">
            {LEVELS.map((level) => {
              const on = draft.levels.includes(level)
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
          <span className="field__label">Тип события</span>
          <div className="chips">
            {EVENT_TYPES.map((t) => {
              const on = draft.eventTypes.includes(t)
              return (
                <button
                  key={t}
                  type="button"
                  className={`chip${on ? ' chip--on' : ''}`}
                  aria-pressed={on}
                  onClick={() => toggleType(t)}
                >
                  {EVENT_TYPE_LABELS[t]}
                </button>
              )
            })}
          </div>
        </div>

        <label className="field">
          <span className="field__label">Текст события (message)</span>
          <input
            className="input"
            placeholder="например, invalid cell data"
            value={draft.message}
            onChange={(e) => onChange({ message: e.target.value })}
          />
        </label>
      </div>
    </Panel>
  )
}
