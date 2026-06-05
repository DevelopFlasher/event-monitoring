import { useEffect, useState } from 'react';
import { api, AnalysisRule } from '../api';
import { useAuth } from '../auth';

type ConditionDraft = {
  field: string;
  operator: string;
  value: string;
};

type RuleForm = {
  id?: number;
  name: string;
  description: string;
  event_type: string;
  severity: string;
  incident_severity: string;
  is_active: boolean;
  conditions: ConditionDraft[];
};

const emptyForm: RuleForm = {
  name: '',
  description: '',
  event_type: '',
  severity: '',
  incident_severity: 'high',
  is_active: true,
  conditions: [{ field: 'event_type', operator: 'equals', value: 'timeout' }],
};

const eventTypes = ['', 'timeout', 'error', 'auth_failure', 'rate_limit', 'degraded', 'connection_refused'];
const severities = ['', 'low', 'medium', 'high', 'critical'];
const incidentSeverities = ['high', 'critical'];
const operators = ['equals', 'not_equals', 'greater_than', 'less_than', 'contains'];

function parseConditionValue(value: string) {
  const trimmed = value.trim();
  if (trimmed === '') return '';
  const numeric = Number(trimmed);
  return Number.isNaN(numeric) ? trimmed : numeric;
}

function toForm(rule: AnalysisRule): RuleForm {
  return {
    id: rule.id,
    name: rule.name,
    description: rule.description || '',
    event_type: rule.event_type || '',
    severity: rule.severity || '',
    incident_severity: rule.incident_severity,
    is_active: rule.is_active,
    conditions: rule.conditions.length
      ? rule.conditions.map((condition) => ({
          field: condition.field,
          operator: condition.operator,
          value: String(condition.value ?? ''),
        }))
      : [{ field: 'event_type', operator: 'equals', value: '' }],
  };
}

