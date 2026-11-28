-- Grant upcoming collection visibility to company administrators and promoters.
-- Other company roles can receive this permission through the role editor.
CREATE INDEX IF NOT EXISTS payments_enrollment_date_idx ON payments(enrollment_id, paid_at DESC);

INSERT INTO role_permissions(role_id, permission)
SELECT id, 'collections.schedule.read'
FROM company_roles
WHERE role_key IN ('company_admin', 'promoter')
ON CONFLICT (role_id, permission) DO NOTHING;
