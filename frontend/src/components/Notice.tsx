interface NoticeProps {
  kind: 'ok' | 'error'
  children: string
}

// Строка с результатом запроса: успех или текст ошибки.
export function Notice({ kind, children }: NoticeProps) {
  return (
    <div className={`notice notice--${kind}`} role={kind === 'error' ? 'alert' : 'status'}>
      <span className="notice__tag">{kind === 'ok' ? 'OK' : 'ОШИБКА'}</span>
      <span>{children}</span>
    </div>
  )
}
