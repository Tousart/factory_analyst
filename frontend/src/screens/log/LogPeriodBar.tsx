import {
  DateRangeFields,
  fillEmptyRange,
  hasRangeErrors,
  rangeErrorText,
  type RangeErrors,
} from '../../components/DateRangeFields'
import { PERIODS, type LogFilterDraft, type PeriodKey } from './filters'

interface LogPeriodBarProps {
  draft: LogFilterDraft
  errors: RangeErrors
  onChange: (patch: Partial<LogFilterDraft>) => void
  // Применяет все фильтры и загружает ленту заново.
  onRefresh: () => void
}

// Полоса над лентой: период и кнопка «Обновить».
export function LogPeriodBar({ draft, errors, onChange, onRefresh }: LogPeriodBarProps) {
  const invalid = hasRangeErrors(errors)

  // При выборе диапазона пустые границы заполняются: последний час, дальше правятся только нужные цифры.
  const selectPeriod = (periodKey: PeriodKey) =>
    onChange(periodKey === 'range' ? { periodKey, ...fillEmptyRange(draft) } : { periodKey })

  return (
    <div className="logbar">
      <div className="logbar__main">
        <div className="chips">
          {PERIODS.map((p) => (
            <button
              key={p.key}
              type="button"
              className={`chip${p.key === draft.periodKey ? ' chip--on' : ''}`}
              aria-pressed={p.key === draft.periodKey}
              onClick={() => selectPeriod(p.key)}
            >
              {p.title}
            </button>
          ))}
        </div>

        {draft.periodKey === 'range' && <DateRangeFields range={draft} errors={errors} onChange={onChange} />}

        <button className="btn btn--primary logbar__refresh" type="button" onClick={onRefresh} disabled={invalid}>
          Обновить
        </button>
      </div>

      {invalid && <p className="hint hint--warn">{rangeErrorText(errors)}</p>}
      {draft.periodKey === 'range' && !invalid && (
        <p className="hint">
          Время местное. Цифры вводятся поверх, двойной клик выделяет часть даты. Пустая граница — без ограничения.
        </p>
      )}
    </div>
  )
}
