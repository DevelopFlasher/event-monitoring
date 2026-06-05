import { NavLink } from 'react-router-dom';
import { useAuth } from '../auth';

export default function Layout({ children }: { children: React.ReactNode }) {
  const { user, logout, isAdmin, canViewAudit } = useAuth();

  return (
    <div className="layout">
      <aside className="sidebar">
        <h1>Event Monitor</h1>
        <nav>
          <NavLink to="/" end>Панель мониторинга</NavLink>
          <NavLink to="/events">События</NavLink>
          <NavLink to="/incidents">Инциденты</NavLink>
          <NavLink to="/rules">Правила</NavLink>
          {canViewAudit && <NavLink to="/audit">Журнал действий</NavLink>}
          <NavLink to="/reports">Отчеты / Grafana</NavLink>
        </nav>
      </aside>
      <main className="main">
        <div className="header-bar">
          <div />
          <div className="user-info">
            {user?.email} ({user?.role})
            {isAdmin && ' · admin'}
            {' · '}
            <button type="button" className="secondary" onClick={logout}>
              Выйти
            </button>
          </div>
        </div>
        {children}
      </main>
    </div>
  );
}
