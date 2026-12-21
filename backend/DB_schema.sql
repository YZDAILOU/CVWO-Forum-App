BEGIN;

CREATE TABLE public.users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    username varchar(30) NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_username_format CHECK (username ~ '^[a-z0-9_]{3,30}$'),
    CONSTRAINT users_password_hash_present CHECK (length(btrim(password_hash)) > 0)
);

CREATE TABLE public.topics (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_by uuid NOT NULL REFERENCES public.users(id) ON DELETE RESTRICT,
    name varchar(100) NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT topics_name_valid CHECK (name = btrim(name) AND length(name) > 0),
    CONSTRAINT topics_description_length CHECK (char_length(description) <= 1000)
);

-- Active topic names are unique without regard to letter case.
-- A deleted topic's name can be used by a new topic.
CREATE UNIQUE INDEX topics_active_name_unique
    ON public.topics (lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX topics_created_by_idx ON public.topics (created_by);

CREATE TABLE public.posts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id uuid NOT NULL REFERENCES public.topics(id) ON DELETE RESTRICT,
    author_id uuid NOT NULL REFERENCES public.users(id) ON DELETE RESTRICT,
    title varchar(200) NOT NULL,
    content text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT posts_title_valid CHECK (title = btrim(title) AND length(title) > 0),
    CONSTRAINT posts_content_valid CHECK (
        length(btrim(content)) > 0 AND char_length(content) <= 20000
    )
);

-- Supports listing a topic's active posts, newest first, with stable pagination.
CREATE INDEX posts_topic_feed_idx ON public.posts (topic_id, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;
-- Full FK indexes also cover soft-deleted rows for physical maintenance checks.
CREATE INDEX posts_topic_id_idx ON public.posts (topic_id);
CREATE INDEX posts_author_id_idx ON public.posts (author_id);

CREATE TABLE public.comments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id uuid NOT NULL REFERENCES public.posts(id) ON DELETE RESTRICT,
    author_id uuid NOT NULL REFERENCES public.users(id) ON DELETE RESTRICT,
    content text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT comments_content_valid CHECK (
        length(btrim(content)) > 0 AND char_length(content) <= 5000
    )
);

-- Supports listing a post's active comments, oldest first.
CREATE INDEX comments_post_feed_idx ON public.comments (post_id, created_at, id)
    WHERE deleted_at IS NULL;
CREATE INDEX comments_post_id_idx ON public.comments (post_id);
CREATE INDEX comments_author_id_idx ON public.comments (author_id);

CREATE TABLE public.sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT sessions_token_hash_present CHECK (length(btrim(token_hash)) > 0),
    CONSTRAINT sessions_expiry_valid CHECK (expires_at > created_at)
);

CREATE INDEX sessions_user_id_idx ON public.sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON public.sessions (expires_at);

-- DEFAULT now() handles inserts; this trigger handles subsequent updates.
CREATE FUNCTION public.set_forum_updated_at()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = ''
AS $$
BEGIN
    NEW.updated_at := pg_catalog.now();
    RETURN NEW;
END;
$$;

CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON public.users
    FOR EACH ROW EXECUTE FUNCTION public.set_forum_updated_at();
CREATE TRIGGER topics_set_updated_at BEFORE UPDATE ON public.topics
    FOR EACH ROW EXECUTE FUNCTION public.set_forum_updated_at();
CREATE TRIGGER posts_set_updated_at BEFORE UPDATE ON public.posts
    FOR EACH ROW EXECUTE FUNCTION public.set_forum_updated_at();
CREATE TRIGGER comments_set_updated_at BEFORE UPDATE ON public.comments
    FOR EACH ROW EXECUTE FUNCTION public.set_forum_updated_at();

ALTER TABLE public.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.topics ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.posts ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.comments ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.sessions ENABLE ROW LEVEL SECURITY;

REVOKE ALL ON TABLE public.users, public.topics, public.posts,
    public.comments, public.sessions FROM PUBLIC, anon, authenticated;
REVOKE ALL ON FUNCTION public.set_forum_updated_at() FROM PUBLIC, anon, authenticated;

COMMIT;
