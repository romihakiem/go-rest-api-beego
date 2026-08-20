# Go REST API Skeleton — Beego

REST API skeleton menggunakan **[Beego](https://beego.vip/)**, **MySQL + GORM**, **JWT authentication**, full **CRUD**, dan **graceful shutdown**.

Beego adalah framework **MVC penuh** (bukan sekadar router tipis seperti Gin/Echo/Fiber), jadi beberapa keputusan desain di skeleton ini sengaja beda dari skeleton lainnya — semuanya dijelaskan di bawah supaya tidak terlihat seperti inkonsistensi/kesalahan.

## Fitur

- Controller berbasis `web.Controller` (Beego menyebutnya **Controller**, bukan **Handler**), routing lewat `web.NSNamespace` / `web.NSRouter`.
- Autentikasi JWT: Register, Login, Me (`/api/auth/*`).
- Full CRUD untuk resource `Item` dengan ownership check (user hanya bisa update/delete item miliknya sendiri; admin bisa semua).
- Pagination sebagai utility (`utils/pagination.go`) — `ParsePagination(c)` & `BuildPagination(page, limit, total)` — konsisten dengan skeleton Gin/Echo/Fiber.
- Password di-hash bcrypt, tidak pernah dikembalikan di response (`json:"-"`).
- Tetap pakai **GORM** (bukan `beego/orm`) supaya skema `User`/`Item` identik persis dengan 6 skeleton lain.
- GORM AutoMigrate otomatis membuat tabel `users` dan `items` beserta foreign key.
- Graceful shutdown: `web.BeeApp.Handlers` (router internal Beego) dibungkus manual di `http.Server{}` sendiri supaya bisa pakai `srv.Shutdown(ctx)` seperti skeleton native/httprouter/Gorilla Mux/Gin.

## Struktur Folder

```
go-rest-api-beego/
├── main.go                    # Entry point + graceful shutdown (bungkus web.BeeApp.Handlers)
├── go.mod
├── .env.example
├── config/
│   └── database.go            # Koneksi MySQL (GORM) + AutoMigrate + var DB global
├── models/
│   ├── user.go                # Schema User (GORM)
│   └── item.go                # Schema Item (GORM)
├── middleware/
│   └── auth.go                # RequireAuth/RequireAdmin (guard clause, BUKAN middleware pembungkus)
├── controllers/                # <- bukan "handlers", istilah khas Beego (MVC)
│   ├── health_controller.go   # GET /health (auto-routing REST)
│   ├── auth_controller.go     # Register, Login, Me
│   └── item_controller.go     # CRUD Item (pakai utils.Pagination)
├── routers/                    # <- bukan "routes", istilah khas Beego
│   └── router.go               # NSNamespace/NSRouter untuk /api/auth & /api/items
└── utils/
    ├── jwt.go                 # Generate & parse JWT
    ├── password.go            # Hash & verify bcrypt
    ├── response.go            # Helper response JSON (c.Data["json"] + c.ServeJSON())
    └── pagination.go          # Helper pagination (ParsePagination, BuildPagination)
```

## Tiga Perbedaan Filosofis Penting vs Skeleton Lain

### 1. Penamaan folder: `controllers`/`routers`, bukan `handlers`/`routes`

Beego secara historis adalah framework MVC (mirip Rails/Laravel), dan komunitasnya selalu menyebut lapisan ini "Controller" dan "Router" — bukan "Handler". Skeleton ini sengaja ikut konvensi tersebut supaya terasa alami buat siapa pun yang sudah familiar dengan Beego, meski secara fungsi perannya sama persis dengan `handlers/` & `routes/` di 6 skeleton lain.

### 2. Akses DB lewat variable global `config.DB`, bukan field struct

Di skeleton lain (native, Gin, dll), dependency DB disuntikkan lewat field struct: `ItemHandler{DB: db}`. Di Beego, ini **tidak bisa dipakai** dengan aman: saat kamu daftarkan `&controllers.ItemController{}` ke router, Beego **membuat instance controller BARU lewat reflection untuk setiap request masuk** — field apa pun yang kamu set manual pada instance yang kamu daftarkan di `routers.Init()` tidak ikut terbawa ke instance yang benar-benar memproses request. Solusi paling umum di ekosistem Beego adalah variable package-level (`config.DB`), yang dipakai skeleton ini.

### 3. Proteksi route lewat guard clause di awal action, bukan middleware pembungkus

Di Gin/Echo/Fiber, satu route = satu method HTTP = bisa dipasangi middleware spesifik. Di Beego, satu baris router bisa memetakan **beberapa HTTP method sekaligus ke controller yang sama**:

```go
web.NSRouter("/", &controllers.ItemController{}, "get:List;post:Create")
```

`GET /api/items` (publik) dan `POST /api/items` (wajib login) ditangani controller yang sama tapi butuh proteksi berbeda — jadi tidak bisa dipasangi satu middleware di level router seperti framework lain. Solusinya, proteksi dipanggil sebagai guard clause di baris pertama action yang memang butuh login:

```go
func (c *ItemController) Create() {
    userID, _, ok := middleware.RequireAuth(&c.Controller)
    if !ok {
        return // response error sudah dikirim oleh RequireAuth
    }
    // ... lanjut proses Create
}
```

`List()` dan `Get()` tidak memanggil `RequireAuth`, jadi tetap publik.

> Beego sebenarnya juga punya sistem Filter/FilterChain (mirip middleware) lewat `web.InsertFilterChain(pattern, chain)`, tapi filter itu berbasis pattern URL, bukan per-HTTP-method — jadi untuk kasus "GET publik, POST perlu login di path yang sama" pola guard clause di atas lebih eksplisit dan lebih mudah dipahami. `middleware.RequireAdmin(c, role)` disediakan untuk endpoint yang butuh role admin, dipanggil setelah `RequireAuth`.

## Perbedaan Kunci vs Framework/Router Lain

| Aspek                | Native/httprouter/Gorilla Mux/Gin/Echo/Fiber | Beego                                                                                      |
| -------------------- | -------------------------------------------- | ------------------------------------------------------------------------------------------ |
| Istilah lapisan      | Handler                                      | **Controller** (MVC)                                                                       |
| Struktur route       | Router/Group                                 | **Namespace** (`web.NSNamespace`, `web.NSRouter`)                                          |
| Dependency Inject DB | Field struct (`Handler{DB: db}`)             | **Variable global** (`config.DB`) — lihat penjelasan #2 di atas                            |
| Proteksi route       | Middleware pembungkus per-route              | **Guard clause** di awal action — lihat penjelasan #3 di atas                              |
| Parse body JSON      | Bervariasi per framework                     | `json.NewDecoder(c.Ctx.Request.Body).Decode(&req)` (akses langsung `*http.Request` bawaan) |
| Ambil path param     | Bervariasi per framework                     | `c.Ctx.Input.Param(":id")`                                                                 |
| Ambil query param    | Bervariasi per framework                     | `c.GetString("key", "default")`                                                            |
| Kirim response       | Bervariasi per framework                     | `c.Data["json"] = obj; c.ServeJSON()`                                                      |
| Graceful shutdown    | `http.Server{}` manual / bawaan framework    | `http.Server{}` manual membungkus `web.BeeApp.Handlers`                                    |

## Setup

### 1. Requirements

- Go 1.21 atau lebih baru
- MySQL 5.7+ / 8.x

### 2. Install dependencies

```bash
cd go-rest-api-beego
go mod tidy
```

### 3. Buat file `.env`

```bash
cp .env.example .env
```

Isi `.env`:

```
APP_PORT=8080
APP_ENV=development

DB_USER=root
DB_PASSWORD=
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=test_go_api

JWT_SECRET=ganti-dengan-secret-yang-panjang-dan-acak
```

> Catatan: skeleton ini membaca env langsung dari `os.Getenv`, TIDAK memakai file konfigurasi khas Beego (`conf/app.conf`). Ini sengaja dilakukan supaya cara konfigurasi tetap konsisten dengan 6 skeleton lain. Kalau kamu lebih suka pakai `conf/app.conf` bawaan Beego, tinggal baca lewat `web.AppConfig.String("key")` sebagai gantinya.

### 4. Buat database

```sql
CREATE DATABASE test_go_api CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Tabel akan dibuat otomatis oleh GORM AutoMigrate saat aplikasi pertama kali dijalankan.

### 5. Jalankan aplikasi

```bash
go run main.go
```

Server berjalan di `http://localhost:8080`. Tekan `Ctrl+C` untuk melihat graceful shutdown bekerja.

## API Endpoints

### Auth

| Method | Endpoint             | Auth | Deskripsi                                   |
| ------ | -------------------- | ---- | ------------------------------------------- |
| POST   | `/api/auth/register` | ❌   | Registrasi user baru (role default: `user`) |
| POST   | `/api/auth/login`    | ❌   | Login, mengembalikan JWT                    |
| GET    | `/api/auth/me`       | ✅   | Ambil profil user yang sedang login         |

**Register**

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Romi","email":"romi@example.com","password":"secret123"}'
```

**Login**

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"romi@example.com","password":"secret123"}'
```

Response akan berisi `data.token` — gunakan sebagai Bearer token di endpoint yang protected.

**Me**

```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer <token>"
```

### Item (CRUD)

| Method | Endpoint          | Auth | Deskripsi                                                     |
| ------ | ----------------- | ---- | ------------------------------------------------------------- |
| GET    | `/api/items`      | ❌   | List item (support `?page=&limit=&category=&status=&search=`) |
| GET    | `/api/items/{id}` | ❌   | Detail 1 item                                                 |
| POST   | `/api/items`      | ✅   | Buat item baru (owner = user yang login)                      |
| PUT    | `/api/items/{id}` | ✅   | Update item (hanya owner/admin)                               |
| DELETE | `/api/items/{id}` | ✅   | Hapus item (hanya owner/admin)                                |

**Create Item**

```bash
curl -X POST http://localhost:8080/api/items \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Laptop","description":"Laptop bekas","category":"Elektronik","price":5000000,"stock":3}'
```

**List Item (dengan pagination)**

```bash
curl "http://localhost:8080/api/items?page=1&limit=10&category=Elektronik&search=lap"
```

Response `data.pagination`:

```json
{
  "success": true,
  "message": "Items fetched successfully",
  "data": {
    "items": [ ... ],
    "pagination": { "page": 1, "limit": 10, "total": 23, "total_pages": 3 }
  }
}
```

**Update Item**

```bash
curl -X PUT http://localhost:8080/api/items/1 \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"stock":10,"status":"inactive"}'
```

**Delete Item**

```bash
curl -X DELETE http://localhost:8080/api/items/1 \
  -H "Authorization: Bearer <token>"
```

### Response Format

Semua response mengikuti format standar:

```json
{
    "success": true,
    "message": "Login successful",
    "data": { "token": "...", "user": { "...": "..." } }
}
```

Response error:

```json
{
    "success": false,
    "error": "Invalid email or password"
}
```

## Menggunakan Utility Pagination di Controller Lain

```go
page, limit, offset := utils.ParsePagination(&c.Controller)

var total int64
config.DB.Model(&models.SomethingElse{}).Count(&total)

var rows []models.SomethingElse
config.DB.Offset(offset).Limit(limit).Find(&rows)

utils.Success(&c.Controller, http.StatusOK, "OK", map[string]interface{}{
    "rows":       rows,
    "pagination": utils.BuildPagination(page, limit, total),
})
```

## Catatan Pengembangan Lanjutan

- Untuk endpoint khusus admin, panggil `middleware.RequireAdmin(&c.Controller, role)` setelah `RequireAuth`, contoh:
    ```go
    userID, role, ok := middleware.RequireAuth(&c.Controller)
    if !ok {
        return
    }
    if !middleware.RequireAdmin(&c.Controller, role) {
        return
    }
    ```
- Jika perlu proteksi berbasis pattern URL yang lebih luas (bukan per-action), pelajari `web.InsertFilterChain` — cocok untuk kasus seperti rate limiting atau CORS yang memang berlaku ke banyak endpoint sekaligus, bukan kasus "sebagian method di path yang sama publik, sebagian perlu login" seperti di sini.
- Jika versi Beego yang ter-install ternyata mengekspos nama field/method berbeda untuk `web.BeeApp.Handlers` (bisa berubah antar versi minor), cek `go doc github.com/beego/beego/v2/server/web` setelah `go mod tidy`, atau sebagai fallback paling sederhana bisa langsung panggil `web.Run()` blocking (tanpa graceful shutdown custom) sambil menambahkan `web.BConfig.Listen.Graceful = true` untuk graceful shutdown bawaan Beego.
- Untuk refresh token / token blacklist, tambahkan tabel `refresh_tokens` dan endpoint terkait.
