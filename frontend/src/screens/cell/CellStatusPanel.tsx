import { useState, type FormEvent } from 'react'
import { getCellStatus } from '../../api/client'
import { CELL_STATUS_LABELS } from '../../api/labels'
import type { CellStatus } from '../../api/types'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'
import { isId } from '../../validation'
import { STATUS_MODIFIER } from './status'

interface StatusResult {
  cellId: string
  status: CellStatus
  receivedAt: Date
}

async function fetchStatus(cellId: string): Promise<StatusResult> {
  const response = await getCellStatus(cellId)
  return { cellId, status: response.status ?? 'CELL_STATUS_UNSPECIFIED', receivedAt: new Date() }
}

// Статус ячейки по cell_id — та же ручка, что вызывает сервис сортировки.
export function CellStatusPanel() {
  const [cellId, setCellId] = useState('')
  const { run, pending, result, error } = useAction(fetchStatus)

  const valid = isId(cellId)

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (valid) run(cellId)
  }

  return (
    <Panel
      index="02"
      title="Статус ячейки"
      endpoint="GET /v1/analyst/cell/status/get"
      description="Статус, который сервис уже вычислил по полученным показателям. Если данных по ячейке нет, сервис отвечает «Недостаточно данных»."
    >
      <form className="row" onSubmit={onSubmit}>
        <label className="field field--grow">
          <span className="field__label">ID ячейки (cell_id)</span>
          <input
            className="input"
            inputMode="numeric"
            placeholder="например, 100001"
            value={cellId}
            onChange={(e) => setCellId(e.target.value.trim())}
          />
        </label>
        <button className="btn btn--primary" type="submit" disabled={!valid || pending}>
          {pending ? 'Запрос…' : 'Статус'}
        </button>
      </form>
      {cellId !== '' && !valid && <p className="hint hint--warn">ID — целое положительное число.</p>}

      {error && <Notice kind="error">{error}</Notice>}
      {result && <StatusPlate result={result} />}
    </Panel>
  )
}

function StatusPlate({ result }: { result: StatusResult }) {
  const label = CELL_STATUS_LABELS[result.status]
  return (
    <div className={`plate plate--${STATUS_MODIFIER[result.status]}`}>
      <div className="plate__meta">
        <span>
          ЯЧЕЙКА <b className="mono">#{result.cellId}</b>
        </span>
        <span className="mono">{result.receivedAt.toLocaleTimeString('ru-RU')}</span>
      </div>
      <div className="plate__status">{label.title}</div>
      <div className="plate__hint">{label.hint}</div>
      <code className="plate__code">{result.status}</code>
    </div>
  )
}
