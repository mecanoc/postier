-- +goose Up

-- Secrets (DKIM private keys, relay passwords, webhook secrets) are stored encrypted, in columns
-- named *_encrypted. API keys are only stored hashed.

CREATE TABLE api_keys (
    id              uuid PRIMARY KEY,
    name            text NOT NULL UNIQUE,
    prefix          text NOT NULL,
    hash            bytea NOT NULL UNIQUE,
    scopes          text[] NOT NULL,
    mode            text NOT NULL CHECK (mode IN ('live', 'sandbox')),
    allowed_domains text[] NOT NULL DEFAULT '{}',
    expires_at      timestamptz,
    last_used_at    timestamptz,
    revoked_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE relays (
    name               text PRIMARY KEY,
    host               text NOT NULL,
    port               integer NOT NULL CHECK (port BETWEEN 1 AND 65535),
    tls                text NOT NULL CHECK (tls IN ('starttls', 'implicit', 'none')),
    username           text,
    password_encrypted bytea,
    max_connections    integer NOT NULL DEFAULT 5,
    managed_by         text NOT NULL CHECK (managed_by IN ('api', 'kubernetes')),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CHECK (tls <> 'none' OR username IS NULL)
);

CREATE TABLE domains (
    name             text PRIMARY KEY,
    transport        text NOT NULL CHECK (transport IN ('direct', 'relay')),
    relay            text REFERENCES relays (name) ON DELETE RESTRICT,
    return_path_host text NOT NULL,
    verified         boolean NOT NULL DEFAULT false,
    dns_records      jsonb NOT NULL DEFAULT '[]',
    last_checked_at  timestamptz,
    managed_by       text NOT NULL CHECK (managed_by IN ('api', 'kubernetes')),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((transport = 'relay') = (relay IS NOT NULL))
);

CREATE TABLE dkim_keys (
    id                    uuid PRIMARY KEY,
    domain                text NOT NULL REFERENCES domains (name) ON DELETE CASCADE,
    selector              text NOT NULL,
    private_key_encrypted bytea NOT NULL,
    public_key            text NOT NULL,
    state                 text NOT NULL CHECK (state IN ('next', 'active', 'retired')),
    created_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (domain, selector)
);
CREATE UNIQUE INDEX dkim_keys_one_active ON dkim_keys (domain) WHERE state = 'active';
CREATE UNIQUE INDEX dkim_keys_one_next ON dkim_keys (domain) WHERE state = 'next';

CREATE TABLE templates (
    name           text PRIMARY KEY,
    latest_version integer NOT NULL,
    managed_by     text NOT NULL CHECK (managed_by IN ('api', 'kubernetes')),
    created_at     timestamptz NOT NULL DEFAULT now()
);

-- A version is never updated.
CREATE TABLE template_versions (
    template   text NOT NULL REFERENCES templates (name) ON DELETE CASCADE,
    version    integer NOT NULL CHECK (version > 0),
    spec       jsonb NOT NULL,
    spec_hash  bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (template, version)
);

CREATE TABLE webhooks (
    name             text PRIMARY KEY,
    url              text NOT NULL,
    events           text[] NOT NULL,
    enabled          boolean NOT NULL DEFAULT true,
    secret_encrypted bytea NOT NULL,
    managed_by       text NOT NULL CHECK (managed_by IN ('api', 'kubernetes')),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);

-- No foreign key to domains, templates or api_keys: the history outlives them.
CREATE TABLE emails (
    id               uuid PRIMARY KEY, -- UUIDv7: sorted by creation
    status           text NOT NULL CHECK (status IN ('scheduled', 'queued', 'processing', 'completed', 'canceled')),
    mode             text NOT NULL CHECK (mode IN ('live', 'sandbox')),
    api_key_id       uuid, -- null for SQS
    domain           text NOT NULL,
    message_id       text NOT NULL,
    from_address     jsonb NOT NULL,
    subject          text NOT NULL,
    template         text,
    template_version integer,
    template_locale  text,
    tags             jsonb NOT NULL DEFAULT '{}',
    send_at          timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX emails_domain ON emails (domain, id DESC);
CREATE INDEX emails_status ON emails (status, id DESC);
CREATE INDEX emails_tags ON emails USING gin (tags);

-- Apart from emails so that the content can be deleted long before the history.
CREATE TABLE email_contents (
    email_id   uuid PRIMARY KEY REFERENCES emails (id) ON DELETE CASCADE,
    mime       bytea NOT NULL, -- unsigned, without Bcc
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX email_contents_created_at ON email_contents (created_at);

-- One row per recipient: the unit of delivery, and the queue when Redis is off.
CREATE TABLE recipients (
    id              uuid PRIMARY KEY,
    email_id        uuid NOT NULL REFERENCES emails (id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('to', 'cc', 'bcc')),
    address         text NOT NULL,
    display_name    text,
    status          text NOT NULL CHECK (status IN ('pending', 'deferred', 'delivered', 'relayed', 'bounced',
                                                    'failed', 'suppressed', 'complained', 'canceled')),
    attempts        integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz, -- null once the status is final
    leased_until    timestamptz, -- a worker holds it until then
    last_response   jsonb,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK ((status IN ('pending', 'deferred')) = (next_attempt_at IS NOT NULL))
);
CREATE INDEX recipients_email ON recipients (email_id);
CREATE INDEX recipients_due ON recipients (next_attempt_at) WHERE status IN ('pending', 'deferred');

CREATE TABLE events (
    id           uuid PRIMARY KEY, -- UUIDv7
    type         text NOT NULL,
    email_id     uuid NOT NULL REFERENCES emails (id) ON DELETE CASCADE,
    recipient_id uuid REFERENCES recipients (id) ON DELETE CASCADE,
    response     jsonb,
    occurred_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX events_email ON events (email_id, id);

-- Written in the transaction of the event, so that no notification is lost.
CREATE TABLE webhook_deliveries (
    event_id        uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    webhook         text NOT NULL REFERENCES webhooks (name) ON DELETE CASCADE,
    attempts        integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz DEFAULT now(), -- null once delivered or given up
    leased_until    timestamptz,
    delivered_at    timestamptz,
    last_error      text,
    PRIMARY KEY (event_id, webhook)
);
CREATE INDEX webhook_deliveries_due ON webhook_deliveries (next_attempt_at) WHERE next_attempt_at IS NOT NULL;

CREATE TABLE suppressions (
    id         uuid PRIMARY KEY,
    address    text NOT NULL UNIQUE, -- lower case
    reason     text NOT NULL CHECK (reason IN ('bounce', 'complaint', 'manual')),
    email_id   uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (address = lower(address))
);

CREATE TABLE idempotency_keys (
    source       text NOT NULL, -- id of the API key, or "sqs"
    key          text NOT NULL,
    request_hash bytea NOT NULL,
    email_id     uuid NOT NULL REFERENCES emails (id) ON DELETE CASCADE,
    expires_at   timestamptz NOT NULL,
    PRIMARY KEY (source, key)
);
CREATE INDEX idempotency_keys_expires_at ON idempotency_keys (expires_at);

-- +goose Down
DROP TABLE idempotency_keys, suppressions, webhook_deliveries, events, recipients, email_contents, emails,
    webhooks, template_versions, templates, dkim_keys, domains, relays, api_keys;
