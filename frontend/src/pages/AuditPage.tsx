import { useEffect, useState } from 'react';
import { api, AuditEntry } from '../api';
import { useAuth } from '../auth';

const actionLabels: Record<string, string> = {
  user_login: 'Вход в систему',
  incident_created: 'Создание инцидента',
  incident_status_changed: 'Изменение статуса инцидента',
  rule_created: 'Создание правила',
  rule_updated: 'Изменение правила',
};

function formatDetails(details: Record<string, unknown>) {
  const entries = Object.entries(details).filter(([, value]) => value !== '');
  if (!entries.length) return '—';
  return entries.map(([key, value]) => `${key}: ${String(value)}`).join('; ');
}

export default function AuditPage() {
  const { canViewAudit } = useAuth();
  const [items, setItems] = useState<AuditEntry[]>([]);
  const [error, setError] = useState('');

  const load = () => {
    api
      .audit()
      .then((r) => {
        setItems(r.items);
        setError('');
      })
      .catch((e) => setError(e instanceof Error ? e.message : 'Не удалось загрузить журнал'));
  };

  useEffect(() => {
    if (canViewAudit) load();
  }, [canViewAudit]);

  if (!canViewAudit) {
    return <div className="error">У вашей роли нет доступа к журналу действий.</div>;
  }

  return (
    <>
      <div className="page-title">
        <div>
          <h2>Журнал действий</h2>
          <p className="page-subtitle">
            История значимых операций пользователей: входы, создание инцидентов,
            изменение статусов и настройка правил анализа.
          </p>
        </div>
        <button type="button" className="secondary" onClick={load}>
          Обновить
        </button>
      </div>

      {error && <div className="error">{error}</div>}

      <table>
        <thead>
          <tr>
            <th>Время</th>
            <th>Пользователь</th>
            <th>Действие</th>
            <th>Объект</th>
            <th>Детали</th>
          </tr>
        </thead>
        <tbody>
          {items.map((entry) => (
            <tr key={entry.id}>
              <td>{new Date(entry.created_at).toLocaleString()}</td>
              <td>{entry.user_email || 'system'}</td>
              <td>{actionLabels[entry.action] || entry.action}</td>
              <td>
                {entry.entity_type || '—'}
                {entry.entity_id ? ` #${entry.entity_id}` : ''}
              </td>
              <td>{formatDetails(entry.details)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </>
  );
}
