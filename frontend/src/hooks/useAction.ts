import { useCallback, useState } from 'react'

// Состояние одного запроса к сервису: идёт ли он, завершился ли успешно, результат и текст ошибки.
// done нужен для ручек без тела ответа: у них результат — void.
export function useAction<A extends unknown[], R>(fn: (...args: A) => Promise<R>) {
  const [pending, setPending] = useState(false)
  const [done, setDone] = useState(false)
  const [result, setResult] = useState<R | null>(null)
  const [error, setError] = useState<string | null>(null)

  const run = useCallback(
    async (...args: A) => {
      setPending(true)
      setDone(false)
      setError(null)
      setResult(null)
      try {
        setResult(await fn(...args))
        setDone(true)
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e))
      } finally {
        setPending(false)
      }
    },
    [fn],
  )

  return { run, pending, done, result, error }
}
