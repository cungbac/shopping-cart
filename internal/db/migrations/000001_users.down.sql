-- Drop triggers
DROP TRIGGER IF EXISTS set_users_updated_at ON users;

-- Drop functions
DROP FUNCTION IF EXISTS update_user_updated_at_column;

-- Drop indexes
DROP INDEX IF EXISTS idx_users_status;
DROP INDEX IF EXISTS idx_users_level;
DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_deleted_at;
DROP INDEX IF EXISTS idx_users_email_status;

-- Drop tables
DROP TABLE IF EXISTS users;
