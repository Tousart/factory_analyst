import { useEffect, useRef, useState } from 'react'
import { checkRange, hasRangeErrors } from '../components/DateRangeFields'
import { Notice } from '../components/Notice'
import { Panel } from '../components/Panel'
import { AlertsPanel } from './log/AlertsPanel'
import { LogEventRow } from './log/LogEventRow'
import { LogFiltersPanel } from './log/LogFiltersPanel'
import { LogPeriodBar } from './log/LogPeriodBar'
import { DEFAULT_DRAFT, draftToFilters, type LogFilterDraft } from './log/filters'
import { useLogFeed, type LogFilters } from './log/useLogFeed'

// Экран журнала событий: сверху период и «Обновить», слева лента (сначала новые), справа фильтры и алерты.
// Изменения фильтров попадают в ленту только по «Обновить».
// Следующая порция подгружается, когда конец ленты появляется на экране.
export function LogScreen() {
  const [draft, setDraft] = useState<LogFilterDraft>(DEFAULT_DRAFT)
  const [filters, setFilters] = useState<LogFilters>(() => draftToFilters(DEFAULT_DRAFT))
  const { events, loading, error, hasMore, loadMore } = useLogFeed(filters)

  const errors = draft.periodKey === 'range' ? checkRange(draft) : {}
  const changeDraft = (patch: Partial<LogFilterDraft>) => setDraft((d) => ({ ...d, ...patch }))
  // Новый объект фильтров перезагружает ленту с первой порции, даже если фильтры не менялись.
  const refresh = () => {
    if (!hasRangeErrors(errors)) setFilters(draftToFilters(draft))
  }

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
      <LogPeriodBar draft={draft} errors={errors} onChange={changeDraft} onRefresh={refresh} />

      <div className="logview">
        <Panel index="01" title="События" endpoint="GET /v1/log_events/get">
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

        <aside className="logview__side">
          <LogFiltersPanel draft={draft} onChange={changeDraft} />
          <AlertsPanel />
        </aside>
      </div>
    </div>
  )
}
