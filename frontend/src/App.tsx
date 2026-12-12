import { useState } from 'react'
import { ScreenTabs, type ScreenTab } from './components/ScreenTabs'
import { AdminScreen } from './screens/AdminScreen'
import { CellScreen } from './screens/CellScreen'
import { LogScreen } from './screens/LogScreen'

type ScreenKey = 'cell' | 'log' | 'admin'

// Экраны в порядке ленты. Новый экран — строка здесь и ветка в render ниже.
const SCREENS: ScreenTab<ScreenKey>[] = [
  { key: 'cell', title: 'Ячейка', subtitle: 'Статус по cell_id' },
  { key: 'log', title: 'Журнал', subtitle: 'События сервиса' },
  { key: 'admin', title: 'Администрирование', subtitle: 'Служебные функции', admin: true },
]

export function App() {
  const [screen, setScreen] = useState<ScreenKey>('cell')

  return (
    <div className="app">
      <header className="topbar">
        <div className="topbar__brand">
          <span className="topbar__mark">FA</span>
          <div>
            <div className="topbar__title">ИАС участка комплектации</div>
            <div className="topbar__subtitle">Мониторинг параметров Li-ion ячеек</div>
          </div>
        </div>
      </header>
      <div className="hazard" aria-hidden="true" />
      <ScreenTabs tabs={SCREENS} active={screen} onSelect={setScreen} />

      <main className="main">
        {screen === 'cell' && <CellScreen />}
        {screen === 'log' && <LogScreen />}
        {screen === 'admin' && <AdminScreen />}
      </main>
    </div>
  )
}
