import { useCallback, useEffect, useRef, useState } from 'react'
import { getBatches } from '../../api/client'
import type { Batch, GetBatchesV1Request } from '../../api/types'

// Сколько партий запрашивается за одну порцию.
const PAGE_SIZE = 20

// Фильтры ленты: запрос без курсора и размера порции.
export type BatchFilters = Omit<GetBatchesV1Request, 'cursor' | 'limit'>

// Лента партий: первая порция грузится при смене фильтров (новый объект filters),
// следующие — по loadMore с курсором из прошлого ответа.
export function useBatchFeed(filters: BatchFilters) {
  const [batches, setBatches] = useState<Batch[]>([])
  const [cursor, setCursor] = useState<string | undefined>()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Номер ленты: ответы на запросы прошлой ленты (до refresh) отбрасываются.
  const generation = useRef(0)
  // Идёт ли запрос: защищает от повторной подгрузки, пока не пришёл ответ.
  const busy = useRef(false)

  const fetchPage = useCallback(
    async (gen: number, pageCursor?: string) => {
      busy.current = true
      setLoading(true)
      setError(null)
      try {
        const resp = await getBatches({ ...filters, limit: PAGE_SIZE, cursor: pageCursor })
        if (gen !== generation.current) return
        setBatches((prev) => (pageCursor === undefined ? [] : prev).concat(resp.batches ?? []))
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
    setBatches([])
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

  return { batches, loading, error, hasMore: cursor !== undefined, loadMore }
}
