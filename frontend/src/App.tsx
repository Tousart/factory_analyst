import { useState } from 'react'
import { ScreenTabs, type ScreenTab } from './components/ScreenTabs'
import { AdminScreen } from './screens/AdminScreen'
import { BatchScreen } from './screens/BatchScreen'
import { CellScreen } from './screens/CellScreen'
import { LogScreen } from './screens/LogScreen'

type ScreenKey = 'cell' | 'batch' | 'log' | 'admin'

// Экраны в порядке ленты. Новый экран — строка здесь и блок в render ниже.
const SCREENS: ScreenTab<ScreenKey>[] = [
  { key: 'cell', title: 'Ячейки', subtitle: 'Карточки и статус' },
  { key: 'batch', title: 'Партии', subtitle: 'Ячейки по статусам' },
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
            <div className="topbar__subtitle">Мониторинг параметров литий-ионных ячеек</div>
          </div>
        </div>
      </header>
      <div className="hazard" aria-hidden="true" />
      <ScreenTabs tabs={SCREENS} active={screen} onSelect={setScreen} />

      <main className="main">
        {/* Все экраны остаются на странице, неактивные скрыты: так при переключении не теряется их состояние. */}
        <div hidden={screen !== 'cell'}>
          <CellScreen />
        </div>
        <div hidden={screen !== 'batch'}>
          <BatchScreen />
        </div>
        <div hidden={screen !== 'log'}>
          <LogScreen />
        </div>
        <div hidden={screen !== 'admin'}>
          <AdminScreen />
        </div>
      </main>
    </div>
  )
}
