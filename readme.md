# Payment Sandbox API

Backend untuk technical assessment: invoice, payment simulation, wallet top-up, refund, dan dashboard admin. Semua pembayaran hanya simulasi, tanpa payment gateway pihak ketiga.

## Stack

- Go + Gin
- PostgreSQL (GORM)
- Redis (session token dan cache profil)
- goose (migrasi database)
- swaggo (dokumentasi Swagger)

## Prasyarat

- Go sesuai versi di `go.mod`
- PostgreSQL 13 atau lebih baru (`gen_random_uuid()` sudah tersedia sejak versi 13)
- Redis 6 atau lebih baru
- goose:
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```
- swag:
  ```bash
  go install github.com/swaggo/swag/cmd/swag@latest
  ```
- air (opsional, untuk hot reload):
  ```bash
  go install github.com/air-verse/air@latest
  ```

## Konfigurasi

Buat file `.env` di root project. Makefile membaca file ini (`include .env`), jadi `make` akan gagal kalau file ini belum ada.

```env
APP_PORT=8080
APP_HOST=0.0.0.0
APP_MODE=development
APP_TIMEZONE=UTC
LOG_LEVEL=debug

DB_HOST=localhost
DB_PORT=5432
DB_NAME=dbo_test
DB_USERNAME=helloirfanaditya
DB_PASSWORD=pwdpwd
DB_SSL_MODE=disable
DB_TIMEZONE=UTC
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=5m

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_USERNAME=
REDIS_PASSWORD=
REDIS_DB=3
REDIS_MAX_RETRIES=3
REDIS_DIAL_TIMEOUT=5s
REDIS_READ_TIMEOUT=3s
REDIS_WRITE_TIMEOUT=3s
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONNS=2

JWT_SIGNATURE_KEY=ganti-dengan-string-acak-minimal-32-karakter
JWT_ACCESS_EXPIRES=60m
JWT_REFRESH_EXPIRES=168h

