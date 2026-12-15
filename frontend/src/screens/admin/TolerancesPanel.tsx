import { useState, type FormEvent } from 'react'
import { getTolerances } from '../../api/client'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'
import { isId } from '../../validation'

// Разбирает список ID моделей через запятую или пробел. null — в списке есть некорректный ID.
function parseIds(input: string): string[] | null {
  const ids = input.split(/[\s,;]+/).filter(Boolean)
  return ids.every(isId) ? ids : null
}

function formatBound(value: number | undefined): string {
  return value === undefined || value === null ? '—' : String(value)
}

export function TolerancesPanel() {
  const [input, setInput] = useState('')
  const { run, pending, result, error } = useAction(getTolerances)

  const ids = parseIds(input)

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (ids) run(ids)
  }

  const models = result?.models ?? []

  return (
    <Panel
      index="02"
      title="Допуски моделей"
      endpoint="GET /v1/analyst/tolerances/get"
      description="Допуски из кэша справочников сервиса. Пустое поле — все модели. «—» — границы нет."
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

      {result && models.length === 0 && <p className="hint">Допусков для этих моделей нет.</p>}
      {models.map((model) => (
        <div className="model" key={model.id}>
          <div className="model__head">
            МОДЕЛЬ <b className="mono">#{model.id}</b>
            <span className="model__name">{model.name}</span>
          </div>
          {model.tolerances?.length ? (
            <table className="table">
              <thead>
                <tr>
                  <th>Показатель</th>
                  <th className="num">Мин.</th>
                  <th className="num">Макс.</th>
                </tr>
              </thead>
              <tbody>
                {model.tolerances.map((t) => (
                  <tr key={t.code}>
                    <td>
                      {t.name}, {t.unit}
                      <code className="table__code">{t.code}</code>
                    </td>
                    <td className="num mono">{formatBound(t.minValue)}</td>
                    <td className="num mono">{formatBound(t.maxValue)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <p className="hint">У модели нет допусков.</p>
          )}
        </div>
      ))}
    </Panel>
  )
}
