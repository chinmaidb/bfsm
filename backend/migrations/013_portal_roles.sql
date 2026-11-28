-- Keep account identity (account_type) separate from the permission bundle
-- (company_role_id), while assigning every portal account a managed role.
INSERT INTO company_roles(role_key, name, description)
VALUES
    ('promoter', 'Promoter', 'Portal permissions for promoter accounts'),
    ('member', 'Member', 'Portal permissions for member accounts')
ON CONFLICT (role_key) DO UPDATE
SET name = EXCLUDED.name, description = EXCLUDED.description, active = TRUE, updated_at = now();

INSERT INTO role_permissions(role_id, permission)
SELECT r.id, p.permission
FROM company_roles r
JOIN (VALUES
    ('promoter', 'dashboard.read'),
    ('promoter', 'members.read'), ('promoter', 'members.create'),
    ('promoter', 'enrollments.read'), ('promoter', 'enrollments.create'),
    ('promoter', 'payments.read'), ('promoter', 'payments.create'),
    ('promoter', 'incentives.read'),
    ('member', 'dashboard.read'), ('member', 'enrollments.read'),
    ('member', 'enrollments.frequency.update'), ('member', 'payments.read')
) AS p(role_key, permission) ON p.role_key = r.role_key
ON CONFLICT (role_id, permission) DO NOTHING;

UPDATE app_users u
SET company_role_id = r.id
FROM company_roles r
WHERE r.role_key = u.account_type
  AND u.account_type IN ('promoter', 'member');

ALTER TABLE app_users DROP CONSTRAINT app_users_company_role_check;
ALTER TABLE app_users ADD CONSTRAINT app_users_company_role_check
    CHECK (company_role_id IS NOT NULL);
