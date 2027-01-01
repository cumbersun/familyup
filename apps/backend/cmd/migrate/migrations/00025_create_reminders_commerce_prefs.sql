-- +goose Up
CREATE TABLE familyup.inbox_messages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    category text NOT NULL,
    summary text NOT NULL,
    status text NOT NULL DEFAULT 'unread' CHECK (status IN ('unread', 'read', 'invalidated')),
    target_ref text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE familyup.reminder_settings (
    family_id uuid PRIMARY KEY REFERENCES familyup.families(id) ON DELETE CASCADE,
    plan_followup_enabled boolean NOT NULL DEFAULT false,
    weekly_review_enabled boolean NOT NULL DEFAULT false,
    remind_time text NOT NULL DEFAULT '20:00',
    timezone text NOT NULL DEFAULT 'Asia/Shanghai',
    quiet_range text NOT NULL DEFAULT '21:30-08:00',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE familyup.subscriptions (
    family_id uuid PRIMARY KEY REFERENCES familyup.families(id) ON DELETE CASCADE,
    plan_code text NOT NULL DEFAULT 'free',
    plan_name text NOT NULL DEFAULT '免费基础版',
    status text NOT NULL DEFAULT 'free' CHECK (status IN ('free', 'active', 'expired', 'revoked')),
    auto_renew boolean NOT NULL DEFAULT false,
    channel text NOT NULL DEFAULT '',
    expires_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE familyup.order_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL REFERENCES familyup.families(id) ON DELETE CASCADE,
    plan_code text NOT NULL,
    plan_name text NOT NULL,
    amount_label text NOT NULL DEFAULT '待商业验证定价',
    channel text NOT NULL DEFAULT 'store_channel',
    status text NOT NULL CHECK (status IN ('confirmed', 'pending', 'refunded', 'failed')),
    request_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (family_id, request_key)
);

CREATE TABLE familyup.user_preferences (
    family_id uuid PRIMARY KEY REFERENCES familyup.families(id) ON DELETE CASCADE,
    language text NOT NULL DEFAULT 'zh-CN',
    font_scale text NOT NULL DEFAULT 'standard' CHECK (font_scale IN ('standard', 'large')),
    reduce_motion boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX inbox_messages_family_created
    ON familyup.inbox_messages (family_id, created_at DESC);

CREATE INDEX order_records_family_created
    ON familyup.order_records (family_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS familyup.order_records_family_created;
DROP INDEX IF EXISTS familyup.inbox_messages_family_created;
DROP TABLE IF EXISTS familyup.user_preferences;
DROP TABLE IF EXISTS familyup.order_records;
DROP TABLE IF EXISTS familyup.subscriptions;
DROP TABLE IF EXISTS familyup.reminder_settings;
DROP TABLE IF EXISTS familyup.inbox_messages;
