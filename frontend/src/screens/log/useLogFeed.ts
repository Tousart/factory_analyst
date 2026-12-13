import { useCallback, useEffect, useRef, useState } from 'react'
import { getLogEvents } from '../../api/client'
import type { GetLogEventsV1Request, LogEvent } from '../../api/types'

// Сколько событий запрашивается за одну порцию.
const PAGE_SIZE = 50

// Фильтры ленты: запрос без курсора и размера порции.
export type LogFilters = Omit<GetLogEventsV1Request, 'cursor' | 'limit'>

// Лента журнала событий: первая порция грузится при смене фильтров (новый объект filters),
// следующие — по loadMore с курсором из прошлого ответа.
export function useLogFeed(filters: LogFilters) {
  const [events, setEvents] = useState<LogEvent[]>([])
  const [cursor, setCursor] = useState<string | undefined>()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Номер ленты: ответы на запросы прошлой ленты (до refresh) отбрасываются.
  const generation = useRef(0)
  // Когда загружена первая порция ленты.
  const startedAt = useRef(0)
  // Идёт ли запрос: защищает от повторной подгрузки, пока не пришёл ответ.
  const busy = useRef(false)

  const fetchPage = useCallback(
    async (gen: number, pageCursor?: string) => {
      let period = filters.period
      // «Последние N секунд» сервис считает от своего текущего времени. Чтобы окно не уехало вперёд,
      // пока лента прокручивается, к N добавляется время, прошедшее с первой порции.
      if (period.kind === 'last' && pageCursor !== undefined) {
        const elapsed = Math.ceil((Date.now() - startedAt.current) / 1000)
        period = { kind: 'last', seconds: period.seconds + elapsed }
      }

      busy.current = true
      setLoading(true)
      setError(null)
      try {
        const resp = await getLogEvents({ ...filters, period, limit: PAGE_SIZE, cursor: pageCursor })
        if (gen !== generation.current) return
        setEvents((prev) => (pageCursor === undefined ? [] : prev).concat(resp.events ?? []))
        setCursor(resp.nextCursor || undefined)
      } catch (e) {
        if (gen !== generation.current) return
        setError(e instanceof Error ? e.message : String(e))
      } finally {
        if (gen === generation.current) {
          busy.current = false
          setLoading(false)
        }
      }
    },
    [filters],
  )

  // Загружает ленту заново с первой порции.
  const refresh = useCallback(() => {
    const gen = ++generation.current
    startedAt.current = Date.now()
    setEvents([])
    setCursor(undefined)
    void fetchPage(gen)
  }, [fetchPage])

  // Подгружает следующую порцию, если она есть и запрос сейчас не идёт.
  const loadMore = useCallback(() => {
    if (busy.current || cursor === undefined) return
    void fetchPage(generation.current, cursor)
  }, [fetchPage, cursor])

  useEffect(() => {
    refresh()
  }, [refresh])

  return { events, loading, error, hasMore: cursor !== undefined, loadMore }
}
