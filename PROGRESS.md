# GoCommerce — Progress

> Backend e-commerce API (alpha) · Go · Fiber v3 · GORM · PostgreSQL · Redis · SMTP.

## Status saat ini
- **Selesai/aktif:** Health check; Auth (signup dengan proteksi pending session, verify-otp, resend-otp, login, refresh token dengan rotasi, logout/revoke session via blacklist); middleware dasar JWT stateless + RBAC (`RequireAuth` aktif di logout dan endpoint user); modul user dengan `GET /users/me` (baca profil dari DB, tanpa field sensitif), `PATCH /users/me` (ubah nama/telepon), serta `PUT`/`DELETE /users/me/avatar` (upload/ganti/hapus foto profil, penyimpanan lokal `storage/uploads/avatars/` disajikan publik via `/uploads/...`, validasi ukuran 2 MB & magic bytes JPEG/PNG/WebP, invalidasi cache profil); **Store** (daftar toko, kelola toko sendiri, upload/hapus logo & banner, approve/reject oleh admin — role buyer↔seller naik-turun otomatis); **Category** (CRUD admin hierarkis dengan proteksi cycle & guard anak/produk, baca kategori aktif untuk seller); **Product** (buat produk dengan varian, CRUD milik sendiri dengan guard ownership, manajemen varian — termasuk recompute `min_price`/`max_price` — serta upload/ganti/hapus foto produk dengan satu primary yang otomatis dipindah, maks. 10 foto & 3 MB per foto); **Katalog publik** (`GET /products` Bearer — hanya produk aktif dari toko aktif di kategori aktif dengan minimal satu varian aktif; filter `store_id`/`category_id`/`search` pada nama, pagination, tanpa preload varian/gambar; `GET /products/:id` untuk produk katalog-visible terbuka bagi semua user login dengan varian aktif saja, sedangkan pemilik/admin tetap melihat produk secara penuh); **Address** (CRUD alamat milik sendiri — `GET/POST/PATCH/DELETE /addresses` — dengan tepat satu `is_default`: alamat pertama otomatis default, pindah default via `PATCH is_default:true`, hapus default ditolak 409 selama masih ada alamat lain kecuali satu-satunya alamat; field termasuk `district` wajib untuk snapshot order); **Cart** (cart milik sendiri — `GET /cart` dengan subtotal dari harga varian terkini di server, `POST /cart/items` dengan `{variant_id, quantity}` yang digabung bila varian sama, `PATCH /cart/items/:id` set quantity, `DELETE /cart/items/:id`, `DELETE /cart`; validasi purchasable mengikuti kriteria katalog — varian, produk, toko, dan kategori aktif — dan qty ≤ stok dalam transaksi dengan baris varian dikunci; stok belum dikurangi di tahap ini); **Order** (checkout & list/detail — `POST /orders` dengan `{address_id}` membuat satu order per toko dalam satu transaksi: varian dikunci & divalidasi ulang sebagai purchasable, stok dikurangi, harga dan alamat pengiriman disnapshot ke order, cart dikosongkan; gagal validasi satu toko me-rollback seluruh checkout; `GET /orders` & `GET /orders/:id` untuk buyer, `GET /seller/orders` & `GET /seller/orders/:id` untuk seller toko sendiri — order asing selalu 404; status awal `pending_payment`); **Transisi status order** (seller pemilik toko/admin konfirmasi pembayaran manual `pending_payment → paid` dengan `paid_at` tercatat, seller `ship` `paid → shipped`, buyer `complete` `shipped → completed`, buyer/seller `cancel` sebelum dikirim dari `pending_payment`/`paid` dengan stok dikembalikan dalam transaksi yang sama; transisi di luar status asal yang diizinkan — termasuk cancel ganda — ditolak 409, order asing tetap 404); **Ganti password** (`POST /auth/change-password` Bearer Auth — verifikasi password lama, aturan password baru sama dengan signup termasuk batas 72 byte bcrypt, password baru harus berbeda, update hash bersyarat/compare-and-swap, semua sesi dicabut via Redis SCAN + blacklist, email notifikasi best-effort).
- **Belum:** forgot/reset password adalah stretch; payment gateway, shipment, voucher, wallet, campaign, review, chat, notification masuk roadmap.

## Endpoint aktif (`/api/v1`)
- `GET /health`
- `POST /auth/signup` · `POST /auth/verify-otp` · `POST /auth/resend-otp`
- `POST /auth/login` · `POST /auth/refresh` · `POST /auth/logout` (Bearer Auth)
- `POST /auth/change-password` (Bearer Auth) — ganti password + cabut semua sesi
- `GET /users/me` (Bearer Auth)
- `PATCH /users/me` (Bearer Auth) — ubah nama/telepon
- `PUT /users/me/avatar` (Bearer Auth, multipart field `avatar`) — upload/ganti foto profil
- `DELETE /users/me/avatar` (Bearer Auth) — hapus foto profil
- `GET /uploads/avatars/<file>` (Public) — file avatar (static serving, prefix `/uploads`)

