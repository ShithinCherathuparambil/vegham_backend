CREATE TABLE IF NOT EXISTS zones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number INTEGER NOT NULL UNIQUE CHECK (number >= 1),
    name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO zones (number, name, is_active) VALUES
  (1, 'Zone 1', TRUE),
  (2, 'Zone 2', TRUE),
  (3, 'Zone 3', TRUE),
  (4, 'Zone 4', TRUE),
  (5, 'Zone 5', TRUE),
  (6, 'Zone 6', TRUE)
ON CONFLICT (number) DO NOTHING;
