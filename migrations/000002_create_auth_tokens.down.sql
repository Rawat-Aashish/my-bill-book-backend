DROP INDEX IF EXISTS idx_auth_tokens_revoked_at;
DROP INDEX IF EXISTS idx_auth_tokens_expires_at;
DROP INDEX IF EXISTS idx_auth_tokens_user_id;
DROP INDEX IF EXISTS idx_auth_tokens_token_id_unique;

DROP TABLE IF EXISTS auth_tokens;