Store:
- `POST /stores` (Bearer Auth) — daftar toko (status `pending` sampai disetujui)
- `GET /stores/me` · `PATCH /stores/me` (Bearer Auth) — baca/ubah toko sendiri
- `PUT /stores/me/logo` · `DELETE /stores/me/logo` (Bearer Auth, multipart field `logo`)
- `PUT /stores/me/banner` · `DELETE /stores/me/banner` (Bearer Auth, multipart field `banner`)
- `GET /admin/stores` · `PATCH /admin/stores/:id/approve` · `PATCH /admin/stores/:id/reject` (Admin)

Category:
- `GET /categories` (Bearer Auth) — hanya kategori aktif
- `GET /categories/:id` (Bearer Auth)
- `GET /admin/categories` · `POST /admin/categories` · `PATCH /admin/categories/:id` · `DELETE /admin/categories/:id` (Admin) — `GET` termasuk kategori nonaktif

Product:
- `POST /products` (Bearer Auth, toko active) — produk + minimal 1 varian
- `GET /products` (Bearer Auth) — katalog: produk aktif dari toko aktif di kategori aktif dengan minimal satu varian aktif; filter `store_id`, `category_id`, `search` (nama); pagination
- `GET /products/me` (Bearer Auth) — produk milik seller
- `GET /products/:id` (Bearer Auth; pemilik/admin: semua produk, user login lain: hanya produk katalog-visible dengan varian aktif saja)
- `PATCH /products/:id` · `DELETE /products/:id` (Bearer Auth, pemilik)
- `POST /products/:id/variants` · `PATCH /products/:id/variants/:variantId` · `DELETE /products/:id/variants/:variantId` (Bearer Auth, pemilik)
- `POST /products/:id/images` (Bearer Auth, pemilik, multipart field `image`)
- `PATCH /products/:id/images/:imageId` · `DELETE /products/:id/images/:imageId` (Bearer Auth, pemilik)
- `GET /uploads/products/<file>` (Public) — foto produk

Address:
- `GET /addresses` (Bearer Auth) — list alamat milik sendiri (pagination; default pertama)
- `POST /addresses` (Bearer Auth) — tambah alamat (alamat pertama otomatis default)
- `PATCH /addresses/:id` (Bearer Auth, pemilik) — ubah alamat / pindah default (`is_default:true`)
- `DELETE /addresses/:id` (Bearer Auth, pemilik) — hapus alamat (default ditolak 409 bila masih ada alamat lain)

Cart:
- `GET /cart` (Bearer Auth) — cart milik sendiri (item + subtotal dari harga varian terkini)
- `POST /cart/items` (Bearer Auth) — tambah item `{variant_id, quantity}`; varian yang sama digabung, qty total ≤ stok
- `PATCH /cart/items/:id` (Bearer Auth, pemilik) — set quantity item (≤ stok)
- `DELETE /cart/items/:id` (Bearer Auth, pemilik) — hapus item
- `DELETE /cart` (Bearer Auth) — kosongkan cart

Order:
- `POST /orders` (Bearer Auth) — checkout `{address_id}`: satu order per toko, stok dikurangi & cart dikosongkan dalam satu transaksi, harga/alamat disnapshot; cart kosong / varian tidak tersedia / stok kurang → 422 dan rollback penuh, alamat asing → 404
- `GET /orders` · `GET /orders/:id` (Bearer Auth) — order milik buyer sendiri (list: pagination, tanpa items; detail: dengan items)
- `GET /seller/orders` · `GET /seller/orders/:id` (Bearer Auth) — order toko sendiri (tanpa toko → 404 `store not found`)
- `PATCH /seller/orders/:id/confirm-payment` (Bearer Auth) — konfirmasi pembayaran manual: `pending_payment → paid` + `paid_at` (seller pemilik toko)
- `PATCH /admin/orders/:id/confirm-payment` (Admin) — sama seperti di atas, untuk admin
- `PATCH /seller/orders/:id/ship` (Bearer Auth) — `paid → shipped` (seller pemilik toko)
- `PATCH /orders/:id/complete` (Bearer Auth) — `shipped → completed` (buyer pemilik order)
- `PATCH /orders/:id/cancel` (Bearer Auth) — buyer batalkan sebelum dikirim (`pending_payment`/`paid` → `cancelled`, stok dikembalikan dalam transaksi)
- `PATCH /seller/orders/:id/cancel` (Bearer Auth) — seller batalkan order tokonya sebelum dikirim (stok dikembalikan dalam transaksi); transisi di luar status asal → 409, cancel ganda ditolak

## Scope MVP portofolio (terkunci)

