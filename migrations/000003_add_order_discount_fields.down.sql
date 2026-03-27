ALTER TABLE orders
DROP COLUMN IF EXISTS discount_percentage,
DROP COLUMN IF EXISTS discounted_amount,
DROP COLUMN IF EXISTS discount_type;

