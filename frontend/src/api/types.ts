// Типы контрактов сервиса в JSON-представлении grpc-gateway:
// поля в camelCase, int64 приходит строкой, enum — по имени значения.

// analyst.CellStatus
export type CellStatus =
  | 'CELL_STATUS_UNSPECIFIED'
  | 'CELL_STATUS_NOT_ENOUGH_DATA'
  | 'CELL_STATUS_DEFECT'
  | 'CELL_STATUS_STANDARD'

// sensors.CellType
export type CellType = 'CELL_TYPE_UNSPECIFIED' | 'CELL_TYPE_CYLINDRICAL' | 'CELL_TYPE_POUCH'

// sensors.ParameterCode
export type ParameterCode =
  | 'PARAMETER_CODE_UNSPECIFIED'
  | 'PARAMETER_CODE_DIAMETER_MM'
  | 'PARAMETER_CODE_HEIGHT_MM'
  | 'PARAMETER_CODE_LENGTH_MM'
  | 'PARAMETER_CODE_WIDTH_MM'
  | 'PARAMETER_CODE_THICKNESS_MM'
  | 'PARAMETER_CODE_MASS_G'
  | 'PARAMETER_CODE_CELL_TEMPERATURE_C'
  | 'PARAMETER_CODE_OCV_V'
  | 'PARAMETER_CODE_ACIR_MOHM'

// sensors.Measurement
export interface Measurement {
  code: ParameterCode
  value: number
}

// sensors.CellData
export interface CellData {
  cellId: string
  batchId: string
  modelId: string
  type: CellType
  sendTime: string
  measurements: Measurement[]
}

// analyst.GetCellStatusV1Response
export interface GetCellStatusV1Response {
  status?: CellStatus
}

// admin.GetTolerancesV1Response.Model.Tolerance
export interface Tolerance {
  code: ParameterCode
  // Название и единица показателя из справочника parameters.
  name: string
  unit: string
  // Не задано — границы нет.
  minValue?: number
  maxValue?: number
}

// admin.GetTolerancesV1Response.Model
export interface ModelTolerances {
  id: string
  // Название модели из справочника cell_models.
  name: string
  tolerances?: Tolerance[]
}

// admin.GetTolerancesV1Response
export interface GetTolerancesV1Response {
  models?: ModelTolerances[]
}
