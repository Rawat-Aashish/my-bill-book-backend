ALTER TABLE orders
ADD COLUMN discount_type VARCHAR NULL,
ADD COLUMN discounted_amount NUMERIC(10,2) NULL,
ADD COLUMN discount_percentage NUMERIC(10,2) NULL;

