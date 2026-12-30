-- Panel tables created by Adminity d60db30 on PostgreSQL (pg_dump --schema-only).
CREATE TABLE adminity_panel_activity (
    id bigint NOT NULL,
    tenant_id text DEFAULT 'default'::text NOT NULL,
    at integer NOT NULL,
    actor text NOT NULL,
    dataset text NOT NULL,
    collection text NOT NULL,
    record_id text NOT NULL,
    action text NOT NULL
);

CREATE TABLE adminity_panel_backups (
    name text NOT NULL,
    tenant_id text DEFAULT 'default'::text NOT NULL,
    created_at integer NOT NULL,
    size integer NOT NULL,
    kind text NOT NULL
);

CREATE TABLE adminity_panel_logs (
    id bigint NOT NULL,
    tenant_id text DEFAULT 'default'::text NOT NULL,
    at integer NOT NULL,
    level text NOT NULL,
    message text NOT NULL,
    attrs text DEFAULT '{}'::text NOT NULL
);

CREATE TABLE adminity_panel_meta_migrations (
    name text NOT NULL,
    applied_at bigint NOT NULL
);

CREATE TABLE adminity_panel_notifications (
    id bigint NOT NULL,
    tenant_id text DEFAULT 'default'::text NOT NULL,
    user_id text NOT NULL,
    title text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    url text DEFAULT ''::text NOT NULL,
    read_at integer DEFAULT 0 NOT NULL,
    created_at integer NOT NULL
);

CREATE TABLE adminity_panel_profiles (
    username text NOT NULL,
    display_name text NOT NULL,
    email text DEFAULT ''::text NOT NULL,
    locale text DEFAULT 'en'::text NOT NULL,
    timezone text DEFAULT 'UTC'::text NOT NULL,
    updated_at integer NOT NULL
);

CREATE TABLE adminity_panel_roles (
    name text NOT NULL,
    label text NOT NULL,
    grants text NOT NULL
);

CREATE TABLE adminity_panel_sessions (
    token_hash text NOT NULL,
    user_id text NOT NULL,
    username text NOT NULL,
    name text NOT NULL,
    role text NOT NULL,
    provider text NOT NULL,
    impersonator text DEFAULT ''::text NOT NULL,
    tenant_id text DEFAULT ''::text NOT NULL,
    csrf text NOT NULL,
    created_at integer NOT NULL,
    expires_at integer NOT NULL
);

CREATE TABLE adminity_panel_trash (
    tenant_id text DEFAULT 'default'::text NOT NULL,
    dataset text NOT NULL,
    collection text NOT NULL,
    id text NOT NULL,
    data text NOT NULL,
    version integer NOT NULL,
    created_at text NOT NULL,
    deleted_at integer NOT NULL,
    deleted_by text NOT NULL
);

CREATE TABLE adminity_panel_uploads (
    tenant_id text DEFAULT 'default'::text NOT NULL,
    digest text NOT NULL,
    name text NOT NULL,
    mime text NOT NULL,
    image integer DEFAULT 0 NOT NULL,
    size integer NOT NULL,
    uploaded_by text NOT NULL,
    created_at integer NOT NULL
);

CREATE TABLE adminity_panel_users (
    username text NOT NULL,
    name text NOT NULL,
    role text NOT NULL
);

CREATE TABLE adminity_panel_views (
    id text NOT NULL,
    tenant_id text DEFAULT 'default'::text NOT NULL,
    user_id text NOT NULL,
    resource text NOT NULL,
    name text NOT NULL,
    query text NOT NULL,
    shared integer DEFAULT 0 NOT NULL,
    created_at integer NOT NULL
);

ALTER TABLE adminity_panel_activity
    ADD CONSTRAINT adminity_panel_activity_pkey PRIMARY KEY (id);

ALTER TABLE adminity_panel_backups
    ADD CONSTRAINT adminity_panel_backups_pkey PRIMARY KEY (name);

ALTER TABLE adminity_panel_logs
    ADD CONSTRAINT adminity_panel_logs_pkey PRIMARY KEY (id);

ALTER TABLE adminity_panel_meta_migrations
    ADD CONSTRAINT adminity_panel_meta_migrations_pkey PRIMARY KEY (name);

ALTER TABLE adminity_panel_notifications
    ADD CONSTRAINT adminity_panel_notifications_pkey PRIMARY KEY (id);

ALTER TABLE adminity_panel_profiles
    ADD CONSTRAINT adminity_panel_profiles_pkey PRIMARY KEY (username);

ALTER TABLE adminity_panel_roles
    ADD CONSTRAINT adminity_panel_roles_pkey PRIMARY KEY (name);

ALTER TABLE adminity_panel_sessions
    ADD CONSTRAINT adminity_panel_sessions_pkey PRIMARY KEY (token_hash);

ALTER TABLE adminity_panel_trash
    ADD CONSTRAINT adminity_panel_trash_pkey PRIMARY KEY (dataset, collection, id);

ALTER TABLE adminity_panel_uploads
    ADD CONSTRAINT adminity_panel_uploads_pkey PRIMARY KEY (tenant_id, digest);

ALTER TABLE adminity_panel_users
    ADD CONSTRAINT adminity_panel_users_pkey PRIMARY KEY (username);

ALTER TABLE adminity_panel_views
    ADD CONSTRAINT adminity_panel_views_pkey PRIMARY KEY (id);

CREATE INDEX activity_tenant_at ON adminity_panel_activity USING btree (tenant_id, at);

CREATE INDEX logs_at ON adminity_panel_logs USING btree (at);

CREATE INDEX logs_tenant_at ON adminity_panel_logs USING btree (tenant_id, at);

CREATE INDEX notifications_tenant_user ON adminity_panel_notifications USING btree (tenant_id, user_id, created_at);

CREATE INDEX notifications_user ON adminity_panel_notifications USING btree (user_id, created_at);

CREATE INDEX trash_tenant ON adminity_panel_trash USING btree (tenant_id, dataset, collection);
