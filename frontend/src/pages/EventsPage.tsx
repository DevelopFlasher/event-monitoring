import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, Event } from '../api';

export default function EventsPage() {
  const [items, setItems] = useState<Event[]>([]);
  const [source, setSource] = useState('');
  const [eventType, setEventType] = useState('');
  const [severity, setSeverity] = useState('');
  const [status, setStatus] = useState('');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');

  const load = () => {
    const params = new URLSearchParams();
    if (source) params.set('source', source);
    if (eventType) params.set('event_type', eventType);
    if (severity) params.set('severity', severity);
    if (status) params.set('status', status);
    if (from) params.set('from', new Date(from).toISOString());
    if (to) params.set('to', new Date(to).toISOString());
    api.events(params).then((r) => setItems(r.items)).catch(console.error);
  };

  const resetFilters = () => {
    setSource('');
    setEventType('');
    setSeverity('');
    setStatus('');
    setFrom('');
    setTo('');
    api.events(new URLSearchParams()).then((r) => setItems(r.items)).catch(console.error);
  };

  useEffect(() => {
    load();
  }, []);

  return (
    <>
      <div className="page-title">
        <div>
          <h2>События</h2>
          <p className="page-subtitle">
            Поток технических событий, принятых системой и обработанных через Kafka.
          </p>
        </div>
      </div>

      <div className="filters">
        <input placeholder="Источник" value={source} onChange={(e) => setSource(e.target.value)} />
        <input placeholder="Тип" value={eventType} onChange={(e) => setEventType(e.target.value)} />
        <select value={severity} onChange={(e) => setSeverity(e.target.value)}>
          <option value="">Критичность</option>
          <option value="low">low</option>
          <option value="medium">medium</option>
          <option value="high">high</option>
          <option value="critical">critical</option>
        </select>
        <select value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">Статус</option>
          <option value="new">new</option>
          <option value="processed">processed</option>
          <option value="incident_created">incident_created</option>
          <option value="ignored">ignored</option>
        </select>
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
            <th>Источник</th>
            <th>Тип</th>
            <th>Критичность</th>
            <th>Статус</th>
            <th>Время</th>
          </tr>
        </thead>
        <tbody>
          {items.map((event) => (
            <tr key={event.id}>
              <td>
                <Link to={`/events/${event.id}`}>{event.id}</Link>
              </td>
              <td>{event.source}</td>
              <td>{event.event_type}</td>
              <td>
                <span className={`badge ${event.severity}`}>{event.severity}</span>
              </td>
              <td>
                <span className={`badge ${event.status}`}>{event.status}</span>
              </td>
              <td>{new Date(event.occurred_at).toLocaleString()}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </>
  );
}
