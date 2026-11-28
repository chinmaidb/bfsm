CREATE TABLE firm_profile (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    company_name TEXT NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    developed_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID REFERENCES app_users(id)
);

INSERT INTO firm_profile (id, company_name, address)
VALUES (1, 'BIG DEAL VENTURES PRIVATE LIMITED', 'Channagiri road, Holehonnur')
ON CONFLICT (id) DO NOTHING;

INSERT INTO role_permissions(role_id, permission)
SELECT r.id, p.permission FROM company_roles r
CROSS JOIN (VALUES ('firm_settings.update')) p(permission)
WHERE r.role_key = 'company_admin'
ON CONFLICT DO NOTHING;
