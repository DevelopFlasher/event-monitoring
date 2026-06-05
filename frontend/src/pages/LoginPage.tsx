import { FormEvent, useState } from 'react';
import { Navigate } from 'react-router-dom';
import { useAuth } from '../auth';

const demoAccounts = [
  { role: 'admin', email: 'admin@example.com', password: 'admin123' },
  { role: 'operator', email: 'operator@example.com', password: 'operator123' },
  { role: 'analyst', email: 'analyst@example.com', password: 'analyst123' },
];

export default function LoginPage() {
  const { user, login } = useAuth();
  const [email, setEmail] = useState('admin@example.com');
  const [password, setPassword] = useState('admin123');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  if (user) return <Navigate to="/" replace />;

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await login(email, password);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Ошибка входа');
    } finally {
      setLoading(false);
    }
  };

  const selectAccount = (account: (typeof demoAccounts)[number]) => {
    setEmail(account.email);
    setPassword(account.password);
  };

  return (
    <div className="login-page">
      <form className="login-box" onSubmit={onSubmit}>
        <h1>Мониторинг событий</h1>
        <p className="muted-text">
          Система анализа событий в распределенной информационной системе
        </p>
        {error && <div className="error">{error}</div>}
        <label>
          Email
          <input value={email} onChange={(e) => setEmail(e.target.value)} type="email" required />
        </label>
        <label>
          Пароль
          <input
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            type="password"
            required
          />
        </label>
        <button type="submit" disabled={loading}>
          {loading ? 'Вход...' : 'Войти'}
        </button>

        <div className="demo-accounts">
          {demoAccounts.map((account) => (
            <button
              key={account.role}
              type="button"
              className="secondary"
              onClick={() => selectAccount(account)}
            >
              {account.role}
            </button>
          ))}
        </div>
      </form>
    </div>
  );
}
