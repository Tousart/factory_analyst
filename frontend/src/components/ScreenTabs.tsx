export interface ScreenTab<K extends string> {
  key: K
  title: string
  subtitle: string
  admin?: boolean
}

interface ScreenTabsProps<K extends string> {
  tabs: ScreenTab<K>[]
  active: K
  onSelect: (key: K) => void
}

// Горизонтальная лента экранов вверху страницы. Прокручивается, когда экраны не помещаются.
export function ScreenTabs<K extends string>({ tabs, active, onSelect }: ScreenTabsProps<K>) {
  return (
    <nav className="tabs" aria-label="Экраны">
      <div className="tabs__track" role="tablist">
        {tabs.map((tab, i) => (
          <button
            key={tab.key}
            type="button"
            role="tab"
            aria-selected={tab.key === active}
            className={`tabs__tab${tab.key === active ? ' tabs__tab--active' : ''}${tab.admin ? ' tabs__tab--admin' : ''}`}
            onClick={() => onSelect(tab.key)}
          >
            <span className="tabs__num">{String(i + 1).padStart(2, '0')}</span>
            <span className="tabs__text">
              <span className="tabs__title">{tab.title}</span>
              <span className="tabs__subtitle">{tab.subtitle}</span>
            </span>
          </button>
        ))}
      </div>
    </nav>
  )
}
