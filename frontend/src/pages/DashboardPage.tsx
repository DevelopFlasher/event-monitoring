import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, DashboardSummary } from '../api';

export default function DashboardPage() {
  const [data, setData] = useState<DashboardSummary | null>(null);
  const [error, setError] = useState('');
  const [updatedAt, setUpdatedAt] = useState<Date | null>(null);

  const load = () => {
    api
      .dashboard()
      .then((summary) => {
        setData(summary);
        setUpdatedAt(new Date());
        setError('');
      })
      .catch((e) => setError(e.message));
  };

  useEffect(() => {
    load();
    const timer = window.setInterval(load, 10000);
    return () => window.clearInterval(timer);
  }, []);

  if (error) return <div className="error">{error}</div>;
  if (!data) return <div className="center">Загрузка панели мониторинга...</div>;

  return (
    <>
      <div className="page-title">
        <div>
          <h2>Панель мониторинга</h2>
          <p className="page-subtitle">
            Сводка по поступающим событиям и созданным инцидентам. Данные обновляются каждые 10 секунд.
          </p>
        </div>
        <div className="title-actions">
          {updatedAt && <span className="muted-text">Обновлено: {updatedAt.toLocaleTimeString()}</span>}
          <button type="button" className="secondary" onClick={load}>
            Обновить
          </button>
        </div>
      </div>

      <div className="cards">
        <div className="card">
          <div className="label">Всего событий</div>
          <div className="value">{data.events_total}</div>
        </div>
        <div className="card">
          <div className="label">Событий сегодня</div>
          <div className="value">{data.events_today}</div>
        </div>
        <div className="card">
          <div className="label">Открытых инцидентов</div>
          <div className="value">{data.incidents_open}</div>
        </div>
        <div className="card">
          <div className="label">Всего инцидентов</div>
          <div className="value">{data.incidents_total}</div>
        </div>
      </div>

      <div className="two-col">
        <section className="section">
          <h3>Последние события</h3>
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Источник</th>
                <th>Тип</th>
                <th>Статус</th>
              </tr>
            </thead>
            <tbody>
              {data.recent_events?.map((event) => (
                <tr key={event.id}>
                  <td>
                    <Link to={`/events/${event.id}`}>{event.id}</Link>
                  </td>
                  <td>{event.source}</td>
                  <td>{event.event_type}</td>
                  <td>
                    <span className={`badge ${event.status}`}>{event.status}</span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
        <section className="section">
          <h3>Последние инциденты</h3>
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Заголовок</th>
                <th>Статус</th>
              </tr>
            </thead>
            <tbody>
              {data.recent_incidents?.map((incident) => (
                <tr key={incident.id}>
                  <td>
                    <Link to={`/incidents/${incident.id}`}>{incident.id}</Link>
                  </td>
                  <td>{incident.title}</td>
                  <td>
                    <span className={`badge ${incident.status}`}>{incident.status}</span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      </div>
    </>
  );
}
