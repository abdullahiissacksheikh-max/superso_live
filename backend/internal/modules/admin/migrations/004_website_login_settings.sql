-- The platform has one developer login presentation. Keep editable and live
-- snapshots separate so saving a draft cannot change the public login page.
CREATE TABLE IF NOT EXISTS website_login_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    draft JSONB,
    published JSONB,
    previous JSONB,
    revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0)
);
INSERT INTO website_login_settings (id) VALUES (1) ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS website_login_assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    url TEXT NOT NULL
);
