import { useState, type FormEvent } from 'react'
import { getModels } from '../../api/client'
import { CELL_TYPE_LABELS } from '../../api/labels'
import type { CellType } from '../../api/types'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'
import { parseIds } from '../../validation'

function formatFormFactor(formFactor: CellType | undefined): string {
  return formFactor && formFactor !== 'CELL_TYPE_UNSPECIFIED' ? CELL_TYPE_LABELS[formFactor] : '—'
}

// Информация о моделях по model_id из кэша справочников сервиса: название и форма.
export function ModelsPanel() {
  const [input, setInput] = useState('')
  const { run, pending, result, error } = useAction(getModels)

  const ids = parseIds(input)

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (ids) run(ids)
  }

  const models = result?.models ?? []

  return (
    <Panel
      index="04"
      title="Модели ячеек"
      endpoint="GET /v1/analyst/models/get"
      description="Название и форма моделей из кэша справочников сервиса. Пустое поле — все модели."
    >
      <form className="row" onSubmit={onSubmit}>
        <label className="field field--grow">
          <span className="field__label">ID моделей через запятую</span>
          <input
            className="input"
            placeholder="все модели"
            value={input}
            onChange={(e) => setInput(e.target.value)}
          />
        </label>
        <button className="btn btn--primary" type="submit" disabled={!ids || pending}>
          {pending ? 'Запрос…' : 'Получить'}
        </button>
      </form>
      {!ids && <p className="hint hint--warn">ID моделей — целые положительные числа.</p>}
      {error && <Notice kind="error">{error}</Notice>}

      {result && models.length === 0 && <p className="hint">Таких моделей нет.</p>}
      {models.length > 0 && (
        <table className="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Название</th>
              <th>Форма</th>
            </tr>
          </thead>
          <tbody>
            {models.map((m) => (
              <tr key={m.id}>
                <td className="mono">{m.id}</td>
                <td>{m.name}</td>
                <td>{formatFormFactor(m.formFactor)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </Panel>
  )
}
