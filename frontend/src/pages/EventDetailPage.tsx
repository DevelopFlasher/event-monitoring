import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api, Event } from '../api';

export default function EventDetailPage() {
  const { id } = useParams();
  const [event, setEvent] = useState<Event | null>(null);

  useEffect(() => {
    if (id) api.event(Number(id)).then(setEvent).catch(console.error);
  }, [id]);

  if (!event) return <div className="center">Загрузка...</div>;

  return (
    <>
      <p>
        <Link to="/events">← К списку событий</Link>
      </p>
      <h2>Событие #{event.id}</h2>
      <dl className="detail-grid">
        <dt>Источник</dt>
        <dd>{event.source}</dd>
        <dt>Тип</dt>
        <dd>{event.event_type}</dd>
        <dt>Критичность</dt>
        <dd>
          <span className={`badge ${event.severity}`}>{event.severity}</span>
        </dd>
        <dt>Статус</dt>
        <dd>{event.status}</dd>
        <dt>Возникло</dt>
        <dd>{new Date(event.occurred_at).toLocaleString()}</dd>
        <dt>Получено</dt>
        <dd>{new Date(event.received_at).toLocaleString()}</dd>
      </dl>
      <section className="section">
        <h3>Payload (JSON)</h3>
        <pre className="json-block">{JSON.stringify(event.payload, null, 2)}</pre>
      </section>
    </>
  );
}
