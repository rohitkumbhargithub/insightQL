-- InsightQL Synthetic Business Data Seed Script
-- Generates 1,200 realistic records across 5 business tables:
--   25 vendors + 40 products + 35 employees + 450 purchase_orders + 650 sales_orders = 1,200 records

BEGIN;

-- Clear existing data in dependency order for idempotent re-seeding
TRUNCATE TABLE sales_orders, purchase_orders, employees, products, vendors RESTART IDENTITY CASCADE;

-- 1. Seed 25 Vendors
INSERT INTO vendors (vendor_name, city)
SELECT
    v_name,
    v_city
FROM (
    VALUES
        ('Apex Industrial Supply', 'Chicago'),
        ('BlueRidge Logistics', 'Atlanta'),
        ('Cascade Hardware Co.', 'Seattle'),
        ('Delta Tech Components', 'Austin'),
        ('Emerald Packaging Group', 'Portland'),
        ('Frontier Office Systems', 'Denver'),
        ('Globaltronics Ltd.', 'San Jose'),
        ('Harborview Wholesale', 'Boston'),
        ('Ironclad Materials', 'Pittsburgh'),
        ('Keystone Distributors', 'Philadelphia'),
        ('Lakeshore Paper & Print', 'Minneapolis'),
        ('Metro Cloud Hardware', 'New York'),
        ('Northstar Freight & Supply', 'Detroit'),
        ('Oakridge Precision Parts', 'Cleveland'),
        ('Pacific Rim Imports', 'Los Angeles'),
        ('Quantum Microdevices', 'San Diego'),
        ('Redwood Timber & Crate', 'Sacramento'),
        ('Silverline Electronics', 'Phoenix'),
        ('Summit Safety Gear', 'Salt Lake City'),
        ('Titan Fasteners Inc.', 'Houston'),
        ('United Cable & Wire', 'Dallas'),
        ('Vanguard Equipment', 'Charlotte'),
        ('Westcoast Plastics', 'Oakland'),
        ('Zenith Office Furniture', 'Indianapolis'),
        ('Horizon Medical & Lab', 'Raleigh')
) AS t(v_name, v_city);

-- 2. Seed 40 Products across 5 categories
INSERT INTO products (product_name, category, price)
SELECT
    'Product ' || gs || ' - ' || cat || ' Edition',
    cat,
    ROUND((25 + ((gs * 37) % 950) + ((gs % 9) * 0.99))::numeric, 2)
FROM generate_series(1, 40) AS gs
CROSS JOIN LATERAL (
    SELECT (ARRAY['Electronics', 'Office Supplies', 'Industrial Hardware', 'Networking', 'Furniture'])[1 + (gs % 5)] AS cat
) AS c;

-- 3. Seed 35 Employees across 5 departments
INSERT INTO employees (employee_name, department, salary)
SELECT
    (ARRAY['Aarav', 'Maya', 'Liam', 'Sophia', 'Noah', 'Olivia', 'Ethan', 'Ava', 'Lucas', 'Chloe'])[1 + (gs % 10)]
    || ' ' ||
    (ARRAY['Patel', 'Johnson', 'Williams', 'Brown', 'Jones', 'Garcia', 'Miller', 'Davis'])[1 + ((gs * 3) % 8)],
    (ARRAY['Sales', 'Procurement', 'Engineering', 'Operations', 'Finance'])[1 + (gs % 5)],
    ROUND((52000 + ((gs * 4300) % 78000))::numeric, 2)
FROM generate_series(1, 35) AS gs;

-- 4. Seed 450 Purchase Orders spanning the last 12 months
INSERT INTO purchase_orders (po_number, vendor_id, product_id, order_date, total_amount)
SELECT
    'PO-' || TO_CHAR(CURRENT_DATE - ((gs * 19) % 365), 'YYYY') || '-' || LPAD(gs::text, 5, '0'),
    1 + ((gs * 7) % 25),
    1 + ((gs * 11) % 40),
    (CURRENT_DATE - ((gs * 19) % 365))::date,
    ROUND((150 + ((gs * 173) % 8500) + ((gs % 10) * 12.50))::numeric, 2)
FROM generate_series(1, 450) AS gs;

-- 5. Seed 650 Sales Orders spanning the last 12 months across 4 regions
INSERT INTO sales_orders (customer_name, product_id, region, order_date, total_amount)
SELECT
    (ARRAY[
        'Acme Corp', 'BrightPath Retail', 'Crestview Health', 'Dynamic Systems',
        'Evergreen Foods', 'Falcon Media', 'Granite Construction', 'Helios Energy',
        'Innova Labs', 'Jupiter Logistics', 'Kestrel Manufacturing', 'Lumen Retail'
    ])[1 + (gs % 12)] || ' #' || (1 + (gs % 5)),
    1 + ((gs * 13) % 40),
    (ARRAY['North America', 'Europe', 'Asia Pacific', 'Latin America'])[1 + ((gs * 3) % 4)],
    (CURRENT_DATE - ((gs * 17) % 365))::date,
    ROUND((200 + ((gs * 211) % 12000) + ((gs % 7) * 15.75))::numeric, 2)
FROM generate_series(1, 650) AS gs;

COMMIT;
