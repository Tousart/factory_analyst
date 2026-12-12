import { useEffect, useState, type FormEvent } from 'react'
import { addCell, getTolerances, sendCellToKafka } from '../../api/client'
import { CELL_TYPE_LABELS } from '../../api/labels'
import type { CellData, CellType, ModelTolerances, ParameterCode } from '../../api/types'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'
import { isId } from '../../validation'

interface Row {
  key: number
  code: ParameterCode | ''
  value: string
}

// Модель из справочника, по которой строится список показателей формы.
type ModelState =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'loaded'; model: ModelTolerances }
  | { kind: 'not_found' }
  | { kind: 'error'; message: string }

const CELL_TYPES = Object.keys(CELL_TYPE_LABELS) as (keyof typeof CELL_TYPE_LABELS)[]

// Пауза после ввода model_id перед запросом допусков.
const MODEL_LOOKUP_DELAY_MS = 300

// Значение показателя: число, десятичный разделитель — точка или запятая.
function parseValue(value: string): number | null {
  const normalized = value.trim().replace(',', '.')
  if (normalized === '') return null
  const n = Number(normalized)
  return Number.isFinite(n) ? n : null
}

// Канал отправки: напрямую в ручку сервиса или через Kafka (тестовый продюсер).
type Channel = 'direct' | 'kafka'

const CHANNELS: Record<Channel, { title: string; endpoint: string; description: string }> = {
  direct: {
    title: 'Напрямую в сервис',
    endpoint: 'POST /v1/analyst/cell/add',
    description:
      'Фрагмент данных ячейки в обход Kafka: сервис проверяет показатели по допускам модели, сохраняет их в карточку и пересчитывает статус. Статус после отправки — на экране «Ячейка».',
  },
  kafka: {
    title: 'Через Kafka',
    endpoint: 'POST /producer/send → топик cell_data',
    description:
      'Фрагмент уходит через тестовый продюсер в топик cell_data, сервис читает его консюмером. Продюсер поднимается командой make fakerun. Результат обработки — на экранах «Ячейка» и «Журнал».',
  },
}

// Отправляет фрагмент выбранным каналом. Для Kafka возвращает, куда записано сообщение.
async function sendCell(channel: Channel, cellData: CellData): Promise<string> {
  if (channel === 'kafka') return sendCellToKafka(cellData)
  await addCell(cellData)
  return ''
}

let nextRowKey = 1
const newRow = (): Row => ({ key: nextRowKey++, code: '', value: '' })

