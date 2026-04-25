BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE user_status AS ENUM ('active', 'inactive');

CREATE TABLE IF NOT EXISTS users
(
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text         NOT NULL UNIQUE,
    password_hash text         NOT NULL,
    role          varchar(255) NOT NULL CHECK (role IN ('admin', 'dispatcher')),
    status        user_status  NOT NULL DEFAULT 'active',
    created_at    timestamptz  NOT NULL DEFAULT now(),
    updated_at    timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS refresh_sessions
(
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    refresh_token text        NOT NULL,
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    revoked_at    timestamptz
);

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_token
    ON refresh_sessions (refresh_token)
    WHERE revoked_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_user_id
    ON refresh_sessions (user_id);

CREATE TABLE IF NOT EXISTS items (
                                     id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
                                     name        text NOT NULL,
                                     description text,
                                     price       numeric(12, 2) NOT NULL DEFAULT 0,
                                     stock       integer NOT NULL DEFAULT 0,
                                     created_at  timestamptz NOT NULL DEFAULT now(),
                                     updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS item_history (
                                            id                  bigserial PRIMARY KEY,
                                            item_id             uuid NOT NULL REFERENCES items(id) ON DELETE CASCADE,
                                            changed_by_user_id  uuid NULL REFERENCES users(id) ON DELETE SET NULL,
                                            change_description  text NOT NULL,
                                            changed_at          timestamptz NOT NULL DEFAULT now(),
                                            version             integer NOT NULL DEFAULT 0,
                                            change_diff         jsonb NULL
);

CREATE OR REPLACE FUNCTION log_item_changes() RETURNS TRIGGER AS $$
DECLARE
    changed_user_id uuid;
    new_version INT;
    change_desc TEXT := '';
    change_diff JSONB := '{}';
BEGIN
    changed_user_id := current_setting('myapp.current_user_id')::uuid;

    SELECT COALESCE(MAX(version), 0) + 1
    INTO new_version
    FROM item_history
    WHERE item_id = COALESCE(NEW.id, OLD.id);

    IF TG_OP = 'UPDATE' THEN
        IF OLD.name IS DISTINCT FROM NEW.name THEN
            change_desc := change_desc || format('name: %s -> %s; ', OLD.name, NEW.name);
            change_diff := change_diff || jsonb_build_object(
                    'name', jsonb_build_object('old', to_jsonb(OLD.name), 'new', to_jsonb(NEW.name))
                                          );
        END IF;

        IF OLD.description IS DISTINCT FROM NEW.description THEN
            change_desc := change_desc || format('description: %s -> %s; ', OLD.description, NEW.description);
            change_diff := change_diff || jsonb_build_object(
                    'description', jsonb_build_object('old', to_jsonb(OLD.description), 'new', to_jsonb(NEW.description))
                                          );
        END IF;

        IF OLD.price IS DISTINCT FROM NEW.price THEN
            change_desc := change_desc || format('price: %s -> %s; ', OLD.price, NEW.price);
            change_diff := change_diff || jsonb_build_object(
                    'price', jsonb_build_object('old', to_jsonb(OLD.price), 'new', to_jsonb(NEW.price))
                                          );
        END IF;

        IF OLD.stock IS DISTINCT FROM NEW.stock THEN
            change_desc := change_desc || format('stock: %s -> %s; ', OLD.stock, NEW.stock);
            change_diff := change_diff || jsonb_build_object(
                    'stock', jsonb_build_object('old', to_jsonb(OLD.stock), 'new', to_jsonb(NEW.stock))
                                          );
        END IF;

        IF change_desc = '' THEN
            change_desc := 'No changes detected';
        END IF;

        INSERT INTO item_history(
            item_id, changed_by_user_id, change_description, changed_at, version, change_diff
        ) VALUES (
                     NEW.id, changed_user_id, change_desc, NOW(), new_version, change_diff
                 );

        RETURN NEW;

    ELSIF TG_OP = 'INSERT' THEN
        INSERT INTO item_history(
            item_id, changed_by_user_id, change_description, changed_at, version, change_diff
        ) VALUES (
                     NEW.id, changed_user_id, 'Created item', NOW(), 1, to_jsonb(NEW)
                 );

        RETURN NEW;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_log_item_changes
    AFTER INSERT OR UPDATE ON items
    FOR EACH ROW
EXECUTE FUNCTION log_item_changes();

COMMIT;