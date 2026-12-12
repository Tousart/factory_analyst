import type { CellStatus, CellType } from './types'

// Подписи значений перечислений для интерфейса. Смысл значений — docs/DATA.md.
// Названия показателей и моделей сюда не входят: они приходят с бэкенда из справочников.

export const CELL_STATUS_LABELS: Record<CellStatus, { title: string; hint: string }> = {
  CELL_STATUS_STANDARD: {
    title: 'Стандарт',
    hint: 'Получены все контролируемые показатели модели, все в допуске.',
  },
  CELL_STATUS_DEFECT: {
    title: 'Брак',
    hint: 'Хотя бы один полученный показатель вне допуска.',
  },
  CELL_STATUS_NOT_ENOUGH_DATA: {
    title: 'Недостаточно данных',
    hint: 'Данные ещё копятся или не пришли. Ячейка идёт на повторный контроль.',
  },
  CELL_STATUS_UNSPECIFIED: {
    title: 'Не определён',
    hint: 'Сервис вернул пустой статус.',
  },
}

export const CELL_TYPE_LABELS: Record<Exclude<CellType, 'CELL_TYPE_UNSPECIFIED'>, string> = {
  CELL_TYPE_CYLINDRICAL: 'Цилиндрическая',
  CELL_TYPE_POUCH: 'Плоская (pouch)',
}
