import type {
  AlertRule,
  CellData,
  DeleteLogEventsV1Request,
  GetBatchesV1Request,
  GetBatchesV1Response,
  GetCellStatusV1Response,
  GetCellV1Response,
  GetCellsV1Request,
  GetCellsV1Response,
  GetModelsV1Response,
  GetLogEventsV1Request,
  GetLogEventsV1Response,
  GetTolerancesV1Response,
  PrometheusRulesResponse,
} from './types'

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

  // Ответ не в JSON (например, текст тестового продюсера) возвращается строкой.
  const text = await response.text()
  let data: unknown
  try {
    data = text ? JSON.parse(text) : {}
  } catch {
    data = text
  }

  if (!response.ok) {
    const err = typeof data === 'object' ? (data as { code?: number; message?: string }) : undefined
    throw new ApiError(response.status, err?.message || text || response.statusText, err?.code)
  }

  return data as T
}

// GET /v1/analyst/cell/status/get — статус ячейки.
export function getCellStatus(cellId: string): Promise<GetCellStatusV1Response> {
  return request('GET', `/v1/analyst/cell/status/get?cell_id=${encodeURIComponent(cellId)}`)
}

// GET /v1/analyst/cells/get — порция карточек ячеек, сначала новые.
export function getCells(req: GetCellsV1Request): Promise<GetCellsV1Response> {
  const query = new URLSearchParams()
  if (req.cellId !== undefined) query.set('cell_id', req.cellId)
  if (req.limit !== undefined) query.set('limit', String(req.limit))
  if (req.cursor !== undefined) query.set('cursor', req.cursor)

  const qs = query.toString()
  return request('GET', `/v1/analyst/cells/get${qs ? `?${qs}` : ''}`)
}

// GET /v1/analyst/cell/get — карточка ячейки с моделью, формой и всеми показателями.
export function getCell(cellId: string): Promise<GetCellV1Response> {
  return request('GET', `/v1/analyst/cell/get?cell_id=${encodeURIComponent(cellId)}`)
}

// GET /v1/analyst/batches/get — порция партий с числом ячеек по статусам, по убыванию ID.
export function getBatches(req: GetBatchesV1Request): Promise<GetBatchesV1Response> {
  const query = new URLSearchParams()
  if (req.batchId !== undefined) query.set('batch_id', req.batchId)
  if (req.limit !== undefined) query.set('limit', String(req.limit))
  if (req.cursor !== undefined) query.set('cursor', req.cursor)

  const qs = query.toString()
  return request('GET', `/v1/analyst/batches/get${qs ? `?${qs}` : ''}`)
}

// POST /v1/admin/cell/add — фрагмент данных ячейки (отладочная ручка, в обход Kafka).
export function addCell(cellData: CellData): Promise<void> {
  return request('POST', '/v1/admin/cell/add', { cellData })
}

// GET /v1/analyst/tolerances/get — допуски моделей. Пустой список — все модели.
export function getTolerances(modelIds: string[]): Promise<GetTolerancesV1Response> {
  const query = modelIds.map((id) => `model_ids=${encodeURIComponent(id)}`).join('&')
  return request('GET', `/v1/analyst/tolerances/get${query ? `?${query}` : ''}`)
}

// GET /v1/analyst/models/get — модели ячеек: название и форма. Пустой список — все модели.
export function getModels(modelIds: string[]): Promise<GetModelsV1Response> {
  const query = modelIds.map((id) => `model_ids=${encodeURIComponent(id)}`).join('&')
  return request('GET', `/v1/analyst/models/get${query ? `?${query}` : ''}`)
}

// POST /producer/send — фрагмент данных ячейки через тестовый продюсер: он пишет сообщение в топик Kafka,
// а сервис читает его консюмером. Ответ — куда записано сообщение: "sent to <топик>[<партиция>]@<офсет>".
// Продюсер поднимается только в make fakerun; без него Nginx отвечает HTML-страницей ошибки.
export async function sendCellToKafka(cellData: CellData): Promise<string> {
  try {
    return (await request<string>('POST', '/producer/send', cellData)).trim()
  } catch (e) {
    if (e instanceof ApiError && (e.httpStatus === 0 || e.message === '' || e.message.trimStart().startsWith('<'))) {
      throw new ApiError(e.httpStatus, 'Тестовый продюсер недоступен: он поднимается командой make fakerun')
    }
    throw e
  }
}

// POST /v1/admin/cell/delete — удалить карточку ячейки и её показатели.
export function deleteCell(cellId: string): Promise<void> {
  return request('POST', '/v1/admin/cell/delete', { cellId })
}

// POST /admin/reload — перечитать справочники в кэш сервиса.
export function reloadReference(): Promise<void> {
  return request('POST', '/admin/reload')
}

// GET /v1/log_events/get — порция журнала событий по фильтрам, сначала новые.
export function getLogEvents(req: GetLogEventsV1Request): Promise<GetLogEventsV1Response> {
  const query = new URLSearchParams()
  if (req.message !== undefined) query.set('message', req.message)
  req.levels.forEach((level) => query.append('levels', level))
  req.eventTypes.forEach((type) => query.append('event_types', type))
  if (req.period.kind === 'last') query.set('last_seconds', String(req.period.seconds))
  if (req.period.kind === 'range') {
    if (req.period.from) query.set('range.from', req.period.from)
    if (req.period.to) query.set('range.to', req.period.to)
  }
  if (req.limit !== undefined) query.set('limit', String(req.limit))
  if (req.cursor !== undefined) query.set('cursor', req.cursor)

  const qs = query.toString()
  return request('GET', `/v1/log_events/get${qs ? `?${qs}` : ''}`)
}

// POST /v1/log_events/delete — удалить события журнала по уровням и диапазону времени. Без фильтров — все.
export function deleteLogEvents(req: DeleteLogEventsV1Request): Promise<void> {
  return request('POST', '/v1/log_events/delete', req)
}

// GET /prometheus/api/v1/rules — правила алертов и их состояние из Prometheus.
export async function getAlertRules(): Promise<AlertRule[]> {
  const res = await request<PrometheusRulesResponse>('GET', '/prometheus/api/v1/rules?type=alert')
  return res.data.groups.flatMap((group) => group.rules)
}
