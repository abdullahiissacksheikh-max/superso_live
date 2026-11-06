CREATE TABLE IF NOT EXISTS admin_developer_login_policy (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ,
    updated_by UUID REFERENCES admins(id)
);

INSERT INTO admin_developer_login_policy (singleton) VALUES (TRUE)
ON CONFLICT (singleton) DO NOTHING;
