ALTER TABLE categories
  ADD COLUMN IF NOT EXISTS allow_all_subcategories BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO categories (kind, name, allow_all_subcategories)
VALUES ('shop', 'Supermarket / Hypermarket', TRUE)
ON CONFLICT (kind, name) DO UPDATE SET allow_all_subcategories = TRUE;
