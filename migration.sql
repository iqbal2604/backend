-- Migration: create items table
-- Run: psql -U postgres -d mydb -f migration.sql

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS items (
    id          VARCHAR(36) PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for faster queries
CREATE INDEX IF NOT EXISTS idx_items_created_at ON items(created_at DESC);

-- Seed data (optional)
INSERT INTO items (id, name, description) VALUES
    (uuid_generate_v4()::text, 'Sample Item 1', 'This is a sample item'),
    (uuid_generate_v4()::text, 'Sample Item 2', 'Another sample item')
ON CONFLICT DO NOTHING;
