-- Map CLOTHING products
UPDATE products
SET category_id = (
    SELECT id FROM categories WHERE code = 'CLOTHING'
)
WHERE code IN ('PROD001', 'PROD002', 'PROD003');

-- Map SHOES products
UPDATE products
SET category_id = (
    SELECT id FROM categories WHERE code = 'SHOES'
)
WHERE code IN ('PROD004', 'PROD005');

-- Map ACCESSORIES products
UPDATE products
SET category_id = (
    SELECT id FROM categories WHERE code = 'ACCESSORIES'
)
WHERE code IN ('PROD006', 'PROD007', 'PROD008');
