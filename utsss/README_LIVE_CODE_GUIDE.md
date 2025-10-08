# Live Code Guide — Alumni API (Go Fiber + PostgreSQL + JWT)

Gunakan catatan ini saat ujian. Semua contoh siap copy–paste.

============================================================
A. Tambah Kolom/Tabel Alumni (pgAdmin) + Update Model
============================================================

1) Tambah kolom prestasi_khusus dan soft delete di tabel alumni (PostgreSQL)
-- Jalankan di pgAdmin: Query Tool
ALTER TABLE alumni
  ADD COLUMN IF NOT EXISTS prestasi_khusus text NULL,
  ADD COLUMN IF NOT EXISTS deleted_at timestamptz NULL;

CREATE INDEX IF NOT EXISTS idx_alumni_deleted_at ON alumni (deleted_at);

2) Update model app/model/alumni.go
type Alumni struct {
    PrestasiKhusus *string    `json:"prestasi_khusus" db:"prestasi_khusus"`
    DeletedAt      *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

Catatan:
- PrestasiKhusus cukup text; filter “punya prestasi” berarti kolom tidak NULL dan tidak kosong.
- DeletedAt dipakai untuk soft delete.

============================================================
B. Endpoint Baru: Filter “Prestasi Khusus”
============================================================

Tujuan: GET /api/alumni/filter?prestasi=true&page=1&limit=10

1) Route (config/app.go)
alumni := protected.Group("/alumni")
alumni.Get("/filter", func(c *fiber.Ctx) error {
    // optional logging
    return service.FilterAlumniByPrestasiService(c, db)
})

2) Service (app/service/alumni_service.go)
func FilterAlumniByPrestasiService(c *fiber.Ctx, db *sql.DB) error {
    prestasi := strings.ToLower(c.Query("prestasi", "true"))
    page, _ := strconv.Atoi(c.Query("page", "1"))
    limit, _ := strconv.Atoi(c.Query("limit", "10"))
    if page < 1 { page = 1 }
    if limit < 1 { limit = 10 }
    offset := (page - 1) * limit

    var where string
    switch prestasi {
    case "true", "1", "yes":
        where = "prestasi_khusus IS NOT NULL AND prestasi_khusus <> '' AND deleted_at IS NULL"
    case "false", "0", "no":
        where = "(prestasi_khusus IS NULL OR prestasi_khusus = '') AND deleted_at IS NULL"
    default:
        return c.Status(400).JSON(fiber.Map{"error": "prestasi must be true/false"})
    }

    // data
    rows, err := db.Query(`
        SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, prestasi_khusus, created_at, updated_at
        FROM alumni
        WHERE `+where+`
        ORDER BY id ASC
        LIMIT $1 OFFSET $2`, limit, offset)
    if err != nil { return c.Status(500).JSON(fiber.Map{"error": "db error"}) }
    defer rows.Close()

    var list []model.Alumni
    for rows.Next() {
        var a model.Alumni
        if err := rows.Scan(&a.ID,&a.NIM,&a.Nama,&a.Jurusan,&a.Angkatan,&a.TahunLulus,&a.Email,&a.NoTelepon,&a.Alamat,&a.PrestasiKhusus,&a.CreatedAt,&a.UpdatedAt); err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "scan error"})
        }
        list = append(list, a)
    }

    // count
    var total int
    if err := db.QueryRow(`SELECT COUNT(*) FROM alumni WHERE `+where).Scan(&total); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "count error"})
    }

    return c.JSON(fiber.Map{
        "success": true,
        "data":    list,
        "meta": fiber.Map{
            "page": page, "limit": limit, "total": total, "pages": (total+limit-1)/limit,
            "filter": fiber.Map{"prestasi": prestasi},
        },
    })
}

3) Test di Postman
GET http://localhost:3000/api/alumni/filter?prestasi=true&page=1&limit=10
Authorization: Bearer <TOKEN>

============================================================
C. Soft Delete (Alumni & Riwayat Pekerjaan)
============================================================

1) SQL (pgAdmin) — sudah menambah deleted_at di alumni (bagian A).
Untuk riwayat pekerjaan (pekerjaanalumni):
ALTER TABLE pekerjaanalumni
  ADD COLUMN IF NOT EXISTS deleted_at timestamptz NULL,
  ADD COLUMN IF NOT EXISTS deleted_by text NULL;

CREATE INDEX IF NOT EXISTS idx_pekerjaanalumni_deleted_at ON pekerjaanalumni (deleted_at);

-- Jika ada unique aktif (mis. (alumni_id, pekerjaan_id)), gunakan partial unique:
-- DROP INDEX CONCURRENTLY IF EXISTS pekerjaanalumni_unique_pair;
CREATE UNIQUE INDEX CONCURRENTLY pekerjaanalumni_unique_pair_active
  ON pekerjaanalumni (alumni_id, pekerjaan_id)
  WHERE deleted_at IS NULL;

2) Repository — filter default
Tambahkan AND deleted_at IS NULL pada semua SELECT alumni / pekerjaanalumni.

