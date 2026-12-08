-- Drop dari ujung relasi ke induknya (anak dulu, baru master).
--
-- Tidak ada DROP TYPE lagi: enum sekarang SMALLINT + CHECK, jadi tidak ada
-- tipe kustom yang tertinggal di database.
DROP TABLE IF EXISTS order_item_addons CASCADE;
DROP TABLE IF EXISTS order_items CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS payment_transactions CASCADE;
DROP TABLE IF EXISTS product_addon_map CASCADE;
DROP TABLE IF EXISTS product_addons CASCADE;
DROP TABLE IF EXISTS products CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS tables CASCADE;
DROP TABLE IF EXISTS users CASCADE;
-- Sisa native enum dari skema versi lama. IF EXISTS membuat baris ini aman
-- dijalankan di database yang tidak pernah memilikinya.
DROP TYPE IF EXISTS order_status;
DROP TYPE IF EXISTS order_source;
DROP TYPE IF EXISTS payment_status;
DROP TYPE IF EXISTS payment_method;
DROP TYPE IF EXISTS user_role;