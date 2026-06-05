-- Seed reference data and demo users

INSERT INTO roles (name) VALUES ('admin'), ('analyst'), ('operator');

-- Passwords set to Go bcrypt on api-service startup (admin123 / analyst123 / operator123)
INSERT INTO users (email, password_hash, role_id) VALUES
(
    'admin@example.com',
    '$2a$10$X23cOiXL2TZ11q301oKfOuF8UX/WghA924f63oLcQVpL2M/zlrzxG',
    (SELECT id FROM roles WHERE name = 'admin')
),
(
    'analyst@example.com',
    '$2a$10$1U5Ult45nXbXCZB/7z/5uec4J1VgWHbxPZsmkbAq.N86imOki9BY2',
    (SELECT id FROM roles WHERE name = 'analyst')
),
(
    'operator@example.com',
    '$2a$10$1U5Ult45nXbXCZB/7z/5uec4J1VgWHbxPZsmkbAq.N86imOki9BY2',
    (SELECT id FROM roles WHERE name = 'operator')
);

INSERT INTO severity_levels (name, sort_order) VALUES
    ('low', 1),
    ('medium', 2),
    ('high', 3),
    ('critical', 4);

INSERT INTO event_sources (name, description) VALUES
    ('payment-service', 'Payment processing service'),
    ('auth-service', 'Authentication service'),
    ('inventory-service', 'Inventory management'),
    ('notification-service', 'Notification delivery'),
    ('api-gateway', 'API gateway');

INSERT INTO event_types (name, description) VALUES
    ('timeout', 'Operation timeout'),
    ('error', 'General error'),
    ('auth_failure', 'Authentication failure'),
    ('rate_limit', 'Rate limit exceeded'),
    ('degraded', 'Service degraded'),
    ('connection_refused', 'Connection refused');

INSERT INTO analysis_rules (name, description, event_type, severity, conditions, incident_severity, is_active) VALUES
(
    'Payment timeout critical',
    'Create incident when payment timeout exceeds threshold',
    'timeout',
    NULL,
    '[
        {"field": "event_type", "operator": "equals", "value": "timeout"},
        {"field": "payload.duration_ms", "operator": "greater_than", "value": 3000}
    ]'::jsonb,
    'critical',
    true
),
(
    'Auth failure high',
    'Incident on repeated auth failures',
    'auth_failure',
    NULL,
    '[
        {"field": "event_type", "operator": "equals", "value": "auth_failure"},
        {"field": "payload.attempt_count", "operator": "greater_than", "value": 3}
    ]'::jsonb,
    'high',
    true
),
(
    'Critical severity events',
    'Any event marked critical creates incident',
    NULL,
    'critical',
    '[
        {"field": "severity", "operator": "equals", "value": "critical"}
    ]'::jsonb,
    'critical',
    true
),
(
    'Rate limit warning',
    'Rate limit with high request count',
    'rate_limit',
    NULL,
    '[
        {"field": "event_type", "operator": "equals", "value": "rate_limit"},
        {"field": "payload.requests_per_min", "operator": "greater_than", "value": 100}
    ]'::jsonb,
    'high',
    true
);

-- Demo events for initial dashboard
INSERT INTO events (source, event_type, severity, occurred_at, payload, status, processed_at) VALUES
(
    'payment-service',
    'timeout',
    'critical',
    NOW() - INTERVAL '2 hours',
    '{"operation": "create_payment", "request_id": "demo-001", "duration_ms": 15000, "threshold_ms": 3000, "message": "payment provider response timeout"}'::jsonb,
    'incident_created',
    NOW() - INTERVAL '2 hours'
),
(
    'auth-service',
    'auth_failure',
    'high',
    NOW() - INTERVAL '1 hour',
    '{"user": "demo@example.com", "attempt_count": 5, "ip": "10.0.0.1"}'::jsonb,
    'processed',
    NOW() - INTERVAL '1 hour'
),
(
    'api-gateway',
    'rate_limit',
    'medium',
    NOW() - INTERVAL '30 minutes',
    '{"endpoint": "/api/v1/orders", "requests_per_min": 150}'::jsonb,
    'new',
    NULL
);

INSERT INTO incidents (event_id, rule_id, title, description, severity, status, source, created_at) VALUES
(
    1,
    1,
    'Payment timeout: create_payment',
    'Rule matched: duration_ms > 3000. payment provider response timeout',
    'critical',
    'open',
    'payment-service',
    NOW() - INTERVAL '2 hours'
);

INSERT INTO audit_log (user_email, action, entity_type, entity_id, details) VALUES
(
    'system',
    'incident_created',
    'incident',
    1,
    '{"rule_id": 1, "event_id": 1, "rule_name": "Payment timeout critical"}'::jsonb
);
