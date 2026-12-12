import { useEffect, useRef, useState } from 'react'
import { Notice } from '../components/Notice'
import { Panel } from '../components/Panel'
import { LogEventRow } from './log/LogEventRow'
import { DEFAULT_LOG_FILTERS, LogFiltersPanel } from './log/LogFiltersPanel'
import { useLogFeed, type LogFilters } from './log/useLogFeed'

// Экран журнала событий: фильтры и лента событий, сначала новые.
// Следующая порция подгружается, когда конец ленты появляется на экране.
export function LogScreen() {
  const [filters, setFilters] = useState<LogFilters>(DEFAULT_LOG_FILTERS)
  const { events, loading, error, hasMore, refresh, loadMore } = useLogFeed(filters)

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
    <div className="screen">
      <LogFiltersPanel onApply={setFilters} />

      <Panel index="02" title="События" endpoint="сначала новые">
        <div className="row row--end">
          <button className="btn btn--ghost" type="button" onClick={refresh} disabled={loading}>
            Обновить
          </button>
        </div>

        {events.length > 0 && (
          <ul className="log">
            {events.map((e) => (
              <LogEventRow key={e.id} event={e} />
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
          <p className="hint">{events.length === 0 ? 'Событий нет.' : 'Больше событий нет.'}</p>
        )}
      </Panel>
    </div>
  )
}