> Target mulai melamar kerja: minggu ini (per 2026-12-14). Scope proyek dibekukan agar satu alur demo yang utuh selesai dan bisa dipakai melamar. Fitur di luar daftar di bawah tidak dikerjakan sebelum MVP selesai; ide baru yang muncul ditulis ke roadmap, bukan langsung dikerjakan.

**Kriteria selesai MVP:** satu alur demo berjalan dari awal sampai akhir — user daftar & login → admin approve toko → seller/admin buat kategori → seller buat produk + varian + foto → buyer browse katalog → buyer isi alamat → buyer masukkan produk ke cart → buyer checkout → seller konfirmasi pembayaran manual → seller kirim → buyer terima/selesaikan order. Cancel order sebelum dikirim mengembalikan stok.

**Keputusan yang terkunci:**

- Checkout di-split per toko: satu transaksi checkout membuat satu order per toko; bila satu toko gagal validasi stok, seluruh checkout rollback.
- Pembayaran bersifat manual: transfer terjadi di luar sistem, lalu seller pemilik toko atau admin mengonfirmasi pembayaran (`pending_payment → paid`). Ini bukan integrasi payment gateway dan harus ditulis apa adanya di README.
- Stok diverifikasi dan dikurangi saat checkout dalam transaksi (baris varian dikunci), bukan saat item ditambahkan ke cart. Harga order disnapshot ke `order_items` dari harga varian di server; total tidak pernah dipercaya dari client.
- Snapshot alamat pengiriman disimpan di order (selain `address_id`) agar riwayat order tidak berubah saat user mengedit alamatnya.

**Sisa langkah MVP (urut pengerjaan):**

1. ✅ **Order: checkout, list & detail** — `POST /orders` dengan `{address_id}`; transaksi checkout + pengosongan cart; `GET /orders` & `GET /orders/:id` untuk buyer, `GET /seller/orders` & detailnya untuk seller. Status order: `pending_payment`, `paid`, `shipped`, `completed`, `cancelled`. *(Selesai 2026-12-14.)*
2. ✅ **Order: transisi status** — seller/admin konfirmasi pembayaran (`pending_payment → paid`, catat `paid_at`), seller `ship` (`paid → shipped`), buyer `complete` (`shipped → completed`), buyer/seller `cancel` sebelum dikirim dengan stok dikembalikan dalam transaksi dan cancel ganda ditolak. Test integrasi checkout dan cancel-restore dikerjakan pada langkah ini. *(Selesai 2026-12-14.)*
3. ✅ **Ganti password** — `POST /auth/change-password` (Bearer Auth): verifikasi password lama, validasi password baru mengikuti aturan signup yang sudah ada (termasuk batas 72 byte), tolak password baru yang sama, update hash compare-and-swap, cabut semua sesi (refresh session dihapus + access token di-blacklist), email notifikasi best-effort. *Diverifikasi end-to-end 2026-12-15: 15 skenario lulus (validasi, guard, dua sesi tercabut, refresh lama ditolak, login password lama gagal, login password baru berhasil).*
4. ✅ **Packaging portofolio** — README final (status MVP complete, alur demo, keputusan desain, batasan & roadmap), koleksi API (Hoppscotch export) masuk repo di `api-collection/` tanpa data sensitif, dan verifikasi akhir `gofmt -l .`, `go build ./...`, `go vet ./...`. *(Selesai 2026-12-15.)*

**Aturan pengerjaan:**

- Satu langkah di atas = satu batch kerja. Tidak ada refactor/perapihan di tengah langkah, kecuali bug yang menghalangi langkah itu sendiri.
- Pola wiring mengikuti domain yang sudah ada: `entity → repository → service → controller → router`, didaftarkan di AutoMigrate (`infrastructure/datastore/gorm.go`) dan `cmd/api/main.go`, guard auth mengikuti pola endpoint `/me` yang sudah ada.
- Setiap langkah selesai: dicoba lewat Postman/curl (alur sukses + guard utama) dan bagian dokumen ini diperbarui.

## Stretch (hanya setelah MVP + packaging selesai)

Urut prioritas. Dengan target melamar minggu ini, stretch diasumsikan dipotong kecuali MVP selesai lebih cepat dari perkiraan.

1. `docker-compose` untuk PostgreSQL + Redis agar reviewer mudah menjalankan proyek lokal.
2. Forgot/reset password (menggunakan pola OTP/email yang sudah ada).
3. Deploy demo publik.

## Roadmap (dibekukan, bukan blocker MVP)

- Payment gateway sungguhan (gantikan konfirmasi pembayaran manual).
- Shipment: hitung ongkir & resi (saat ini status dikirim manual oleh seller).
- Voucher/promo, wallet, campaign.
- Review/rating, chat, notification.
- Refund.

*Last updated: 2026-12-15*
