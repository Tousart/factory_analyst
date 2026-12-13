import type { EventLevel, EventType, LogPeriod } from '../../api/types'
import { rangeToIso } from '../../components/DateRangeFields'
import type { LogFilters } from './useLogFeed'

// Уровни в порядке переключателей.
export const LEVELS: EventLevel[] = ['EVENT_LEVEL_INFO', 'EVENT_LEVEL_WARNING', 'EVENT_LEVEL_ERROR']

// Типы событий в порядке переключателей.
export const EVENT_TYPES: EventType[] = [
  'EVENT_TYPE_SERVICE_ERROR',
  'EVENT_TYPE_CONSUMER_ERROR',
  'EVENT_TYPE_CLIENT_ERROR',
  'EVENT_TYPE_CELL_DEFECT',
  'EVENT_TYPE_CELL_PROCESSED',
  'EVENT_TYPE_SUCCESS',
]

// Варианты периода: последние N секунд, диапазон или без ограничения.
export const PERIODS = [
  { key: '300', title: '5 мин' },
  { key: '600', title: '10 мин' },
  { key: '1800', title: '30 мин' },
  { key: '3600', title: '1 ч' },
  { key: '86400', title: 'Сутки' },
  { key: 'range', title: 'Диапазон' },
  { key: 'all', title: 'Всё время' },
] as const

export type PeriodKey = (typeof PERIODS)[number]['key']

// Фильтры в том виде, в каком их редактирует экран. В запрос они попадают по кнопке «Обновить».
export interface LogFilterDraft {
  // Пусто - все уровни.
  levels: EventLevel[]
  // Пусто - все типы.
  eventTypes: EventType[]
  // Пусто - без фильтра по тексту.
  message: string
  periodKey: PeriodKey
  // Границы диапазона «дд.мм.гггг чч:мм:сс» в местном времени; пусто - границы нет.
  from: string
  to: string
}

// По умолчанию: уровни WARNING и ERROR, типы - ошибки и брак, за последний час.
export const DEFAULT_DRAFT: LogFilterDraft = {
  levels: ['EVENT_LEVEL_WARNING', 'EVENT_LEVEL_ERROR'],
  eventTypes: ['EVENT_TYPE_SERVICE_ERROR', 'EVENT_TYPE_CONSUMER_ERROR', 'EVENT_TYPE_CLIENT_ERROR', 'EVENT_TYPE_CELL_DEFECT'],
  message: '',
  periodKey: '3600',
  from: '',
  to: '',
}

// Переводит фильтры экрана в фильтры ленты. Диапазон должен быть проверен checkRange.
export function draftToFilters(draft: LogFilterDraft): LogFilters {
  let period: LogPeriod
  if (draft.periodKey === 'all') {
    period = { kind: 'all' }
  } else if (draft.periodKey === 'range') {
    period = { kind: 'range', ...rangeToIso(draft) }
  } else {
    period = { kind: 'last', seconds: Number(draft.periodKey) }
  }

  return {
    levels: draft.levels,
    eventTypes: draft.eventTypes,
    message: draft.message === '' ? undefined : draft.message,
    period,
  }
}
