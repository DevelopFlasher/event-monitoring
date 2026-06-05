import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api, AuditEntry, Incident } from '../api';
import { useAuth } from '../auth';

const statuses = ['open', 'in_progress', 'resolved', 'closed'];

const actionLabels: Record<string, string> = {
  incident_created: 'Создание инцидента',
  incident_status_changed: 'Изменение статуса',
};

function formatDetails(details: Record<string, unknown>) {
  const entries = Object.entries(details).filter(([, value]) => value !== '');
  if (!entries.length) return '—';
  return entries.map(([key, value]) => `${key}: ${String(value)}`).join('; ');
}

export default function IncidentDetailPage() {
  const { id } = useParams();
  const { canUpdateIncidents } = useAuth();
  const [incident, setIncident] = useState<Incident | null>(null);
  const [audit, setAudit] = useState<AuditEntry[]>([]);
  const [newStatus, setNewStatus] = useState('');
  const [comment, setComment] = useState('');
  const [msg, setMsg] = useState('');

  const load = () => {
    if (!id) return;
    api.incident(Number(id)).then((i) => {
      setIncident(i);
      setNewStatus(i.status);
    });
    api.incidentAudit(Number(id)).then((r) => setAudit(r.items)).catch(console.error);
  };

  useEffect(() => {
    load();
  }, [id]);

  const saveStatus = async () => {
    if (!id || !newStatus) return;
    try {
      await api.updateIncidentStatus(Number(id), newStatus, comment);
      setMsg('Статус обновлен');
      setComment('');
      load();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : 'Ошибка');
    }
  };

  if (!incident) return <div className="center">Загрузка...</div>;

  return (
    <>
      <p>
        <Link to="/incidents">← К списку инцидентов</Link>
      </p>
      <div className="page-title">
        <div>
          <h2>Инцидент #{incident.id}</h2>
          <p className="page-subtitle">
            Карточка показывает исходное событие, правило анализа и историю обработки.
          </p>
        </div>
      </div>

      <dl className="detail-grid">
        <dt>Заголовок</dt>
        <dd>{incident.title}</dd>
        <dt>Описание</dt>
        <dd>{incident.description || '—'}</dd>
        <dt>Критичность</dt>
        <dd>
          <span className={`badge ${incident.severity}`}>{incident.severity}</span>
        </dd>
        <dt>Статус</dt>
        <dd>
          <span className={`badge ${incident.status}`}>{incident.status}</span>
        </dd>
        <dt>Источник</dt>
        <dd>{incident.source}</dd>
        <dt>Событие</dt>
        <dd>
          {incident.event_id ? (
            <Link to={`/events/${incident.event_id}`}>#{incident.event_id}</Link>
          ) : (
            '—'
          )}
        </dd>
        <dt>Правило</dt>
        <dd>{incident.rule_id ? `#${incident.rule_id}` : '—'}</dd>
        <dt>Создан</dt>
        <dd>{new Date(incident.created_at).toLocaleString()}</dd>
      </dl>

      {canUpdateIncidents ? (
        <section className="section panel">
          <h3>Обработка инцидента</h3>
          <div className="status-edit">
            <label>
              Статус
              <select value={newStatus} onChange={(e) => setNewStatus(e.target.value)}>
                {statuses.map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Комментарий
              <textarea
                value={comment}
                onChange={(e) => setComment(e.target.value)}
                placeholder="Например: инцидент взят в работу, причина уточняется"
              />
            </label>
            <div className="form-actions">
              <button type="button" onClick={saveStatus}>
                Сохранить
              </button>
              {msg && <span className={msg === 'Статус обновлен' ? 'success inline-message' : 'error inline-message'}>{msg}</span>}
            </div>
          </div>
        </section>
      ) : (
        <p className="muted-text section">
          Ваша роль позволяет просматривать инцидент и историю обработки без изменения статуса.
        </p>
      )}

      <section className="section">
        <h3>История действий</h3>
        <table>
          <thead>
            <tr>
              <th>Время</th>
              <th>Пользователь</th>
              <th>Действие</th>
              <th>Детали</th>
            </tr>
          </thead>
          <tbody>
            {audit.map((a) => (
              <tr key={a.id}>
                <td>{new Date(a.created_at).toLocaleString()}</td>
                <td>{a.user_email || 'system'}</td>
                <td>{actionLabels[a.action] || a.action}</td>
                <td>{formatDetails(a.details)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </>
  );
}
