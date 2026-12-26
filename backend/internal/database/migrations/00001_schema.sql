-- +goose Up

CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username      text        NOT NULL,
    email         text        NOT NULL,
    password_hash text        NOT NULL,
    signature     text        NOT NULL DEFAULT '',
    role          text        NOT NULL DEFAULT 'user',
    banned_at     timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    -- Denormalized. They cover visible posts in visible threads only.
    post_count    integer     NOT NULL DEFAULT 0,
    thread_count  integer     NOT NULL DEFAULT 0,
    reputation    integer     NOT NULL DEFAULT 0,

    CONSTRAINT users_username_format  CHECK (username ~ '^[A-Za-z0-9_-]{3,24}$'),
    CONSTRAINT users_email_length     CHECK (char_length(email) BETWEEN 3 AND 254),
    CONSTRAINT users_signature_length CHECK (char_length(signature) <= 200),
    CONSTRAINT users_role_valid       CHECK (role IN ('user', 'moderator', 'admin')),
    CONSTRAINT users_counters_valid   CHECK (post_count >= 0 AND thread_count >= 0 AND reputation >= 0)
) WITH (fillfactor = 90);

-- The store maps violations of these two to ErrUsernameTaken and ErrEmailTaken by name.
CREATE UNIQUE INDEX users_username_lower_key ON users (lower(username));
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

CREATE TABLE sessions (
    token_hash bytea       PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,

    CONSTRAINT sessions_token_is_sha256 CHECK (octet_length(token_hash) = 32)
);

CREATE INDEX sessions_user_idx ON sessions (user_id);       -- revoke everything on ban
CREATE INDEX sessions_expires_idx ON sessions (expires_at); -- periodic cleanup

CREATE TABLE categories (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug         text    NOT NULL,
    name         text    NOT NULL,
    description  text    NOT NULL DEFAULT '',
    position     integer NOT NULL,
    thread_count integer NOT NULL DEFAULT 0,
    post_count   integer NOT NULL DEFAULT 0,

    CONSTRAINT categories_slug_key       UNIQUE (slug),
    CONSTRAINT categories_position_key   UNIQUE (position),
    CONSTRAINT categories_slug_format    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT categories_counters_valid CHECK (thread_count >= 0 AND post_count >= 0)
);

CREATE TABLE threads (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id      bigint      NOT NULL REFERENCES categories,
    author_id        bigint      NOT NULL REFERENCES users,
    title            text        NOT NULL,
    excerpt          text        NOT NULL DEFAULT '',
    locked           boolean     NOT NULL DEFAULT false,
    pinned           boolean     NOT NULL DEFAULT false,
    created_at       timestamptz NOT NULL,
    deleted_at       timestamptz,
    -- Denormalized. last_post_number includes tombstones and hands out the next number.
    last_post_number integer     NOT NULL DEFAULT 1,
    reply_count      integer     NOT NULL DEFAULT 0,
    reaction_count   integer     NOT NULL DEFAULT 0,
    view_count       integer     NOT NULL DEFAULT 0,
    last_activity_at timestamptz NOT NULL,
    last_poster_id   bigint      NOT NULL REFERENCES users,

    CONSTRAINT threads_title_length   CHECK (char_length(title) BETWEEN 3 AND 140),
    CONSTRAINT threads_counters_valid CHECK (
        last_post_number >= 1 AND reaction_count >= 0 AND view_count >= 0
        AND reply_count >= 0 AND reply_count < last_post_number),
    CONSTRAINT threads_activity_valid CHECK (last_activity_at >= created_at)
) WITH (fillfactor = 85); -- room for HOT updates of view_count

-- One index per sort order. Each ends in id so that ties are stable across pages,
-- and matches its ORDER BY exactly so that LIMIT stops the scan early.
CREATE INDEX threads_active_idx ON threads (last_activity_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE INDEX threads_new_idx    ON threads (created_at DESC, id DESC)       WHERE deleted_at IS NULL;
CREATE INDEX threads_top_idx    ON threads (reaction_count DESC, id DESC)   WHERE deleted_at IS NULL;

-- The same three inside a category, where pinned threads come first.
CREATE INDEX threads_category_active_idx ON threads (category_id, pinned DESC, last_activity_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE INDEX threads_category_new_idx    ON threads (category_id, pinned DESC, created_at DESC, id DESC)       WHERE deleted_at IS NULL;
CREATE INDEX threads_category_top_idx    ON threads (category_id, pinned DESC, reaction_count DESC, id DESC)   WHERE deleted_at IS NULL;

CREATE INDEX threads_author_idx ON threads (author_id, created_at DESC, id DESC) WHERE deleted_at IS NULL;

CREATE TABLE posts (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    thread_id   bigint      NOT NULL REFERENCES threads,
    author_id   bigint      NOT NULL REFERENCES users,
    post_number integer     NOT NULL,
    content     text        NOT NULL,
    created_at  timestamptz NOT NULL,
    edited_at   timestamptz,
    deleted_at  timestamptz,
    like_count  integer     NOT NULL DEFAULT 0,
    love_count  integer     NOT NULL DEFAULT 0,
    laugh_count integer     NOT NULL DEFAULT 0,
    thock_count integer     NOT NULL DEFAULT 0,

    CONSTRAINT posts_thread_number_key UNIQUE (thread_id, post_number),
    CONSTRAINT posts_number_positive   CHECK (post_number >= 1),
    CONSTRAINT posts_opening_kept      CHECK (post_number > 1 OR deleted_at IS NULL),
    CONSTRAINT posts_content_length    CHECK (char_length(content) BETWEEN 1 AND 20000),
    CONSTRAINT posts_counters_valid    CHECK (like_count >= 0 AND love_count >= 0 AND laugh_count >= 0 AND thock_count >= 0)
) WITH (fillfactor = 90); -- a reaction must not have to re-enter every lexeme into the GIN index

CREATE TABLE reactions (
    post_id    bigint      NOT NULL REFERENCES posts,
    user_id    bigint      NOT NULL REFERENCES users,
    thread_id  bigint      NOT NULL REFERENCES threads, -- copied from the post, which never moves
    type       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (post_id, user_id),
    CONSTRAINT reactions_type_valid CHECK (type IN ('like', 'love', 'laugh', 'thock'))
);

CREATE INDEX reactions_user_thread_idx ON reactions (user_id, thread_id); -- "my reactions in this thread"

CREATE TABLE moderation_log (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    moderator_id bigint      NOT NULL REFERENCES users,
    action       text        NOT NULL,
    target       text        NOT NULL, -- a label captured at the time, so it outlives renames and deletes
    reason       text        NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT moderation_log_action_valid CHECK (action IN (
        'lock', 'unlock', 'pin', 'unpin', 'edit_thread', 'delete_thread',
        'edit_post', 'delete_post', 'ban', 'unban')),
    CONSTRAINT moderation_log_reason_length CHECK (char_length(reason) <= 500)
);

-- +goose Down
DROP TABLE moderation_log, reactions, posts, threads, categories, sessions, users;
