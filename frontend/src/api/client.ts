import type { CellData, GetCellStatusV1Response, GetTolerancesV1Response } from './types'

// Ошибка ответа сервиса. grpc-gateway отдаёт тело {"code": <gRPC-код>, "message": "..."}.
export class ApiError extends Error {
  readonly httpStatus: number
  readonly grpcCode?: number

  constructor(httpStatus: number, message: string, grpcCode?: number) {
    super(message)
    this.httpStatus = httpStatus
    this.grpcCode = grpcCode
  }
}

async function request<T>(method: 'GET' | 'POST', path: string, body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'Сервис недоступен')
  }

  const text = await response.text()
  let data: unknown
  try {
    data = text ? JSON.parse(text) : {}
  } catch {
    data = undefined
  }

  if (!response.ok) {
    const err = data as { code?: number; message?: string } | undefined
    throw new ApiError(response.status, err?.message || text || response.statusText, err?.code)
  }

  return data as T
}

// GET /v1/analyst/cell/status/get — статус ячейки.
export function getCellStatus(cellId: string): Promise<GetCellStatusV1Response> {
  return request('GET', `/v1/analyst/cell/status/get?cell_id=${encodeURIComponent(cellId)}`)
}

// POST /v1/analyst/cell/add — фрагмент данных ячейки (отладочная ручка, в обход Kafka).
export function addCell(cellData: CellData): Promise<void> {
  return request('POST', '/v1/analyst/cell/add', { cellData })
}

// GET /v1/admin/tolerances/get — допуски моделей. Пустой список — все модели.
export function getTolerances(modelIds: string[]): Promise<GetTolerancesV1Response> {
  const query = modelIds.map((id) => `model_ids=${encodeURIComponent(id)}`).join('&')
  return request('GET', `/v1/admin/tolerances/get${query ? `?${query}` : ''}`)
}

// POST /v1/admin/cell/delete — удалить карточку ячейки и её показатели.
export function deleteCell(cellId: string): Promise<void> {
  return request('POST', '/v1/admin/cell/delete', { cellId })
}

// POST /admin/reload — перечитать справочники в кэш сервиса.
export function reloadReference(): Promise<void> {
  return request('POST', '/admin/reload')
}