3) “Delete” menjadi soft delete (contoh: pekerjaanalumni)
// app/service/pekerjaan_service.go
func SoftDeletePekerjaanAlumniService(c *fiber.Ctx, db *sql.DB) error {
    id := c.Params("id")
    username, _ := c.Locals("username").(string)

    res, err := db.Exec(`UPDATE pekerjaanalumni SET deleted_at = now(), deleted_by = $2 WHERE id = $1 AND deleted_at IS NULL`, id, username)
    if err != nil { return c.Status(500).JSON(fiber.Map{"error":"db error"}) }
    n, _ := res.RowsAffected()
    if n == 0 { return c.Status(404).JSON(fiber.Map{"error":"not found or already deleted"}) }
    return c.JSON(fiber.Map{"success": true, "message":"soft deleted"})
}

4) Restore (opsional)
// app/service/pekerjaan_service.go
func RestorePekerjaanAlumniService(c *fiber.Ctx, db *sql.DB) error {
    id := c.Params("id")
    res, err := db.Exec(`UPDATE pekerjaanalumni SET deleted_at = NULL, deleted_by = NULL WHERE id = $1 AND deleted_at IS NOT NULL`, id)
    if err != nil { return c.Status(500).JSON(fiber.Map{"error":"db error"}) }
    n, _ := res.RowsAffected()
    if n == 0 { return c.Status(404).JSON(fiber.Map{"error":"not found or not deleted"}) }
    return c.JSON(fiber.Map{"success": true, "message":"restored"})
}

5) Routes (config/app.go)
pekerjaan := protected.Group("/pekerjaanalumni")
pekerjaan.Delete("/:id", service.SoftDeletePekerjaanAlumniService)
pekerjaan.Post("/:id/restore", service.RestorePekerjaanAlumniService)

============================================================
D. Pagination + Sorting + Search (Pattern Ringkas)
============================================================

1) Service (contoh alumni list)
// app/service/alumni_service.go
func GetAlumniWithPaginationService(c *fiber.Ctx, db *sql.DB) error {
    page, _ := strconv.Atoi(c.Query("page","1"))
    limit, _ := strconv.Atoi(c.Query("limit","10"))
    search := c.Query("search","")
    sortBy := c.Query("sortBy","id")
    order  := strings.ToUpper(c.Query("order","ASC"))
    if page<1 { page=1 }; if limit<1 { limit=10 }
    offset := (page-1)*limit

    // whitelist kolom untuk ORDER BY (hindari SQL injection via fmt)
    allow := map[string]bool{"id":true,"nama":true,"nim":true,"jurusan":true,"created_at":true}
    if !allow[sortBy] { sortBy = "id" }
    if order != "DESC" { order = "ASC" }

    // filter search (ILIKE)
    like := "%"+search+"%"

    query := fmt.Sprintf(`
      SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, prestasi_khusus, created_at, updated_at
      FROM alumni
      WHERE deleted_at IS NULL
        AND (nama ILIKE $1 OR nim ILIKE $1 OR jurusan ILIKE $1 OR email ILIKE $1)
      ORDER BY %s %s
      LIMIT $2 OFFSET $3`, sortBy, order)

    rows, err := db.Query(query, like, limit, offset)
    if err != nil { return c.Status(500).JSON(fiber.Map{"error":"db error"}) }
    defer rows.Close()

    var data []model.Alumni
    for rows.Next() {
        var a model.Alumni
        if err := rows.Scan(&a.ID,&a.NIM,&a.Nama,&a.Jurusan,&a.Angkatan,&a.TahunLulus,&a.Email,&a.NoTelepon,&a.Alamat,&a.PrestasiKhusus,&a.CreatedAt,&a.UpdatedAt); err != nil {
            return c.Status(500).JSON(fiber.Map{"error":"scan error"})
        }
        data = append(data, a)
    }

    var total int
    if err := db.QueryRow(`
      SELECT COUNT(*) FROM alumni
      WHERE deleted_at IS NULL
        AND (nama ILIKE $1 OR nim ILIKE $1 OR jurusan ILIKE $1 OR email ILIKE $1)
    `, like).Scan(&total); err != nil {
        return c.Status(500).JSON(fiber.Map{"error":"count error"})
    }

    return c.JSON(fiber.Map{
        "success": true,
        "data": data,
        "meta": fiber.Map{
            "page":page,"limit":limit,"total":total,"pages":(total+limit-1)/limit,
            "sortBy":sortBy,"order":order,"search":search,
        },
    })
}

2) Contoh Postman
GET /api/alumni?page=1&limit=5&sortBy=nama&order=asc&search=Yuki

============================================================
E. Tambah Role Baru (JWT + RBAC)
============================================================

1) DB (pgAdmin) — tambah enum sederhana via CHECK
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS role text NOT NULL DEFAULT 'user',
  ADD CONSTRAINT users_role_check CHECK (role IN ('admin','user','moderator'));

