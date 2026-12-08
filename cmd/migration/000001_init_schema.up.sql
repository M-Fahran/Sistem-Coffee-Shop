-- ============================================================================
-- 000001 — skema awal
--
-- Dua keputusan yang berlaku di seluruh file ini:
--
-- 1. Enum disimpan SMALLINT + CHECK, bukan native PostgreSQL enum.
--    Menambah nilai pada native enum butuh ALTER TYPE yang tidak bisa
--    dijalankan di dalam transaksi, dan urutan nilainya sulit diubah.
--    Angka di sini WAJIB cocok dengan internal/config/enum.go.
--
-- 2. Uang disimpan BIGINT dalam rupiah penuh, bukan DECIMAL.
--    Rupiah tidak punya pecahan sen, jadi tidak ada yang hilang, dan
--    aritmetika integer bebas dari galat pembulatan floating point.
--
-- Semua timestamp memakai timestamptz supaya tidak ambigu saat server
-- dan klien berada di zona waktu berbeda.
-- ============================================================================
-- ----------------------------------------------------------------------------
-- users — akun staff (admin & kasir)
--
-- role: 1=admin, 2=cashier
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  email varchar(100) NOT NULL UNIQUE,
  username varchar(50) NOT NULL UNIQUE,
  password varchar(255) NOT NULL,
  role smallint NOT NULL CHECK (role IN (1, 2)),
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
-- Login mencari lewat email. Partial index: akun non-aktif tidak pernah
-- boleh login, jadi tidak perlu ikut diindeks.
CREATE INDEX IF NOT EXISTS idx_users_email_active ON users (email)
WHERE is_active;
-- ----------------------------------------------------------------------------
-- tables — meja fisik di kedai
--
-- qr_token dirotasi berkala. UNIQUE mencegah dua meja berbagi token, yang
-- akan membuat pesanan masuk ke meja yang salah.
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tables (
  id BIGSERIAL PRIMARY KEY,
  number varchar(20) NOT NULL UNIQUE,
  qr_token varchar(64) NOT NULL UNIQUE,
  is_active boolean NOT NULL DEFAULT true
);
-- ----------------------------------------------------------------------------
-- categories
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS categories (
  id BIGSERIAL PRIMARY KEY,
  name varchar(100) NOT NULL UNIQUE
);
-- ----------------------------------------------------------------------------
-- products
--
-- ON DELETE RESTRICT pada category_id: kategori yang masih dipakai produk
-- tidak boleh terhapus begitu saja.
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS products (
  id BIGSERIAL PRIMARY KEY,
  category_id bigint NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
  name varchar(150) NOT NULL,
  base_price bigint NOT NULL CHECK (base_price >= 0),
  stock int NOT NULL DEFAULT 0 CHECK (stock >= 0),
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
-- Menu pelanggan selalu difilter is_active lalu diurutkan per kategori.
CREATE INDEX IF NOT EXISTS idx_products_category_active ON products (category_id)
WHERE is_active;
-- ----------------------------------------------------------------------------
-- product_addons
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_addons (
  id BIGSERIAL PRIMARY KEY,
  name varchar(100) NOT NULL UNIQUE,
  price bigint NOT NULL CHECK (price >= 0),
  stock int NOT NULL DEFAULT 0 CHECK (stock >= 0),
  is_active boolean NOT NULL DEFAULT true
);
-- ----------------------------------------------------------------------------
-- product_addon_map — add-on mana yang boleh dipesan untuk produk mana
--
-- UNIQUE mencegah pasangan kembar, yang akan membuat satu add-on muncul
-- dua kali di menu produk yang sama.
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_addon_map (
  id BIGSERIAL PRIMARY KEY,
  product_id bigint NOT NULL REFERENCES products (id) ON DELETE CASCADE,
  product_addon_id bigint NOT NULL REFERENCES product_addons (id) ON DELETE CASCADE,
  UNIQUE (product_id, product_addon_id)
);
-- ----------------------------------------------------------------------------
-- payment_transactions
--
-- payment_method: 1=qris, 2=va, 3=ewallet, 4=cash
-- status:         1=pending, 2=paid, 3=failed, 4=expired
--
-- Dibuat sebelum orders karena orders merujuk ke sini.
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS payment_transactions (
  id BIGSERIAL PRIMARY KEY,
  payment_ref varchar(100) NOT NULL UNIQUE,
  external_id varchar(100),
  amount bigint NOT NULL CHECK (amount >= 0),
  payment_method smallint NOT NULL CHECK (payment_method IN (1, 2, 3, 4)),
  provider varchar(50) NOT NULL,
  status smallint NOT NULL DEFAULT 1 CHECK (status IN (1, 2, 3, 4)),
  customer_email varchar(255),
  handled_by_user_id bigint REFERENCES users (id) ON DELETE
  SET NULL,
    -- Kolom audit: tidak pernah dikirim ke klien.
    user_agent text,
    ip_address varchar(45),
    payload text,
    paid_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- paid_at dan status harus konsisten. Tanpa ini, laporan pendapatan bisa
    -- menghitung transaksi lunas yang tidak punya waktu pembayaran, atau
    -- sebaliknya.
    CONSTRAINT chk_payment_paid_at CHECK (
      (
        status = 2
        AND paid_at IS NOT NULL
      )
      OR (
        status <> 2
        AND paid_at IS NULL
      )
    )
);
-- ----------------------------------------------------------------------------
-- orders
--
-- source: 1=qr, 2=cashier
-- status: 1=pending, 2=confirmed, 3=preparing, 4=ready, 5=completed, 6=cancelled
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS orders (
  id BIGSERIAL PRIMARY KEY,
  order_number varchar(20) NOT NULL UNIQUE,
  -- NULL = take away.
  table_id bigint REFERENCES tables (id) ON DELETE RESTRICT,
  customer_name varchar(100),
  -- NULL = pesanan dibuat tapi transaksi pembayaran belum dibuka.
  payment_id bigint REFERENCES payment_transactions (id) ON DELETE
  SET NULL,
    source smallint NOT NULL CHECK (source IN (1, 2)),
    -- NULL untuk pesanan QR: tidak ada kasir yang mencatat.
    created_by_user_id bigint REFERENCES users (id) ON DELETE
  SET NULL,
    status smallint NOT NULL DEFAULT 1 CHECK (status IN (1, 2, 3, 4, 5, 6)),
    subtotal bigint NOT NULL CHECK (subtotal >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- Pesanan kasir wajib punya pencatat. Kalau tidak, tidak ada yang bisa
    -- dimintai pertanggungjawaban saat terjadi selisih kas.
    CONSTRAINT chk_orders_cashier_has_user CHECK (
      source <> 2
      OR created_by_user_id IS NOT NULL
    )
);
-- Dashboard kasir menampilkan pesanan aktif terbaru lebih dulu.
CREATE INDEX IF NOT EXISTS idx_orders_status_created ON orders (status, created_at DESC);
-- Pelanggan di satu meja melihat riwayat pesanannya sendiri.
CREATE INDEX IF NOT EXISTS idx_orders_table_created ON orders (table_id, created_at DESC);
-- ----------------------------------------------------------------------------
-- order_items
--
-- product_name dan unit_price sengaja disalin, bukan JOIN ke products.
-- Struk lama harus tetap menampilkan harga saat transaksi terjadi meski
-- produknya kemudian berubah harga atau dihapus.
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS order_items (
  id BIGSERIAL PRIMARY KEY,
  order_id bigint NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
  -- NULL kalau produknya sudah dihapus. Nama dan harga tetap tersimpan.
  product_id bigint REFERENCES products (id) ON DELETE
  SET NULL,
    product_name varchar(150) NOT NULL,
    unit_price bigint NOT NULL CHECK (unit_price >= 0),
    quantity int NOT NULL CHECK (quantity > 0),
    subtotal bigint NOT NULL CHECK (subtotal >= 0),
    notes text
);
CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items (order_id);
-- ----------------------------------------------------------------------------
-- order_item_addons
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS order_item_addons (
  id BIGSERIAL PRIMARY KEY,
  order_item_id bigint NOT NULL REFERENCES order_items (id) ON DELETE CASCADE,
  product_addon_id bigint REFERENCES product_addons (id) ON DELETE
  SET NULL,
    addon_name varchar(100) NOT NULL,
    addon_price bigint NOT NULL CHECK (addon_price >= 0),
    quantity int NOT NULL CHECK (quantity > 0),
    subtotal bigint NOT NULL CHECK (subtotal >= 0)
);
CREATE INDEX IF NOT EXISTS idx_order_item_addons_item ON order_item_addons (order_item_id);