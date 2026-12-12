import type { ReactNode } from 'react'

interface PanelProps {
  index: string
  title: string
  // Метод и путь ручки, которую вызывает панель.
  endpoint: string
  description?: string
  children: ReactNode
}

// Панель функции: номер, название, вызываемая ручка и содержимое.
export function Panel({ index, title, endpoint, description, children }: PanelProps) {
  return (
    <section className="panel">
      <header className="panel__head">
        <span className="panel__index">{index}</span>
        <div className="panel__titles">
          <h2 className="panel__title">{title}</h2>
          <code className="panel__endpoint">{endpoint}</code>
        </div>
      </header>
      {description && <p className="panel__desc">{description}</p>}
      <div className="panel__body">{children}</div>
    </section>
  )
}
