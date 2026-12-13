import { useState } from 'react'
import { getCell } from '../../api/client'
import { CELL_STATUS_LABELS, CELL_TYPE_LABELS } from '../../api/labels'
import type { Cell, CellMeasurement, GetCellV1Response } from '../../api/types'
import { formatDateTime } from '../../components/DateTimeInput'
import { Notice } from '../../components/Notice'
import { useAction } from '../../hooks/useAction'
import { STATUS_MODIFIER } from './status'

// Цвет плашки статуса — классы уровней журнала: серый, оранжевый, красный.
const STATUS_LEVEL = { standard: 'info', nodata: 'warning', defect: 'error' } as const

// Строка ячейки: свёрнута — статус, время создания карточки и cell_id.
// При каждом раскрытии карточка с показателями запрашивается заново.
export function CellRow({ cell }: { cell: Cell }) {
  const [open, setOpen] = useState(false)
  const { run, pending, result, error } = useAction(getCell)

  const status = cell.status ?? 'CELL_STATUS_UNSPECIFIED'

  const toggle = () => {
    if (!open) run(cell.id)
    setOpen(!open)
  }

  return (
    <li className={`log__item${open ? ' log__item--open' : ''}`}>
      <button type="button" className="log__head" aria-expanded={open} onClick={toggle}>
        <span className={`level level--${STATUS_LEVEL[STATUS_MODIFIER[status]]}`}>
          {CELL_STATUS_LABELS[status].title}
        </span>
        <span className="log__time">{formatDateTime(new Date(cell.createdAt))}</span>
        <span className="log__message">#{cell.id}</span>
        <span className="log__toggle" aria-hidden="true">
          {open ? '−' : '+'}
        </span>
      </button>

      {open && (
        <div className="cell__body">
          {pending && <p className="hint">Загрузка…</p>}
          {error && <Notice kind="error">{error}</Notice>}
          {result && <CellDetails details={result} />}
        </div>
      )}
    </li>
  )
}

function CellDetails({ details }: { details: GetCellV1Response }) {
  const { cell } = details
  const status = cell.status ?? 'CELL_STATUS_UNSPECIFIED'
  const formFactor =
    details.formFactor && details.formFactor !== 'CELL_TYPE_UNSPECIFIED' ? CELL_TYPE_LABELS[details.formFactor] : '—'
  const measurements = details.measurements ?? []

  return (
    <>
      <dl className="log__details">
        <dt>ID ячейки</dt>
        <dd className="mono">{cell.id}</dd>
        <dt>ID партии</dt>
        <dd className="mono">{cell.batchId}</dd>
        <dt>Модель</dt>
        <dd>
          {details.modelName || '—'} <code className="log__code">#{cell.modelId}</code>
        </dd>
        <dt>Форма</dt>
        <dd>{formFactor}</dd>
        <dt>Статус</dt>
        <dd>
          {CELL_STATUS_LABELS[status].title} <code className="log__code">{status}</code>
        </dd>
        <dt>Создана</dt>
        <dd className="mono">{formatDateTime(new Date(cell.createdAt))}</dd>
      </dl>

      {measurements.length > 0 ? (
        <table className="table">
          <thead>
            <tr>
              <th>Показатель</th>
              <th className="num">Значение</th>
              <th>Допуск</th>
              <th>Измерено</th>
            </tr>
          </thead>
          <tbody>
            {measurements.map((m) => (
              <MeasurementRow key={m.code} measurement={m} />
            ))}
          </tbody>
        </table>
      ) : (
        <p className="hint">Показателей нет.</p>
      )}
    </>
  )
}

function MeasurementRow({ measurement: m }: { measurement: CellMeasurement }) {
  return (
    <tr>
      <td>
        {m.name}, {m.unit}
        <code className="table__code">{m.code}</code>
      </td>
      <td className="num mono">{m.value ?? 0}</td>
      <td className={m.inTolerance === false ? 'cell__out' : undefined}>
        {m.inTolerance === undefined ? 'Без допуска' : m.inTolerance ? 'В допуске' : 'Вне допуска'}
      </td>
      <td className="mono">{formatDateTime(new Date(m.measuredAt))}</td>
    </tr>
  )
}
