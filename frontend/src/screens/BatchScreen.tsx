import { useEffect, useRef, useState, type FormEvent } from 'react'
import { CELL_STATUS_LABELS } from '../api/labels'
import { Notice } from '../components/Notice'
import { Panel } from '../components/Panel'
import { isId } from '../validation'
import { useBatchFeed, type BatchFilters } from './batch/useBatchFeed'

// Экран партий: таблица с числом ячеек по статусам (по убыванию ID партии) и поиск по batch_id.
// Поиск применяется по Enter или «Обновить», пустая строка — все партии.
// Следующая порция подгружается, когда конец таблицы появляется на экране.
export function BatchScreen() {
  const [query, setQuery] = useState('')
  const [filters, setFilters] = useState<BatchFilters>({})
  const { batches, loading, error, hasMore, loadMore } = useBatchFeed(filters)

  const valid = query === '' || isId(query)

  // Новый объект фильтров перезагружает таблицу с первой порции, даже если фильтры не менялись.
  const onSearch = (e: FormEvent) => {
    e.preventDefault()
    if (valid) setFilters({ batchId: query === '' ? undefined : query })
  }

  // Метка в конце таблицы: когда она видна, подгружается следующая порция.
  const sentinel = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const el = sentinel.current
    if (!el || !hasMore || error) return

    const observer = new IntersectionObserver((entries) => {
      if (entries[0].isIntersecting) loadMore()
    }, { rootMargin: '200px' })
    observer.observe(el)
    return () => observer.disconnect()
  }, [hasMore, error, loadMore])

  return (
    <div className="screen">
      <Panel index="01" title="Партии" endpoint="GET /v1/analyst/batches/get">
        <form className="row" onSubmit={onSearch}>
          <label className="field field--grow">
            <span className="field__label">ID партии (batch_id), точное совпадение</span>
            <input
              className="input"
              inputMode="numeric"
              placeholder="все партии"
              value={query}
              onChange={(e) => setQuery(e.target.value.trim())}
            />
          </label>
          <button className="btn btn--primary" type="submit" disabled={!valid}>
            Обновить
          </button>
        </form>
        {!valid && <p className="hint hint--warn">ID — целое положительное число.</p>}

        {batches.length > 0 && (
          <table className="table">
            <thead>
              <tr>
                <th>ID партии</th>
                <th className="num">Всего ячеек</th>
                <th className="num">{CELL_STATUS_LABELS.CELL_STATUS_STANDARD.title}</th>
                <th className="num">{CELL_STATUS_LABELS.CELL_STATUS_DEFECT.title}</th>
                <th className="num">{CELL_STATUS_LABELS.CELL_STATUS_NOT_ENOUGH_DATA.title}</th>
              </tr>
            </thead>
            <tbody>
              {batches.map((b) => (
                <tr key={b.id}>
                  <td className="mono">#{b.id}</td>
                  <td className="num mono">{b.total}</td>
                  <td className="num mono">{b.standard}</td>
                  <td className={`num mono${b.defect === '0' ? '' : ' batch__defect'}`}>{b.defect}</td>
                  <td className={`num mono${b.notEnoughData === '0' ? '' : ' batch__nodata'}`}>{b.notEnoughData}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}

        <div ref={sentinel} />

        {error && <Notice kind="error">{error}</Notice>}
        {error && hasMore && (
          <div className="row">
            <button className="btn btn--ghost" type="button" onClick={loadMore} disabled={loading}>
              Повторить подгрузку
            </button>
          </div>
        )}
        {loading && <p className="hint">Загрузка…</p>}
        {!loading && !error && !hasMore && (
          <p className="hint">{batches.length === 0 ? 'Партий нет.' : 'Больше партий нет.'}</p>
        )}
      </Panel>
    </div>
  )
}
