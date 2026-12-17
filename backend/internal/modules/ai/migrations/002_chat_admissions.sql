-- Transient until atomic settlement into the immutable usage log. Accounting
-- uses the admission time even if a response crosses a UTC period boundary.
CREATE TABLE ai_chat_admissions (
    id UUID PRIMARY KEY,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    user_id TEXT NOT NULL,
    ip_address TEXT NOT NULL,
    app_version TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX ai_chat_admissions_project_time ON ai_chat_admissions(project_id, created_at);
