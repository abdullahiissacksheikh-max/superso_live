-- Billing history must outlive the project that spent the credits. The
-- RESTRICT foreign key from 016 made project deletion fail once a reservation
-- existed; cascading would destroy accounting. project_id stays as a retained
-- historical identifier, and new reservations must still name a live project.
ALTER TABLE auth_sms_credit_reservations
    DROP CONSTRAINT IF EXISTS auth_sms_credit_reservations_project_id_fkey;

CREATE OR REPLACE FUNCTION auth_sms_credit_require_project() RETURNS TRIGGER
LANGUAGE plpgsql AS $$
BEGIN
    -- FOR KEY SHARE serialises with a concurrent project deletion.
    PERFORM 1 FROM projects WHERE id = NEW.project_id FOR KEY SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'credit reservation requires an existing project'
            USING ERRCODE = 'foreign_key_violation';
    END IF;
    RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS auth_sms_credit_reservations_require_project ON auth_sms_credit_reservations;
CREATE TRIGGER auth_sms_credit_reservations_require_project
    BEFORE INSERT OR UPDATE OF project_id ON auth_sms_credit_reservations
    FOR EACH ROW EXECUTE FUNCTION auth_sms_credit_require_project();
