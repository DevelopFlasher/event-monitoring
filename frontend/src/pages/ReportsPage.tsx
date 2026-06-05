export default function ReportsPage() {
  const grafanaUrl = import.meta.env.VITE_GRAFANA_URL || 'http://localhost:3002';

  return (
    <>
      <div className="page-title">
        <div>
          <h2>Отчеты и аналитика</h2>
          <p className="page-subtitle">
            Встроенный интерфейс используется для работы с событиями, инцидентами и правилами.
            Grafana показывает аналитические отчеты по данным из PostgreSQL.
          </p>
        </div>
      </div>

      <div className="card report-card">
        <p>
          <strong>Grafana:</strong>{' '}
          <a href={grafanaUrl} target="_blank" rel="noreferrer">
            {grafanaUrl}
          </a>
        </p>
        <p className="muted-text">
          Логин: <code>admin</code> / Пароль: <code>grafana</code>
        </p>
        <p className="muted-text">
          Dashboard: <strong>Event Monitoring Analytics</strong>
        </p>
        <p className="muted-text">Автообновление панели: каждые 10 секунд.</p>
        <button type="button" onClick={() => window.open(grafanaUrl, '_blank')}>
          Открыть Grafana
        </button>
      </div>

      <section className="section panel">
        <h3>Панели dashboard</h3>
        <ul className="report-list">
          <li>События по времени: динамика поступления событий.</li>
          <li>Инциденты по статусам: круговая диаграмма открытых, закрытых и обработанных инцидентов.</li>
          <li>Инциденты по критичности: круговая диаграмма high и critical.</li>
          <li>Источники событий: столбчатая диаграмма по сервисам-источникам.</li>
          <li>События по типам: столбчатая диаграмма по типам событий.</li>
        </ul>
      </section>
    </>
  );
}
