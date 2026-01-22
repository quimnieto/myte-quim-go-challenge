-- Add category_id column to products table
ALTER TABLE products ADD COLUMN category_id INTEGER;

-- Add foreign key constraint
ALTER TABLE products ADD CONSTRAINT fk_products_category
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT;

-- Update products with their categories
-- Clothing: PROD001, PROD004, PROD007
UPDATE products SET category_id = (SELECT id FROM categories WHERE code = 'clothing')
WHERE code IN ('PROD001', 'PROD004', 'PROD007');

-- Shoes: PROD002, PROD006
UPDATE products SET category_id = (SELECT id FROM categories WHERE code = 'shoes')
WHERE code IN ('PROD002', 'PROD006');

-- Accessories: PROD003, PROD005, PROD008
UPDATE products SET category_id = (SELECT id FROM categories WHERE code = 'accessories')
WHERE code IN ('PROD003', 'PROD005', 'PROD008');

-- Make category_id NOT NULL after setting values
ALTER TABLE products ALTER COLUMN category_id SET NOT NULL;