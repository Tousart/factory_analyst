import { ClearLogPanel } from './admin/ClearLogPanel'
import { DeleteCellPanel } from './admin/DeleteCellPanel'
import { ReloadPanel } from './admin/ReloadPanel'
import { SendCellPanel } from './admin/SendCellPanel'

// Админский экран: лента служебных функций сервиса.
export function AdminScreen() {
  return (
    <div className="screen">
      <div className="banner">
        <span className="banner__tag">ADMIN</span>
        Служебные функции. Изменения применяются сразу к рабочей БД сервиса.
      </div>
      <SendCellPanel />
      <DeleteCellPanel />
      <ClearLogPanel />
      <ReloadPanel />
    </div>
  )
}