CORS_ALLOW_ORIGINS=http://localhost:3000
```

| Variabel | Wajib | Default | Keterangan |
|---|---|---|---|
| `APP_PORT` | tidak | `8080` | port server |
| `DB_*` | ya | — | koneksi PostgreSQL |
| `REDIS_*` | ya | `localhost:6379` | koneksi Redis |
| `JWT_SIGNATURE_KEY` | ya | — | kunci penandatanganan JWT, jangan dibagikan |
| `JWT_ACCESS_EXPIRES` | tidak | `15m` | masa berlaku access token |
| `JWT_REFRESH_EXPIRES` | tidak | `168h` | masa berlaku refresh token |
| `CORS_ALLOW_ORIGINS` | tidak | kosong | daftar origin, dipisah koma |

## Migrasi Database

Jalankan migrasi sekali sebelum server dijalankan:

```bash
make migrate-status   # lihat status migrasi
make migrate-up       # jalankan semua migrasi
```

Migrasi membuat tabel `users`, `wallets`, `invoices`, `payment_intents`, `refunds`, `topups`, dan `transactions`.

## Membuat Akun Admin

Role default untuk user yang mendaftar adalah `MERCHANT`. Admin dibuat manual:

1. Daftarkan akun lewat `POST /api/v1/auth/register`.
2. Ubah role-nya di database:
   ```sql
   UPDATE users SET role = 'ADMIN' WHERE email = 'admin@test.com';
   ```

Merchant yang mendaftar otomatis mendapat wallet dengan saldo 0.

## Menjalankan Server

```bash
make run              # go run ./cmd/api
make dev              # hot reload dengan air
make build            # build binary ke bin/
```

Setelah server jalan, log akan menampilkan `postgres connected` dan `redis connected`.

## Dokumentasi API (Swagger)

Setelah server jalan, buka:

```
http://localhost:8080/swagger/index.html
```

Cara memakai:

1. Login lewat `POST /auth/login`, lalu salin `accessToken`.
2. Klik **Authorize**, isi `Bearer <accessToken>`.
3. Pilih endpoint, klik **Try it out**.

Setiap kali anotasi atau DTO berubah, generate ulang dokumentasinya:

```bash
swag init -d cmd/api,internal -g main.go -o docs --parseInternal --parseDependency
```

Lalu restart server, karena dokumentasi dibaca saat startup.

## Daftar Endpoint

Semua path di bawah `/api/v1`.

**Auth**

| Method | Path | Akses |
|---|---|---|
| POST | `/auth/register` | publik |
| POST | `/auth/login` | publik |
| POST | `/auth/refresh` | publik |
| GET | `/auth/profile` | login |

**Invoice (merchant)**

| Method | Path | Keterangan |
|---|---|---|
| POST | `/invoices` | buat invoice, status PENDING |
| GET | `/invoices` | list dengan filter `status`, `search`, `from`, `to`, dan pagination |
| GET | `/invoices/{id}` | detail |
| PATCH | `/invoices/{id}` | ubah `description` dan/atau `dueDate`, hanya saat PENDING |
| DELETE | `/invoices/{id}` | hapus, ditolak kalau invoice sudah dibayar |

**Wallet (merchant)**

| Method | Path | Keterangan |
|---|---|---|
| GET | `/wallet` | lihat saldo |
| POST | `/wallet/topups` | buat top-up PENDING, saldo belum berubah |

**Payment (publik, akses lewat token)**

| Method | Path | Keterangan |
|---|---|---|
| GET | `/pay/{token}` | detail invoice untuk halaman pembayaran |
| POST | `/pay/{token}/intents` | pilih metode (`WALLET`, `VA_DUMMY`, `EWALLET_DUMMY`), buat intent PENDING |

**Refund (merchant)**

| Method | Path | Keterangan |
|---|---|---|
| POST | `/refunds/request` | request refund penuh untuk invoice yang sudah dibayar |
| GET | `/refunds` | list refund milik merchant |

**Admin** (butuh role ADMIN)

| Method | Path | Keterangan |
|---|---|---|
| PATCH | `/admin/topups/{id}/process` | set topup ke `SUCCESS` atau `FAILED` |
| POST | `/admin/payment-intents/{id}/status` | set intent ke `SUCCESS` atau `FAILED` |
| PATCH | `/admin/refunds/{id}/approve` | approve refund `REQUESTED` |
| PATCH | `/admin/refunds/{id}/reject` | reject refund `REQUESTED` |
| PATCH | `/admin/refunds/{id}/status` | process refund `APPROVED` ke `SUCCESS` atau `FAILED` |
| GET | `/admin/dashboard` | statistik, filter `merchantId`, `from`, `to` |

## Alur Singkat

**Top-up**
1. Merchant membuat top-up → status PENDING, saldo tidak berubah.
2. Admin set SUCCESS → saldo bertambah, ledger `TOPUP` tercatat, semua dalam satu transaksi.

**Pembayaran invoice**
1. Payer membuka `/pay/{token}`, lalu memilih metode → intent PENDING.
2. Admin set intent SUCCESS → invoice PAID, saldo merchant bertambah, ledger `PAYMENT` tercatat, dalam satu transaksi.
3. Admin set intent FAILED → hanya intent yang berubah, invoice tetap PENDING.

**Refund**
1. Merchant request refund untuk invoice yang sudah dibayar → REQUESTED.
2. Admin approve atau reject → APPROVED atau REJECTED.
3. Admin process SUCCESS → saldo merchant berkurang, ledger `REFUND` tercatat, dalam satu transaksi.

## Contoh Pengujian Cepat (curl)

```bash
# 1. daftar merchant
curl -X POST localhost:8080/api/v1/auth/register -H 'Content-Type: application/json' \
  -d '{"username":"merchant1","email":"m1@test.com","password":"secret123"}'

# 2. login
curl -X POST localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"m1@test.com","password":"secret123"}'

# 3. buat invoice (ganti TOKEN)
curl -X POST localhost:8080/api/v1/invoice/create -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"description":"Jasa desain","amount":150000,"dueDate":"2026-12-31"}'

# 4. buat intent sebagai payer (ganti PAYMENT_TOKEN)
curl -X POST localhost:8080/api/v1/pay/$PAYMENT_TOKEN/intents \
  -H 'Content-Type: application/json' -d '{"paymentMethod":"VA_DUMMY"}'
```

## Catatan dan Keterbatasan

- Satu invoice bisa memiliki beberapa payment intent PENDING. Hanya satu yang bisa SUCCESS, karena invoice dikunci saat berubah menjadi PAID.
- Endpoint `/pay/...` belum memiliki rate limit.
- Ketiga metode pembayaran adalah simulasi dengan perilaku yang sama. Dana selalu masuk ke wallet merchant pemilik invoice, karena payer tidak punya akun.
- Refund hanya bisa penuh. Satu payment hanya boleh memiliki satu refund aktif.
- Payment token tidak pernah dicatat dalam bentuk penuh di log.
- Ledger `transactions` menyimpan setiap perubahan saldo. `SUM(amount)` per wallet harus sama dengan `balance`.

## Struktur Folder

```
cmd/api/              entry point
internal/
  config/             konfigurasi dari env
  dto/                request dan response per domain
  handler/            HTTP handler per domain
  service/            business logic dan transaksi
  repository/         query database per domain
  model/              struct tabel
  middleware/         auth JWT, role, logger, recovery
  platform/           database, redis, logger, validation
  route/              registrasi route per domain
migrations/           file migrasi goose
docs/                 hasil generate swag
```