export default function RulesPage() {
  const { isAdmin } = useAuth();
  const [items, setItems] = useState<AnalysisRule[]>([]);
  const [selected, setSelected] = useState<AnalysisRule | null>(null);
  const [form, setForm] = useState<RuleForm>(emptyForm);
  const [showForm, setShowForm] = useState(false);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');

  const load = () => api.rules().then((r) => setItems(r.items)).catch(console.error);

  useEffect(() => {
    load();
  }, []);

  const updateCondition = (index: number, patch: Partial<ConditionDraft>) => {
    setForm((current) => ({
      ...current,
      conditions: current.conditions.map((condition, i) =>
        i === index ? { ...condition, ...patch } : condition,
      ),
    }));
  };

  const addCondition = () => {
    setForm((current) => ({
      ...current,
      conditions: [
        ...current.conditions,
        { field: 'payload.duration_ms', operator: 'greater_than', value: '3000' },
      ],
    }));
  };

  const removeCondition = (index: number) => {
    setForm((current) => ({
      ...current,
      conditions: current.conditions.filter((_, i) => i !== index),
    }));
  };

  const startCreate = () => {
    setSelected(null);
    setForm({ ...emptyForm, conditions: [...emptyForm.conditions] });
    setShowForm(true);
    setMessage('');
    setError('');
  };

  const startEdit = (rule: AnalysisRule) => {
    setSelected(rule);
    setForm(toForm(rule));
    setShowForm(isAdmin);
    setMessage('');
    setError('');
  };

  const closeForm = () => {
    setShowForm(false);
    setSelected(null);
    setForm({ ...emptyForm, conditions: [...emptyForm.conditions] });
    setError('');
  };

  const saveRule = async () => {
    setMessage('');
    setError('');

    if (!form.name.trim()) {
      setError('Укажите название правила');
      return;
    }
    if (form.conditions.some((condition) => !condition.field.trim() || !condition.operator.trim())) {
      setError('Заполните поля и операторы во всех условиях');
      return;
    }

    const body = {
      name: form.name.trim(),
      description: form.description.trim(),
      event_type: form.event_type || null,
      severity: form.severity || null,
      incident_severity: form.incident_severity,
      is_active: form.is_active,
      conditions: form.conditions.map((condition) => ({
        field: condition.field.trim(),
        operator: condition.operator,
        value: parseConditionValue(condition.value),
      })),
    };

    try {
      if (form.id) {
        await api.updateRule(form.id, body);
        setMessage('Правило обновлено');
      } else {
        await api.createRule(body);
        setMessage('Правило создано');
      }
      await load();
      setForm({ ...emptyForm, conditions: [...emptyForm.conditions] });
      setSelected(null);
      setShowForm(false);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Не удалось сохранить правило');
    }
  };

  return (
    <>
      <div className="page-title">
        <div>
          <h2>Правила анализа</h2>
          <p className="page-subtitle">
            Правила определяют, какие события превращаются в инциденты. В дипломном сценарии
            инциденты создаются только с критичностью high или critical.
          </p>
        </div>
        {isAdmin && (
          <button type="button" onClick={startCreate}>
            Новое правило
          </button>
        )}
      </div>

      {message && <div className="success">{message}</div>}
      {error && <div className="error">{error}</div>}

      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Название</th>
            <th>Тип события</th>
            <th>Критичность события</th>
            <th>Критичность инцидента</th>
            <th>Активно</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {items.map((rule) => (
            <tr key={rule.id}>
              <td>{rule.id}</td>
              <td>{rule.name}</td>
              <td>{rule.event_type || 'любой'}</td>
              <td>{rule.severity || 'любая'}</td>
              <td>
                <span className={`badge ${rule.incident_severity}`}>{rule.incident_severity}</span>
              </td>
              <td>{rule.is_active ? 'да' : 'нет'}</td>
              <td>
                <button type="button" className="secondary" onClick={() => startEdit(rule)}>
                  {isAdmin ? 'Изменить' : 'Подробнее'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {isAdmin && showForm && (
        <section className="section panel">
          <div className="section-header">
            <div>
              <h3>{form.id ? `Редактирование правила #${form.id}` : 'Создание правила'}</h3>
              <p className="muted-text">
                Заполните условия: если событие подходит под правило, обработчик создаст инцидент
                выбранной критичности.
              </p>
            </div>
            <button type="button" className="secondary" onClick={closeForm}>
              Закрыть
            </button>
          </div>

          <div className="rule-form">
            <label>
              Название
              <input
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder="Payment timeout critical"
              />
            </label>
            <label>
              Описание
              <textarea
                value={form.description}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
                placeholder="Создавать инцидент при превышении времени ответа"
              />
            </label>
            <label>
              Тип события
              <select value={form.event_type} onChange={(e) => setForm({ ...form, event_type: e.target.value })}>
                {eventTypes.map((value) => (
                  <option key={value || 'any'} value={value}>
                    {value || 'любой'}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Критичность события
              <select value={form.severity} onChange={(e) => setForm({ ...form, severity: e.target.value })}>
                {severities.map((value) => (
                  <option key={value || 'any'} value={value}>
                    {value || 'любая'}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Критичность инцидента
              <select
                value={form.incident_severity}
                onChange={(e) => setForm({ ...form, incident_severity: e.target.value })}
              >
                {incidentSeverities.map((value) => (
                  <option key={value} value={value}>
                    {value}
                  </option>
                ))}
              </select>
            </label>
            <label className="checkbox-label">
              <input
                type="checkbox"
                checked={form.is_active}
                onChange={(e) => setForm({ ...form, is_active: e.target.checked })}
              />
              Активно
            </label>
          </div>

          <div className="conditions-header">
            <h4>Условия</h4>
            <button type="button" className="secondary" onClick={addCondition}>
              Добавить условие
            </button>
          </div>

          <div className="conditions-list">
            {form.conditions.map((condition, index) => (
              <div className="condition-row" key={`${condition.field}-${index}`}>
                <input
                  value={condition.field}
                  onChange={(e) => updateCondition(index, { field: e.target.value })}
                  placeholder="payload.duration_ms"
                />
                <select value={condition.operator} onChange={(e) => updateCondition(index, { operator: e.target.value })}>
                  {operators.map((operator) => (
                    <option key={operator} value={operator}>
                      {operator}
                    </option>
                  ))}
                </select>
                <input
                  value={condition.value}
                  onChange={(e) => updateCondition(index, { value: e.target.value })}
                  placeholder="3000"
                />
                <button
                  type="button"
                  className="secondary"
                  onClick={() => removeCondition(index)}
                  disabled={form.conditions.length === 1}
                >
                  Удалить
                </button>
              </div>
            ))}
          </div>

          <div className="form-actions">
            <button type="button" onClick={saveRule}>
              {form.id ? 'Сохранить' : 'Создать'}
            </button>
            <button type="button" className="secondary" onClick={startCreate}>
              Очистить
            </button>
          </div>

          <h4>Предпросмотр условий</h4>
          <pre className="json-block">
            {JSON.stringify(
              form.conditions.map((condition) => ({
                ...condition,
                value: parseConditionValue(condition.value),
              })),
              null,
              2,
            )}
          </pre>
        </section>
      )}

      {!isAdmin && (
        <p className="muted-text section">
          Создание и изменение правил доступно только пользователю с ролью admin.
        </p>
      )}

      {!isAdmin && selected && (
        <section className="section panel">
          <h3>{selected.name}</h3>
          <p className="muted-text">{selected.description}</p>
          <h4>Условия</h4>
          <pre className="json-block">{JSON.stringify(selected.conditions, null, 2)}</pre>
        </section>
      )}
    </>
  );
}
