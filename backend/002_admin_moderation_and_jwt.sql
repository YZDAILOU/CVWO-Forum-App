-- CVWO Forum - migration 002: application roles, account status and JWT-only auth.
-- Run ONCE in the existing Supabase database after the original schema.
-- Existing users/content are preserved. public.sessions and its rows are removed.
-- This targets public.sessions, NOT Supabase Auth's auth.sessions.
-- Application admin permissions and suspension enforcement are implemented in Go.

BEGIN;

ALTER TABLE public.users
    ADD COLUMN role text NOT NULL DEFAULT 'user',
    ADD COLUMN status text NOT NULL DEFAULT 'active',
    ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin')),
    ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'suspended'));

ALTER TABLE public.topics
    ADD COLUMN deleted_by uuid REFERENCES public.users(id) ON DELETE RESTRICT,
    ADD COLUMN deletion_reason text,
    ADD CONSTRAINT topics_deletion_reason_check CHECK (deletion_reason IS NULL OR (length(btrim(deletion_reason)) > 0 AND char_length(deletion_reason) <= 1000)),
    ADD CONSTRAINT topics_deletion_metadata_check CHECK (deleted_at IS NOT NULL OR (deleted_by IS NULL AND deletion_reason IS NULL));

CREATE INDEX topics_deleted_by_idx ON public.topics (deleted_by);

ALTER TABLE public.posts
    ADD COLUMN deleted_by uuid REFERENCES public.users(id) ON DELETE RESTRICT,
    ADD COLUMN deletion_reason text,
    ADD CONSTRAINT posts_deletion_reason_check CHECK (deletion_reason IS NULL OR (length(btrim(deletion_reason)) > 0 AND char_length(deletion_reason) <= 1000)),
    ADD CONSTRAINT posts_deletion_metadata_check CHECK (deleted_at IS NOT NULL OR (deleted_by IS NULL AND deletion_reason IS NULL));

CREATE INDEX posts_deleted_by_idx ON public.posts (deleted_by);

ALTER TABLE public.comments
    ADD COLUMN deleted_by uuid REFERENCES public.users(id) ON DELETE RESTRICT,
    ADD COLUMN deletion_reason text,
    ADD CONSTRAINT comments_deletion_reason_check CHECK (deletion_reason IS NULL OR (length(btrim(deletion_reason)) > 0 AND char_length(deletion_reason) <= 1000)),
    ADD CONSTRAINT comments_deletion_metadata_check CHECK (deleted_at IS NOT NULL OR (deleted_by IS NULL AND deletion_reason IS NULL));

CREATE INDEX comments_deleted_by_idx ON public.comments (deleted_by);

-- RESTRICT refuses to remove this table if unrelated objects depend on it.
-- Its own session indexes and constraints are removed automatically.
DROP TABLE IF EXISTS public.sessions RESTRICT;

COMMIT;
