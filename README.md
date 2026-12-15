# GoCommerce

[![Go](https://img.shields.io/badge/Go-1.27.1-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-v3.5.0-00ADD8?logo=go&logoColor=white)](https://gofiber.io/)
[![GORM](https://img.shields.io/badge/GORM-v1.31.2-00ADD8)](https://gorm.io/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-13%2B-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-v9-DC382D?logo=redis&logoColor=white)](https://redis.io/)
[![Status](https://img.shields.io/badge/status-MVP%20complete-brightgreen)](./PROGRESS.md)

> Backend API e-commerce **multi-vendor** (Go + Fiber v3). Status: **MVP complete** (portfolio release) — alur demo penuh dari signup sampai order selesai/dibatalkan berjalan; scope dibekukan dan fitur lanjutan ada di roadmap.

## Deskripsi

GoCommerce adalah backend API e-commerce multi-vendor (pola Shopee/Tokopedia). Dibangun dengan Go + Fiber v3 di atas PostgreSQL, Redis, dan SMTP, dengan alur umum `controller → service → repository → entity`.

## Status singkat

- **Auth:** signup → verify OTP → resend OTP → login → refresh token (rotasi) → logout/revoke session → ganti password (semua sesi dicabut).
- **User:** `GET /users/me` (baca profil), `PATCH /users/me` (ubah nama/telepon), `PUT /users/me/avatar` (upload/ganti foto profil), `DELETE /users/me/avatar` (hapus foto profil) — semuanya Bearer Token. File avatar tersaji publik di `/uploads/avatars/...`.
- **Store:** daftar toko + kelola toko sendiri (nama, deskripsi, logo, banner), disetujui admin (`approve`/`reject`) yang otomatis menaikkan/menurunkan role `buyer`↔`seller`.
- **Category:** CRUD admin hierarkis (proteksi cycle, guard bila punya anak/produk) + baca kategori aktif.
- **Product:** produk dengan varian (SKU, harga, stok), CRUD milik sendiri, foto produk (maks. 10 foto, satu primary otomatis pindah saat dihapus). Semua endpoint domain ini Bearer Auth.
- **Katalog publik:** `GET /products` (produk aktif dari toko aktif di kategori aktif dengan minimal satu varian aktif; filter toko/kategori/search + pagination) dan `GET /products/:id` dengan aturan visibilitas pemilik/admin vs user login lain.
- **Address:** CRUD alamat milik sendiri dengan tepat satu alamat default.
- **Cart:** cart milik sendiri — subtotal dihitung dari harga varian terkini di server, qty dibatasi stok.
- **Order:** checkout per toko dalam satu transaksi (stok dikurangi, harga & alamat disnapshot, cart dikosongkan), list/detail buyer & seller, transisi status `pending_payment → paid → shipped → completed` dan `cancel` sebelum dikirim (stok dikembalikan).
- **Middleware:** JWT-based authentication dengan session & revocation di Redis (`RequireAuth`) + RBAC (`RequireRoles`).
- **Koleksi API:** [api-collection/](./api-collection) berisi koleksi Hoppscotch siap demo.

Lihat [PROGRESS.md](./PROGRESS.md) untuk rekam status per fitur.

## Tech Stack

| Komponen | Versi |
|---|---|
| Go | 1.27.1 |
| Fiber | v3.5.0 |
| GORM | v1.31.2 (postgres driver v1.6.3, pgx v5.10.0) |
| PostgreSQL | 13+ |
| Redis | v9.23.0 (go-redis) |
| Viper | v1.21.0 |
| Logrus | v1.10.2 |
| Validator | v10.30.5 |
| go-mail | v0.8.1 |
| golang-jwt | v5.3.1 |

## Prasyarat

- Go 1.27.1+
- PostgreSQL 13+ (database `gocommerce`)
- Redis 6+
- Akun SMTP (untuk kirim OTP)

## Quick Start

```bash
# 1. Clone
git clone https://github.com/mrbayss/Go-Commerce.git
cd Go-Commerce

# 2. Buat config dari template (jangan commit)
cp config.yaml.example config.yaml
# edit: postgres.pass, jwt.secret (>=32 byte), smtp.*

# 3. Buat database
psql -U postgres -c "CREATE DATABASE gocommerce;"

# 4. Jalankan
go run ./cmd/api
# server di http://localhost:8080
```

Env override: Viper mengganti `.` → `_` (mis. `POSTGRES_PASS`, `JWT_SECRET`). Kunci config lengkap: [`config.yaml.example`](./config.yaml.example).

## Endpoint (ringkas)

| Method | Path | Auth |
|---|---|---|
| GET | `/api/v1/health` | Public |
| POST | `/api/v1/auth/signup` | Public |
| POST | `/api/v1/auth/verify-otp` | Public |
| POST | `/api/v1/auth/resend-otp` | Public |
| POST | `/api/v1/auth/login` | Public |
| POST | `/api/v1/auth/refresh` | Public |
| POST | `/api/v1/auth/logout` | Bearer Token |
| POST | `/api/v1/auth/change-password` | Bearer Token |
| GET | `/api/v1/users/me` | Bearer Token |
| PATCH | `/api/v1/users/me` | Bearer Token |
| PUT | `/api/v1/users/me/avatar` | Bearer Token |
| DELETE | `/api/v1/users/me/avatar` | Bearer Token |
| GET | `/api/v1/addresses` | Bearer Token |
| POST | `/api/v1/addresses` | Bearer Token |
| PATCH | `/api/v1/addresses/:id` | Bearer Token (pemilik) |
| DELETE | `/api/v1/addresses/:id` | Bearer Token (pemilik) |
| POST | `/api/v1/stores` | Bearer Token |
| GET | `/api/v1/stores/me` | Bearer Token |
| PATCH | `/api/v1/stores/me` | Bearer Token |
| PUT | `/api/v1/stores/me/logo` | Bearer Token |
| DELETE | `/api/v1/stores/me/logo` | Bearer Token |
| PUT | `/api/v1/stores/me/banner` | Bearer Token |
| DELETE | `/api/v1/stores/me/banner` | Bearer Token |
| GET | `/api/v1/admin/stores` | Admin |
| PATCH | `/api/v1/admin/stores/:id/approve` | Admin |
| PATCH | `/api/v1/admin/stores/:id/reject` | Admin |
| GET | `/api/v1/categories` | Bearer Token (hanya kategori aktif) |
| GET | `/api/v1/categories/:id` | Bearer Token |
| GET | `/api/v1/admin/categories` | Admin (termasuk nonaktif) |
| POST | `/api/v1/admin/categories` | Admin |
| PATCH | `/api/v1/admin/categories/:id` | Admin |
| DELETE | `/api/v1/admin/categories/:id` | Admin |
| POST | `/api/v1/products` | Bearer Token (toko `active`) |
| GET | `/api/v1/products` | Bearer Token (katalog publik, lihat aturan visibilitas) |
| GET | `/api/v1/products/me` | Bearer Token |
| GET | `/api/v1/products/:id` | Bearer Token (pemilik atau admin) |
| PATCH | `/api/v1/products/:id` | Bearer Token (pemilik) |
| DELETE | `/api/v1/products/:id` | Bearer Token (pemilik) |
| POST | `/api/v1/products/:id/variants` | Bearer Token (pemilik) |
| PATCH | `/api/v1/products/:id/variants/:variantId` | Bearer Token (pemilik) |
| DELETE | `/api/v1/products/:id/variants/:variantId` | Bearer Token (pemilik) |
| POST | `/api/v1/products/:id/images` | Bearer Token (pemilik) |
| PATCH | `/api/v1/products/:id/images/:imageId` | Bearer Token (pemilik) |
| DELETE | `/api/v1/products/:id/images/:imageId` | Bearer Token (pemilik) |
| GET | `/api/v1/cart` | Bearer Token |
| POST | `/api/v1/cart/items` | Bearer Token |
| PATCH | `/api/v1/cart/items/:id` | Bearer Token (pemilik) |
| DELETE | `/api/v1/cart/items/:id` | Bearer Token (pemilik) |
| DELETE | `/api/v1/cart` | Bearer Token |
| POST | `/api/v1/orders` | Bearer Token (checkout) |
| GET | `/api/v1/orders` · `/api/v1/orders/:id` | Bearer Token (buyer) |
| GET | `/api/v1/seller/orders` · `/api/v1/seller/orders/:id` | Bearer Token (seller) |
| PATCH | `/api/v1/seller/orders/:id/confirm-payment` | Bearer Token (seller) |
| PATCH | `/api/v1/admin/orders/:id/confirm-payment` | Admin |
| PATCH | `/api/v1/seller/orders/:id/ship` | Bearer Token (seller) |
| PATCH | `/api/v1/orders/:id/complete` | Bearer Token (buyer) |
| PATCH | `/api/v1/orders/:id/cancel` | Bearer Token (buyer) |
| PATCH | `/api/v1/seller/orders/:id/cancel` | Bearer Token (seller) |
| GET | `/uploads/avatars/<file>` · `/uploads/stores/<file>` · `/uploads/products/<file>` | Public (file statis) |

### `GET /api/v1/users/me`

Mengembalikan profil user yang sedang login. Data profil dibaca dari database (bukan dari claims token) dan di-cache selama 15 menit. Field sensitif seperti `password_hash` tidak pernah dikirim.

```json
{
  "success": true,
  "message": "profile retrieved successfully",
  "data": {
    "id": "9f9b1f7e-0d49-4f0e-9cc2-6f2d4f6f0b11",
    "email": "user@mail.com",
    "first_name": "Budi",
    "last_name": "Santoso",
    "phone": "6281234567890",
    "avatar_url": null,
    "role": "buyer",
    "is_active": true,
    "created_at": "2026-11-18T08:00:00Z",
    "updated_at": "2026-11-18T08:00:00Z"
  }
}
```

Respons error:

| Status | Penyebab |
|---|---|
| 401 | Token absen, invalid, expired, revoked, atau `user_id` di token bukan UUID valid |
| 403 | Akun tidak aktif (`is_active = false`) |
| 404 | User tidak ditemukan (mis. sudah dihapus) |
| 500 | Gagal mengakses database |
| 502 | Redis gagal diverifikasi saat pengecekan revokasi token |

Status `is_active` juga diperiksa di `login` dan `refresh`: akun nonaktif tidak bisa mendapat token baru. Token access yang sudah terbit tetap berlaku sampai expired (maks. 15 menit).

### `PATCH /api/v1/users/me`

Mengubah sebagian field profil user yang sedang login. Hanya `first_name`, `last_name`, dan `phone` yang dapat diubah; field yang tidak dikirim dibiarkan. Whitespace di awal/akhir nilai di-trim otomatis. `first_name`/`last_name` wajib non-blank bila dikirim (maks. 100 karakter setelah trim), `phone` berformat `628xxxxxxxxx`, dan string kosong persis (`""`) menghapus nomor telepon — whitespace-only (mis. `" "`) ditolak 422. Respons berupa `UserProfileRes` terbaru yang dibaca langsung dari database (bentuk sama seperti `GET /users/me`).

```json
{
  "first_name": "Budi",
  "last_name": "Santoso",
  "phone": "6281234567890"
}
```

Respons sukses:

```json
{
  "success": true,
  "message": "profile updated successfully",
  "data": {
    "id": "9f9b1f7e-0d49-4f0e-9cc2-6f2d4f6f0b11",
    "email": "user@mail.com",
    "first_name": "Budi",
    "last_name": "Santoso",
    "phone": "6281234567890",
    "avatar_url": null,
    "role": "buyer",
    "is_active": true,
    "created_at": "2026-11-18T08:00:00Z",
    "updated_at": "2026-11-19T08:00:00Z"
  }
}
```

| Status | Penyebab |
|---|---|
| 400 | Payload tidak valid |
| 401 | Token absen, invalid, expired, revoked, atau `user_id` bukan UUID valid |
| 403 | Akun tidak aktif |
| 404 | User tidak ditemukan |
| 409 | Nomor telepon sudah dipakai user lain |
| 422 | Validasi gagal (nama blank, nama > 100 karakter, format telepon salah, atau tidak ada field dikirim) |
| 500 | Gagal mengakses database |

### `PUT /api/v1/users/me/avatar`

Upload atau ganti foto profil user yang sedang login. Request `multipart/form-data` dengan satu file di field `avatar`. Batas ukuran 2 MB (config `upload.max_avatar_size`); format diizinkan JPEG, PNG, WebP — divalidasi dari isi file (magic bytes), bukan ekstensi/Content-Type kiriman klien. File disimpan sebagai `storage/uploads/avatars/<uuid>.<ext>` dan `avatar_url` berisi path publik relatif (`/uploads/avatars/<uuid>.<ext>`); file lama otomatis dihapus. Cache profil di-invalidasi sehingga `GET /users/me` langsung menampilkan avatar baru. Respons berupa `UserProfileRes` terbaru (bentuk sama seperti `GET /users/me`).

```bash
curl -X PUT http://localhost:8080/api/v1/users/me/avatar \
  -H "Authorization: Bearer <access_token>" \
  -F "avatar=@foto.jpg"
```

Respons sukses:

```json
{
  "success": true,
  "message": "avatar updated successfully",
  "data": {
    "id": "9f9b1f7e-0d49-4f0e-9cc2-6f2d4f6f0b11",
    "email": "user@mail.com",
    "first_name": "Budi",
    "last_name": "Santoso",
    "phone": "6281234567890",
    "avatar_url": "/uploads/avatars/9e4b05bf-0c56-497a-bf96-a7f76e1b16d2.jpg",
    "role": "buyer",
    "is_active": true,
    "created_at": "2026-11-18T08:00:00Z",
    "updated_at": "2026-11-20T08:00:00Z"
  }
}
```

| Status | Penyebab |
|---|---|
| 401 | Token absen, invalid, expired, revoked, atau `user_id` bukan UUID valid |
| 403 | Akun tidak aktif |
| 404 | User tidak ditemukan |
| 413 | Body request melebihi batas Fiber (default 4 MB) |
| 422 | Field `avatar` absen, file > 2 MB, atau format bukan JPEG/PNG/WebP |
| 500 | Gagal menyimpan file atau mengakses database |

### `DELETE /api/v1/users/me/avatar`

Menghapus foto profil user yang sedang login: `avatar_url` di-set `null`, file di disk dihapus, dan cache profil di-invalidasi. Respons berupa `UserProfileRes` terbaru dengan `avatar_url: null` (pesan `"avatar deleted successfully"`).

| Status | Penyebab |
|---|---|
| 401 | Token absen, invalid, expired, revoked, atau `user_id` bukan UUID valid |
| 403 | Akun tidak aktif |
| 404 | User tidak ditemukan, atau user tidak punya avatar (`"avatar not found"`) |
| 500 | Gagal mengakses database |

### `POST /api/v1/auth/change-password`

Mengganti password user yang sedang login. Request `{old_password, new_password}`. Password lama diverifikasi dengan bcrypt; password baru mengikuti aturan signup (min. 8 karakter, maks. 72 byte, huruf besar & kecil, angka, simbol, tanpa spasi) dan harus berbeda dari password lama. Setelah berhasil **semua sesi user dicabut** (refresh session dihapus dan access token di-blacklist), jadi client harus login ulang dengan password baru.

```bash
curl -X POST http://localhost:8080/api/v1/auth/change-password \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"old_password": "Password123!", "new_password": "NewPassword456@"}'
```

| Status | Penyebab |
|---|---|
| 401 | Token absen/invalid/expired/revoked, atau password lama salah |
| 403 | Akun tidak aktif |
| 404 | User tidak ditemukan |
| 409 | Password berubah bersamaan oleh request lain — ulangi dengan password terbaru |
| 422 | Password baru tidak memenuhi aturan validasi, atau sama dengan password lama |
| 500 | Gagal mengakses database |
| 503 | Password sudah berubah tetapi pencabutan sesi di Redis gagal |

### Store (`/api/v1/stores`, `/api/v1/admin/stores`)

Alur seller: daftar via `POST /stores` (status `pending`) → admin `PATCH /admin/stores/:id/approve` → role user naik `buyer` → `seller` dan toko menjadi `active`. `PATCH /admin/stores/:id/reject` menurunkan role `seller` → `buyer` dan menolak toko yang belum pernah aktif (`rejected`) atau men-suspend yang sudah aktif (`suspended`). Admin tidak pernah turun role. Approve/reject idempoten untuk status yang sama.

Catatan penting:

- **Role diambil dari claims JWT** — user yang baru di-approve harus **login ulang** agar token membawa role `seller`. Begitu pula admin yang dibuat/diubah langsung via SQL: **login ulang** setelah perubahan role.
- Slug toko dibuat dari nama saat create dan **tidak berubah** saat rename (URL stabil); bentrok slug otomatis diberi sufiks acak.
- Satu user maksimal satu toko (`409` bila daftar lagi).
- `PUT /stores/me/logo` (maks. 1 MB) dan `PUT /stores/me/banner` (maks. 2 MB) menerima multipart field `logo`/`banner`; format divalidasi dari magic bytes (JPEG/PNG/WebP), file lama otomatis dihapus. Upload boleh dilakukan walau toko belum `active`.
- `GET /admin/stores` mendukung pagination (`page`, `limit`) dan filter `status`.

### Category (`/api/v1/categories`, `/api/v1/admin/categories`)

Kategori dikelola admin (create/update/delete) dan dibaca user login. `GET /categories` hanya menampilkan kategori aktif; `GET /admin/categories` termasuk nonaktif. Hierarki via `parent_id` dengan pengecekan cycle saat re-parent; `parent_id: ""` mengembalikan kategori ke root. Level subtree dihitung ulang otomatis saat pindah parent. Delete ditolak `409` bila kategori masih punya subkategori atau produk aktif.

### Product (`/api/v1/products`)

Produk dibuat beserta minimal satu varian (`variants`, maks. 100). Semua operasi tulis hanya untuk **pemilik** (seller pemilik toko); akses seller lain dijawab `404` (bukan `403`, agar tidak membocorkan keberadaan data). Admin bisa membaca produk apa pun.

Aturan bisnis:

- Toko harus `active` untuk create produk (`403` bila `pending`/`suspended`); kategori harus aktif (`422` bila tidak).
- **SKU unik per toko**, bukan global — toko berbeda boleh memakai SKU yang sama (`409` `"SKU already used in this store"` hanya untuk duplikat dalam satu toko).
- Harga dalam rupiah utuh (`int64`, `1` = Rp 1). `min_price`/`max_price` produk dihitung otomatis dari varian aktif dan di-recompute setiap varian ditambah/diubah/dihapus.
- Varian aktif terakhir tidak bisa dihapus (`409`); nonaktifkan dulu atau tambah varian lain.
- `metadata` (produk) dan `attributes` (varian) berupa objek JSON maks. 4 KB; kirim `null` untuk meng-clear.
- Slug produk stabil sejak create (tidak berubah saat rename).
- Foto produk: `POST /products/:id/images` multipart field `image`, maks. 3 MB & 10 foto per produk (config `product.*`), format JPEG/PNG/WebP via magic bytes. Foto pertama otomatis menjadi primary; `PATCH {"is_primary": true}` memindahkan primary (hanya satu per produk); menghapus foto primary otomatis mempromosikan foto dengan `sort_order` terkecil. Menghapus produk menghapus semua varian + foto beserta file di disk.

## Arsitektur

```mermaid
flowchart LR
    Client[Client / Hoppscotch] --> Router["Router /api/v1"]
    Router --> Middleware["Middleware:<br/>RequireAuth (JWT + Redis blacklist)<br/>RequireRoles (RBAC)"]
    Middleware --> Controller["Controller<br/>(HTTP)"]
    Controller --> Service["Service<br/>(business logic)"]
    Service --> Repository["Repository<br/>(GORM)"]
    Repository --> Postgres[("PostgreSQL")]
    Service --> Redis[("Redis<br/>session · blacklist · cache")]
    Service --> SMTP["SMTP<br/>(mailer)"]
    Service --> Storage["Local storage<br/>(/uploads)"]
```

### ERD (entitas utama)

```mermaid
erDiagram
    USER ||--o| STORE : owns
    USER ||--o{ ADDRESS : has
    USER ||--o{ CART_ITEM : owns
    USER ||--o{ ORDER : buys
    STORE ||--o{ PRODUCT : sells
    STORE ||--o{ ORDER : receives
    CATEGORY ||--o{ PRODUCT : groups
    CATEGORY ||--o{ CATEGORY : parent_of
    PRODUCT ||--o{ PRODUCT_VARIANT : has
    PRODUCT ||--o{ PRODUCT_IMAGE : has
    PRODUCT_VARIANT ||--o{ CART_ITEM : referenced
    ADDRESS ||--o{ ORDER : snapshot_source
    ORDER ||--|{ ORDER_ITEM : contains
    PRODUCT_VARIANT ||--o{ ORDER_ITEM : referenced
```

## Alur demo (portfolio)

1. **Auth:** signup → verifikasi OTP → login (menyimpan token) → refresh token.
2. **Seller setup:** buat toko → admin approve (role naik ke `seller`) → login ulang → buat kategori/produk + varian + foto.
3. **Buyer shopping:** buat alamat → lihat katalog → tambah item ke cart → checkout → terbentuk satu order per toko.
4. **Order lifecycle:** seller konfirmasi pembayaran → seller kirim → buyer selesaikan; atau buyer/seller batalkan sebelum dikirim (stok kembali).
5. **Keamanan akun:** ganti password → semua sesi dicabut → login ulang dengan password baru.

Koleksi request lengkap (dengan environment) ada di [api-collection/](./api-collection).

## Keputusan desain

- **Checkout multi-vendor:** satu request checkout membuat satu order per toko dalam satu transaksi database; kegagalan satu toko me-rollback seluruh checkout.
- **Snapshot:** harga varian dan alamat pengiriman disalin ke order agar riwayat tidak berubah ketika data sumber diedit.
- **Stok:** divalidasi dan dikurangi saat checkout (baris varian dikunci), dikembalikan saat cancel yang valid; bukan saat item masuk cart.
- **Pembayaran manual:** transfer di luar sistem, lalu seller pemilik toko/admin mengonfirmasi pembayaran. Bukan integrasi payment gateway.
- **Token & sesi:** refresh token dirotasi dan disimpan sebagai hash di Redis; blacklist per sesi membuat access token bisa dicabut sebelum expired.
- **Ganti password:** update hash bersyarat (compare-and-swap) mencegah dua request bersamaan sama-sama sukses, lalu semua sesi dicabut.
- **RBAC + ownership:** role dari claims JWT, ditambah cek kepemilikan resource (akses asing dijawab 404 agar keberadaan data tidak bocor).
- **Cache profil:** TTL 15 menit, diinvalidasi setiap kali data profil yang di-cache berubah.
- **Upload:** tipe file divalidasi dari magic bytes, bukan ekstensi/Content-Type kiriman klien.

## Struktur Proyek

```
GoCommerce/
├── cmd/api/                 # entrypoint & wiring
├── internal/
│   ├── controller/          # HTTP handler
│   ├── service/             # logika bisnis
│   ├── repository/          # akses data (GORM)
│   ├── entity/              # model domain
│   ├── model/               # DTO + response envelope
│   ├── domain/              # AppError + sentinel
│   ├── middleware/          # guard (auth/RBAC)
│   ├── pkg/{jwt,otp,cache,storage,slug} # utilitas murni
│   └── router/              # registrasi route
├── infrastructure/
│   ├── app/                 # Fiber app + middleware + error handler
│   ├── config/              # Config typed + Viper
│   ├── datastore/           # GORM & Redis client
│   ├── pkg/mailer/          # SMTP + template
│   └── {logger,validation}/
├── api-collection/          # koleksi Hoppscotch + environment demo
├── config.yaml.example
└── PROGRESS.md
```

## Testing & verifikasi

```bash
gofmt -l .
go build ./...
go vet ./...
```

Belum ada automated test suite. Pengujian dilakukan manual melalui koleksi API di [api-collection/](./api-collection) (alur sukses + guard utama), dan `go test ./...` saat ini tidak menemukan test file.

## Batasan & roadmap

Batasan MVP saat ini:

- Pembayaran manual (tanpa payment gateway), pengiriman tanpa hitung ongkir/resi.
- Pencabutan sesi saat ganti password memakai `SCAN` Redis (bukan index sesi), sehingga login yang berjalan bersamaan secara teoritis bisa lolos dari sweep.
- Belum ada automated test, Docker Compose, atau deploy demo.

Roadmap (dibekukan, bukan blocker MVP): docker-compose untuk PostgreSQL + Redis, forgot/reset password, deploy demo publik, payment gateway, shipment (ongkir/resi), voucher/promo, wallet, campaign, review/rating, chat, notification, refund.

## Dokumentasi

| Dokumen | Isi |
|---|---|
| [AGENTS.md](./AGENTS.md) | Panduan ringkas untuk agent/kontributor |
| [PROGRESS.md](./PROGRESS.md) | Status fitur & arah berikutnya |
| [api-collection/](./api-collection) | Koleksi request Hoppscotch + environment demo lokal |

## Catatan

- `config.yaml` berisi data sensitif lokal — jangan di-commit.
- Kode adalah sumber kebenaran; dokumen bisa tertinggal dari implementasi.

## License

Belum ada LICENSE.
