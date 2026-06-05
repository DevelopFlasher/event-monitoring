import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, Incident } from '../api';

const statuses = ['open', 'in_progress', 'resolved', 'closed'];

export default function IncidentsPage() {
  const [items, setItems] = useState<Incident[]>([]);
  const [status, setStatus] = useState('');
  const [severity, setSeverity] = useState('');
  const [source, setSource] = useState('');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');

  const statusCounts = useMemo(
    () =>
      statuses.reduce<Record<string, number>>((acc, current) => {
        acc[current] = items.filter((incident) => incident.status === current).length;
        return acc;
      }, {}),
    [items],
  );

  const load = () => {
    const params = new URLSearchParams();
    if (status) params.set('status', status);
    if (severity) params.set('severity', severity);
    if (source) params.set('source', source);
    if (from) params.set('from', new Date(from).toISOString());
    if (to) params.set('to', new Date(to).toISOString());
    api.incidents(params).then((r) => setItems(r.items)).catch(console.error);
  };

  const resetFilters = () => {
    setStatus('');
    setSeverity('');
    setSource('');
    setFrom('');
    setTo('');
    api.incidents(new URLSearchParams()).then((r) => setItems(r.items)).catch(console.error);
  };

  useEffect(() => {
    load();
  }, []);

  return (
    <>
      <div className="page-title">
        <div>
          <h2>Инциденты</h2>
          <p className="page-subtitle">
            Проблемные события, выделенные системой по правилам анализа.
          </p>
        </div>
      </div>

      <div className="status-summary">
        {statuses.map((value) => (
          <div className="status-card" key={value}>
            <span className={`badge ${value}`}>{value}</span>
            <strong>{statusCounts[value] || 0}</strong>
          </div>
        ))}
      </div>

      <div className="filters">
        <select value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">Статус</option>
          {statuses.map((value) => (
            <option key={value} value={value}>
              {value}
            </option>
          ))}
        </select>
        <select value={severity} onChange={(e) => setSeverity(e.target.value)}>
          <option value="">Критичность</option>
          <option value="high">high</option>
          <option value="critical">critical</option>
        </select>
        <input placeholder="Источник" value={source} onChange={(e) => setSource(e.target.value)} />
        <label className="inline-filter">
          С даты
          <input type="datetime-local" value={from} onChange={(e) => setFrom(e.target.value)} />
        </label>
        <label className="inline-filter">
          По дату
          <input type="datetime-local" value={to} onChange={(e) => setTo(e.target.value)} />
        </label>
        <button type="button" onClick={load}>
          Применить
        </button>
        <button type="button" className="secondary" onClick={resetFilters}>
          Сбросить
        </button>
      </div>

      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Заголовок</th>
            <th>Критичность</th>
            <th>Статус</th>
            <th>Источник</th>
            <th>Создан</th>
          </tr>
        </thead>
        <tbody>
          {items.map((incident) => (
            <tr key={incident.id}>
              <td>
                <Link to={`/incidents/${incident.id}`}>{incident.id}</Link>
              </td>
              <td>{incident.title}</td>
              <td>
                <span className={`badge ${incident.severity}`}>{incident.severity}</span>
              </td>
              <td>
                <span className={`badge ${incident.status}`}>{incident.status}</span>
              </td>
              <td>{incident.source}</td>
              <td>{new Date(incident.created_at).toLocaleString()}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </>
  );
}
