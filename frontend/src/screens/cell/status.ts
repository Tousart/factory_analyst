import type { CellStatus } from '../../api/types'

// Модификатор цвета статуса: оранжевый — «Недостаточно данных», красный — «Брак», серый — «Стандарт».
export const STATUS_MODIFIER: Record<CellStatus, 'standard' | 'defect' | 'nodata'> = {
  CELL_STATUS_STANDARD: 'standard',
  CELL_STATUS_DEFECT: 'defect',
  CELL_STATUS_NOT_ENOUGH_DATA: 'nodata',
  CELL_STATUS_UNSPECIFIED: 'nodata',
}
