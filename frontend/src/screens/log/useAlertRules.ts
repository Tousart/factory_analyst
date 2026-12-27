import { useEffect, useState } from 'react'
import { getAlertRules } from '../../api/client'
import type { AlertRule } from '../../api/types'

const POLL_INTERVAL_MS = 5000

interface AlertRulesState {
  // undefined — ответа ещё не было.
  rules?: AlertRule[]
  failed: boolean
}

// Опрос правил алертов. Следующий запрос уходит после ответа на предыдущий.
// При ошибке прежнее состояние сбрасывается, чтобы устаревшая «Норма» не выглядела текущей.
export function useAlertRules(): AlertRulesState {
  const [state, setState] = useState<AlertRulesState>({ failed: false })

  useEffect(() => {
    let stopped = false
    let timer: number | undefined

    const poll = async () => {
      let next: AlertRulesState
      try {
        next = { rules: await getAlertRules(), failed: false }
      } catch {
        next = { failed: true }
      }
      if (stopped) return
      setState(next)
      timer = window.setTimeout(poll, POLL_INTERVAL_MS)
    }
    void poll()

    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [])

  return state
}
