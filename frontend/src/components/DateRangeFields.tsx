import { DateTimeInput, formatDateTime, parseDateTime } from './DateTimeInput'

// Диапазон времени из двух полей DateTimeInput: «С» и «По». Пустое поле — граница не задана.

export interface DateRange {
  from: string
  to: string
}

// Ошибки границ: для каждого поля и для пары.
export interface RangeErrors {
  from?: string
  to?: string
  order?: string
}

const BAD_DATE = 'нужна полная дата «дд.мм.гггг чч:мм:сс».'

// Проверяет границы. Пустой объект — ошибок нет.
export function checkRange({ from, to }: DateRange): RangeErrors {
  const f = parseDateTime(from)
  const t = parseDateTime(to)
  const errors: RangeErrors = {}
  if (f === undefined) errors.from = BAD_DATE
  if (t === undefined) errors.to = BAD_DATE
  if (f && t && f > t) errors.order = 'Начало диапазона позже конца.'
  return errors
}

export const hasRangeErrors = (errors: RangeErrors) => Object.keys(errors).length > 0

// Текст ошибок для подсказки под полями.
export function rangeErrorText(errors: RangeErrors): string {
  return [errors.from && `Начало: ${errors.from}`, errors.to && `Конец: ${errors.to}`, errors.order]
    .filter(Boolean)
    .join(' ')
}

// Границы в RFC 3339 (UTC) для запроса; незаданная граница — undefined. Диапазон должен быть проверен checkRange.
export function rangeToIso({ from, to }: DateRange): { from?: string; to?: string } {
  return { from: parseDateTime(from)?.toISOString(), to: parseDateTime(to)?.toISOString() }
}

// Заполняет пустые границы: начало — час назад, конец — сейчас. Заполненные не меняются.
export function fillEmptyRange({ from, to }: DateRange): DateRange {
  const now = new Date()
  return {
    from: from || formatDateTime(new Date(now.getTime() - 3600 * 1000)),
    to: to || formatDateTime(now),
  }
}

interface DateRangeFieldsProps {
  range: DateRange
  errors: RangeErrors
  onChange: (patch: Partial<DateRange>) => void
}

export function DateRangeFields({ range, errors, onChange }: DateRangeFieldsProps) {
  return (
    <div className="daterange">
      <label className="field">
        <span className="field__label">С</span>
        <DateTimeInput value={range.from} onChange={(from) => onChange({ from })} invalid={!!errors.from} />
      </label>
      <span className="daterange__dash" aria-hidden="true">
        —
      </span>
      <label className="field">
        <span className="field__label">По</span>
        <DateTimeInput value={range.to} onChange={(to) => onChange({ to })} invalid={!!errors.to} />
      </label>
    </div>
  )
}