export function SendCellPanel() {
  const [cellId, setCellId] = useState('')
  const [batchId, setBatchId] = useState('')
  const [modelId, setModelId] = useState('')
  const [modelState, setModelState] = useState<ModelState>({ kind: 'idle' })
  const [type, setType] = useState<CellType>('CELL_TYPE_CYLINDRICAL')
  const [rows, setRows] = useState<Row[]>(() => [newRow()])
  const [channel, setChannel] = useState<Channel>('direct')
  const [sent, setSent] = useState<{ cellId: string; channel: Channel }>({ cellId: '', channel: 'direct' })
  const { run, pending, done, result, error } = useAction(sendCell)

  // Показатели формы — контролируемые показатели модели, их названия приходят из справочника.
  useEffect(() => {
    if (!isId(modelId)) {
      setModelState({ kind: 'idle' })
      return
    }

    let cancelled = false
    setModelState({ kind: 'loading' })

    const timer = setTimeout(async () => {
      try {
        const response = await getTolerances([modelId])
        if (cancelled) return
        const model = response.models?.[0]
        if (!model) {
          setModelState({ kind: 'not_found' })
          return
        }
        setModelState({ kind: 'loaded', model })
        // Показатели, которых нет у новой модели, сбрасываются.
        const codes = new Set(model.tolerances?.map((t) => t.code))
        setRows((rs) => rs.map((r) => (r.code !== '' && !codes.has(r.code) ? { ...r, code: '' } : r)))
      } catch (e) {
        if (!cancelled) setModelState({ kind: 'error', message: e instanceof Error ? e.message : String(e) })
      }
    }, MODEL_LOOKUP_DELAY_MS)

    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [modelId])

  const tolerances = modelState.kind === 'loaded' ? (modelState.model.tolerances ?? []) : []

  const updateRow = (key: number, patch: Partial<Row>) =>
    setRows((rs) => rs.map((r) => (r.key === key ? { ...r, ...patch } : r)))
  const removeRow = (key: number) => setRows((rs) => rs.filter((r) => r.key !== key))
  const addRow = () => setRows((rs) => [...rs, newRow()])

  const usedCodes = new Set(rows.map((r) => r.code).filter(Boolean))
  const idsValid = isId(cellId) && isId(batchId) && modelState.kind === 'loaded'
  const rowsValid = rows.length > 0 && rows.every((r) => r.code !== '' && parseValue(r.value) !== null)
  const valid = idsValid && rowsValid

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (!valid) return
    const cellData: CellData = {
      cellId,
      batchId,
      modelId,
      type,
      sendTime: new Date().toISOString(),
      measurements: rows.map((r) => ({ code: r.code as ParameterCode, value: parseValue(r.value)! })),
    }
    setSent({ cellId, channel })
    run(channel, cellData)
  }

  return (
    <Panel
      index="01"
      title="Отправка ячейки"
      endpoint={CHANNELS[channel].endpoint}
      description={CHANNELS[channel].description}
    >
      <form onSubmit={onSubmit}>
        <div className="field channel">
          <span className="field__label">Канал</span>
          <div className="chips">
            {(Object.keys(CHANNELS) as Channel[]).map((c) => (
              <button
                key={c}
                type="button"
                className={`chip${c === channel ? ' chip--on' : ''}`}
                aria-pressed={c === channel}
                onClick={() => setChannel(c)}
              >
                {CHANNELS[c].title}
              </button>
            ))}
          </div>
        </div>

        <div className="grid">
          <label className="field">
            <span className="field__label">cell_id</span>
            <input className="input" inputMode="numeric" value={cellId} onChange={(e) => setCellId(e.target.value.trim())} />
          </label>
          <label className="field">
            <span className="field__label">batch_id</span>
            <input className="input" inputMode="numeric" value={batchId} onChange={(e) => setBatchId(e.target.value.trim())} />
          </label>
          <label className="field">
            <span className="field__label">model_id</span>
            <input className="input" inputMode="numeric" value={modelId} onChange={(e) => setModelId(e.target.value.trim())} />
          </label>
          <label className="field">
            <span className="field__label">Форм-фактор</span>
            <select className="input" value={type} onChange={(e) => setType(e.target.value as CellType)}>
              {CELL_TYPES.map((t) => (
                <option key={t} value={t}>
                  {CELL_TYPE_LABELS[t]}
                </option>
              ))}
            </select>
          </label>
        </div>
        <ModelLine modelId={modelId} state={modelState} />

        <div className="subhead">Показатели</div>
        <div className="measurements">
          {rows.map((row) => (
            <div className="measurements__row" key={row.key}>
              <select
                className="input"
                value={row.code}
                disabled={tolerances.length === 0}
                onChange={(e) => updateRow(row.key, { code: e.target.value as ParameterCode })}
              >
                <option value="" disabled>
                  — показатель —
                </option>
                {tolerances.map((t) => (
                  <option key={t.code} value={t.code} disabled={t.code !== row.code && usedCodes.has(t.code)}>
                    {t.name}, {t.unit}
                  </option>
                ))}
              </select>
              <input
                className="input mono"
                inputMode="decimal"
                placeholder="значение"
                value={row.value}
                onChange={(e) => updateRow(row.key, { value: e.target.value })}
              />
              <button
                className="btn btn--ghost btn--icon"
                type="button"
                aria-label="Убрать показатель"
                onClick={() => removeRow(row.key)}
              >
                ✕
              </button>
            </div>
          ))}
        </div>

        <div className="row row--between">
          <button
            className="btn btn--ghost"
            type="button"
            onClick={addRow}
            disabled={rows.length >= tolerances.length}
          >
            + Показатель
          </button>
          <button className="btn btn--primary" type="submit" disabled={!valid || pending}>
            {pending ? 'Отправка…' : 'Отправить'}
          </button>
        </div>
        {!valid && (
          <p className="hint">
            Нужны cell_id и batch_id (целые положительные), модель из справочника и хотя бы один показатель с
            числовым значением.
          </p>
        )}
      </form>
      {error && <Notice kind="error">{error}</Notice>}
      {done && (
        <Notice kind="ok">
          {sent.channel === 'kafka'
            ? `Фрагмент ячейки #${sent.cellId} отправлен в Kafka (${result}). Результат обработки — на экранах «Ячейка» и «Журнал».`
            : `Фрагмент ячейки #${sent.cellId} принят.`}
        </Notice>
      )}
    </Panel>
  )
}

// Строка под полями: какая модель найдена по model_id.
function ModelLine({ modelId, state }: { modelId: string; state: ModelState }) {
  switch (state.kind) {
    case 'idle':
      return modelId === '' ? null : <p className="hint hint--warn">model_id — целое положительное число.</p>
    case 'loading':
      return <p className="hint">Поиск модели…</p>
    case 'not_found':
      return <p className="hint hint--warn">{`Модели #${modelId} нет в справочнике.`}</p>
    case 'error':
      return <Notice kind="error">{state.message}</Notice>
    case 'loaded':
      return (
        <p className="hint">
          Модель <b className="model-found">{state.model.name}</b>
          {state.model.tolerances?.length ? '' : ' — у модели нет допусков, отправить нечего.'}
        </p>
      )
  }
}
