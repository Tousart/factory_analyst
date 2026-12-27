import { ALERT_STATE_LABELS } from '../../api/labels'
import type { AlertRule } from '../../api/types'
import { formatDateTime } from '../../components/DateTimeInput'
import { Notice } from '../../components/Notice'
import { Panel } from '../../components/Panel'
import { useAlertRules } from './useAlertRules'

// Окно алертов: все правила Prometheus и их текущее состояние. Обновляется само, от фильтров журнала не зависит.
export function AlertsPanel() {
  const { rules, failed } = useAlertRules()

  return (
    <Panel index="03" title="Алерты" endpoint="обновляются сами">
      {failed && <Notice kind="error">Prometheus недоступен, состояние алертов неизвестно</Notice>}
      {!failed && !rules && <p className="hint">Загрузка…</p>}
      {rules?.length === 0 && <p className="hint">Правил алертов нет.</p>}
      {rules && rules.length > 0 && (
        <ul className="alerts">
          {rules.map((rule) => (
            <AlertItem key={rule.name} rule={rule} />
          ))}
        </ul>
      )}
    </Panel>
  )
}

function AlertItem({ rule }: { rule: AlertRule }) {
  // Правило, которое Prometheus не смог вычислить, остаётся в прежнем состоянии: верить ему нельзя.
  const state = rule.health === 'err' ? 'unknown' : rule.state

  return (
    <li className={`alerts__item alerts__item--${state}`}>
      <div className="alerts__head">
        <span className="alerts__title">{rule.annotations.summary ?? rule.name}</span>
        <span className="alerts__state">{ALERT_STATE_LABELS[state]}</span>
      </div>
      {/* Описание есть только у активных алертов: в самом правиле это шаблон без значений. */}
      {state !== 'unknown' &&
        rule.alerts.map((alert) => (
          <div key={JSON.stringify(alert.labels)} className="alerts__details">
            {alert.annotations.description && <div>{alert.annotations.description}</div>}
            <div className="hint">
              Условие выполняется с <span className="mono">{formatDateTime(new Date(alert.activeAt))}</span>
            </div>
          </div>
        ))}
    </li>
  )
}
