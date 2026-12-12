import { reloadReference } from '../../api/client'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'

export function ReloadPanel() {
  const { run, pending, done, error } = useAction(reloadReference)

  return (
    <Panel
      index="04"
      title="Перечитать справочники"
      endpoint="POST /admin/reload"
      description="Сервис заново загружает модели ячеек и допуски из БД в кэш. Нужно после ручного изменения справочников. При нескольких экземплярах сервиса перечитывается только тот, на который попал запрос."
    >
      <div className="row">
        <button className="btn btn--primary" type="button" onClick={() => run()} disabled={pending}>
          {pending ? 'Загрузка…' : 'Перечитать'}
        </button>
      </div>
      {error && <Notice kind="error">{error}</Notice>}
      {done && <Notice kind="ok">Справочники перечитаны.</Notice>}
    </Panel>
  )
}