-- Buat user moderator contoh (password hash sesuaikan):
INSERT INTO users (username,email,password_hash,role)
VALUES ('mod1','mod1@mail.com','$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi','moderator');

2) Claims JWT (utils/jwt.go)
- Sudah memuat Role dalam claims; tidak perlu ubah bila sudah ada.

3) Middleware RBAC (middleware/auth.go)
func RoleAllowed(roles ...string) fiber.Handler {
    allowed := make(map[string]struct{}, len(roles))
    for _, r := range roles { allowed[r] = struct{}{} }
    return func(c *fiber.Ctx) error {
        rv := c.Locals("role")
        role, ok := rv.(string)
        if !ok { return c.Status(401).JSON(fiber.Map{"error":"unauthorized"}) }
        if _, ok := allowed[role]; !ok {
            return c.Status(403).JSON(fiber.Map{"error":"forbidden"})
        }
        return c.Next()
    }
}

4) Route contoh (config/app.go)
adminOnly := protected.Group("/admin", middleware.RoleAllowed("admin"))
adminOnly.Get("/alumni", func(c *fiber.Ctx) error { return service.GetAlumniWithPaginationService(c, db) })

modOrAdmin := protected.Group("/mod", middleware.RoleAllowed("moderator","admin"))
modOrAdmin.Get("/review", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok":true}) })

5) Postman
- Login sebagai moderator -> gunakan token untuk akses /api/mod/review
- Endpoint /api/admin/* hanya bisa Admin.

============================================================
F. CRUD Pattern (Alumni) — Ringkas
============================================================

1) CREATE
// app/service/alumni_service.go
func CreateAlumniService(c *fiber.Ctx, db *sql.DB) error {
    var req struct {
        NIM string `json:"nim" validate:"required"`
        Nama string `json:"nama" validate:"required"`
        Jurusan string `json:"jurusan" validate:"required"`
        Angkatan int `json:"angkatan"`
        TahunLulus int `json:"tahun_lulus"`
        Email string `json:"email" validate:"required,email"`
        NoTelepon string `json:"no_telepon"`
        Alamat string `json:"alamat"`
        PrestasiKhusus *string `json:"prestasi_khusus"`
    }
    if err := c.BodyParser(&req); err != nil { return c.Status(400).JSON(fiber.Map{"error":"bad body"}) }

    var id int
    err := db.QueryRow(`
        INSERT INTO alumni (nim,nama,jurusan,angkatan,tahun_lulus,email,no_telepon,alamat,prestasi_khusus,created_at,updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,now(),now())
        RETURNING id`,
        req.NIM,req.Nama,req.Jurusan,req.Angkatan,req.TahunLulus,req.Email,req.NoTelepon,req.Alamat,req.PrestasiKhusus,
    ).Scan(&id)
    if err != nil { return c.Status(500).JSON(fiber.Map{"error":"insert error"}) }

    return c.Status(201).JSON(fiber.Map{"id": id, "message":"created"})
}

2) READ (by ID) harus pastikan deleted_at IS NULL
SELECT ... FROM alumni WHERE id=$1 AND deleted_at IS NULL;

3) UPDATE
UPDATE alumni SET nama=$1, jurusan=$2, prestasi_khusus=$3, updated_at=now()
WHERE id=$4 AND deleted_at IS NULL;

4) DELETE -> gunakan Soft Delete (lihat bagian C)
UPDATE alumni SET deleted_at=now() WHERE id=$1 AND deleted_at IS NULL;

============================================================
G. Ringkasan Endpoint Postman
============================================================

Auth:
- POST /api/login  -> dapatkan token (admin/moderator/user)

Alumni:
- GET  /api/alumni?page=&limit=&sortBy=&order=&search=
- GET  /api/alumni/filter?prestasi=true|false&page=&limit=
- GET  /api/alumni/:id
- POST /api/alumni        (Admin)
- PUT  /api/alumni/:id    (Admin)
- DELETE /api/alumni/:id  (Soft delete, Admin)

Pekerjaan Alumni (riwayat):
- GET  /api/pekerjaan?page=&limit=&sortBy=&order=&search=
- GET  /api/pekerjaanalumni/:id
- DELETE /api/pekerjaanalumni/:id         (Soft delete)
- POST   /api/pekerjaanalumni/:id/restore (Restore)

RBAC:
- GET /api/admin/alumni   (Admin)
- GET /api/mod/review     (Moderator, Admin)

Checklist Cepat Saat Ujian:
- Tambah kolom? -> ALTER TABLE + update model + scan fields.
- Filter baru? -> Route + Service + WHERE condition + pagination meta.
- Soft delete? -> tambah deleted_at + filter WHERE deleted_at IS NULL + UPDATE untuk delete + (opsional) restore.
- Sorting/search baru? -> whitelist kolom, validasi order, ILIKE %search%.
- Role baru? -> update CHECK role, buat user baru, pakai middleware RoleAllowed.
- CRUD? -> BodyParser + validasi + INSERT/SELECT/UPDATE dengan deleted_at guard.

Good luck!
