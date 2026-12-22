ALTER TABLE categories
  ADD COLUMN IF NOT EXISTS parent_id UUID REFERENCES categories(id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_categories_parent_id ON categories (parent_id);

-- Link existing product categories without a parent to Grocery
UPDATE categories
SET parent_id = (SELECT id FROM categories WHERE kind = 'shop' AND name = 'Grocery' LIMIT 1)
WHERE kind = 'product' AND parent_id IS NULL;

-- Seed requested Grocery subcategories
INSERT INTO categories (kind, name, parent_id)
SELECT 'product', sub.name, g.id
FROM (VALUES
  ('Fruits'),
  ('Vegetables'),
  ('Herbs'),
  ('Milk'),
  ('Eggs'),
  ('Chicken'),
  ('Mutton'),
  ('Beef')
) AS sub(name)
CROSS JOIN (SELECT id FROM categories WHERE kind = 'shop' AND name = 'Grocery' LIMIT 1) AS g
ON CONFLICT (kind, name) DO UPDATE SET parent_id = EXCLUDED.parent_id;
