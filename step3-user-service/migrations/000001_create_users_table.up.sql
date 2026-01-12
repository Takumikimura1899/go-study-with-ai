-- usersテーブルを作成
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- emailカラムにインデックスを作成
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- created_atカラムにインデックスを作成（ソート用）
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at DESC);
