import { useState, type FormEvent } from 'react'
import { deleteCell } from '../../api/client'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAction } from '../../hooks/useAction'
import { isId } from '../../validation'

export function DeleteCellPanel() {
  const [cellId, setCellId] = useState('')
  const [deletedId, setDeletedId] = useState('')
  const { run, pending, done, error } = useAction(deleteCell)

  const valid = isId(cellId)

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (!valid || !window.confirm(`Удалить карточку ячейки #${cellId} и все её показатели?`)) return
    setDeletedId(cellId)
    run(cellId)
  }

  return (
    <Panel
      index="03"
      title="Удаление ячейки"
      endpoint="POST /v1/admin/cell/delete"
      description="Ручка для тестирования: удаляет карточку ячейки и все её показатели. Журнал событий и алерты не меняются. Удаление несуществующей ячейки не считается ошибкой."
    >
      <form className="row" onSubmit={onSubmit}>
        <label className="field field--grow">
          <span className="field__label">ID ячейки (cell_id)</span>
          <input
            className="input"
            inputMode="numeric"
            value={cellId}
            onChange={(e) => setCellId(e.target.value.trim())}
          />
        </label>
        <button className="btn btn--danger" type="submit" disabled={!valid || pending}>
          {pending ? 'Удаление…' : 'Удалить'}
        </button>
      </form>
      {cellId !== '' && !valid && <p className="hint hint--warn">ID — целое положительное число.</p>}
      {error && <Notice kind="error">{error}</Notice>}
      {done && <Notice kind="ok">{`Ячейка #${deletedId} удалена.`}</Notice>}
    </Panel>
  )
}
