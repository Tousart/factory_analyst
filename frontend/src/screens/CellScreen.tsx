import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Notice } from '../components/Notice'
import { Panel } from '../components/Panel'
import { isId } from '../validation'
import { CellRow } from './cell/CellRow'
import { CellStatusPanel } from './cell/CellStatusPanel'
import { ModelsPanel } from './cell/ModelsPanel'
import { TolerancesPanel } from './cell/TolerancesPanel'
import { useCellFeed, type CellFilters } from './cell/useCellFeed'

// Экран ячеек: слева лента карточек (сначала новые) с поиском по cell_id,
// справа — статус ячейки по cell_id, допуски и информация о моделях по model_id.
// Поиск применяется по Enter или «Найти», пустая строка — все ячейки.
// Следующая порция подгружается, когда конец ленты появляется на экране.
export function CellScreen() {
  const [query, setQuery] = useState('')
  const [filters, setFilters] = useState<CellFilters>({})
  const { cells, loading, error, hasMore, loadMore } = useCellFeed(filters)

  const valid = query === '' || isId(query)

  // Новый объект фильтров перезагружает ленту с первой порции, даже если фильтры не менялись.
  const onSearch = (e: FormEvent) => {
    e.preventDefault()
    if (valid) setFilters({ cellId: query === '' ? undefined : query })
  }
  const refresh = () => setFilters((f) => ({ ...f }))

  // Метка в конце ленты: когда она видна, подгружается следующая порция.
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
    <div className="screen screen--wide">
      <div className="logview">
        <Panel index="01" title="Ячейки" endpoint="GET /v1/analyst/cells/get">
          <form className="row" onSubmit={onSearch}>
            <label className="field field--grow">
              <span className="field__label">ID ячейки (cell_id), точное совпадение</span>
              <input
                className="input"
                inputMode="numeric"
                placeholder="все ячейки"
                value={query}
                onChange={(e) => setQuery(e.target.value.trim())}
              />
            </label>
            <button className="btn btn--primary" type="submit" disabled={!valid}>
              Найти
            </button>
            <button className="btn btn--ghost" type="button" onClick={refresh}>
              Обновить
            </button>
          </form>
          {!valid && <p className="hint hint--warn">ID — целое положительное число.</p>}

          {cells.length > 0 && (
            <ul className="log">
              {cells.map((c) => (
                <CellRow key={c.id} cell={c} />
              ))}
            </ul>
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
            <p className="hint">{cells.length === 0 ? 'Ячеек нет.' : 'Больше ячеек нет.'}</p>
          )}
        </Panel>

        <aside className="logview__side logview__side--stack">
          <CellStatusPanel />
          <TolerancesPanel />
          <ModelsPanel />
        </aside>
      </div>
    </div>
  )
}
