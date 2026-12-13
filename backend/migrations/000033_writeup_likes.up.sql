-- 000033: let readers react to writeups and let operators order them by love.
-- Structure only: no like rows or counters are seeded here.

ALTER TABLE writeups
    ADD COLUMN IF NOT EXISTS like_count INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS writeup_likes (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    writeup_id  BIGINT NOT NULL REFERENCES writeups(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, writeup_id)
);

CREATE INDEX IF NOT EXISTS idx_writeup_likes_writeup
    ON writeup_likes (writeup_id);
