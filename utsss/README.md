# Alumni Management System with JWT Authentication

## Setup Instructions

### 1. Database Setup
\`\`\`bash
# Install PostgreSQL and create database
psql -U postgres -f scripts/create_database.sql
\`\`\`

### 2. Environment Variables
Create a `.env` file with:
\`\`\`
APP_PORT=3000
API_KEY=your-api-key-here
DB_DSN=postgres://username:password@localhost:5432/alumni_db?sslmode=disable
JWT_SECRET=your-secret-key-min-32-characters-long-for-jwt-signing
\`\`\`

### 3. Run Application
\`\`\`bash
go mod tidy
go run main.go
\`\`\`

## API Testing with Postman

### Authentication
**Login to get JWT token:**
\`\`\`
POST http://localhost:3000/api/login
Content-Type: application/json

{
  "username": "admin",
  "password": "123456"
}
\`\`\`

**Response:**
\`\`\`json
{
  "success": true,
  "message": "Login berhasil",
  "data": {
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@university.com",
      "role": "admin"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
\`\`\`

### Alumni CRUD Operations

**GET /api/alumni** - Get all alumni (Admin & User)
\`\`\`
GET http://localhost:3000/api/alumni
Authorization: Bearer YOUR_TOKEN_HERE
\`\`\`

**GET /api/alumni/:id** - Get alumni by ID (Admin & User)
\`\`\`
GET http://localhost:3000/api/alumni/1
Authorization: Bearer YOUR_TOKEN_HERE
\`\`\`

**POST /api/alumni** - Create new alumni (Admin only)
\`\`\`
POST http://localhost:3000/api/alumni
Authorization: Bearer ADMIN_TOKEN_HERE
Content-Type: application/json

{
  "nim": "2023001",
  "nama": "Test Alumni",
  "jurusan": "Informatika",
  "angkatan": 2023,
  "tahun_lulus": 2027,
  "email": "test@email.com",
  "no_telepon": "081234567890",
  "alamat": "Surabaya"
}
\`\`\`

**PUT /api/alumni/:id** - Update alumni (Admin only)
\`\`\`
PUT http://localhost:3000/api/alumni/1
Authorization: Bearer ADMIN_TOKEN_HERE
Content-Type: application/json

{
  "nama": "Updated Name",
  "jurusan": "Sistem Informasi",
  "angkatan": 2021,
  "tahun_lulus": 2025,
  "email": "updated@email.com",
  "no_telepon": "081234567890",
  "alamat": "Jakarta"
}
\`\`\`

**DELETE /api/alumni/:id** - Delete alumni (Admin only)
\`\`\`
DELETE http://localhost:3000/api/alumni/1
Authorization: Bearer ADMIN_TOKEN_HERE
\`\`\`

### Pekerjaan Alumni CRUD Operations

**GET /api/pekerjaan** - Get all jobs (Admin & User)
\`\`\`
GET http://localhost:3000/api/pekerjaan
Authorization: Bearer YOUR_TOKEN_HERE
\`\`\`

**GET /api/pekerjaan/:id** - Get job by ID (Admin & User)
\`\`\`
GET http://localhost:3000/api/pekerjaan/1
Authorization: Bearer YOUR_TOKEN_HERE
\`\`\`

**GET /api/pekerjaan/alumni/:alumni_id** - Get jobs by alumni ID (Admin only)
\`\`\`
GET http://localhost:3000/api/pekerjaan/alumni/1
Authorization: Bearer ADMIN_TOKEN_HERE
\`\`\`

**POST /api/pekerjaan** - Create new job (Admin only)
\`\`\`
POST http://localhost:3000/api/pekerjaan
Authorization: Bearer ADMIN_TOKEN_HERE
Content-Type: application/json

{
  "alumni_id": 1,
  "nama_perusahaan": "PT Test Company",
  "posisi_jabatan": "Software Developer",
  "bidang_industri": "Technology",
  "lokasi_kerja": "Jakarta",
  "gaji_range": "8-12 juta",
  "tanggal_mulai_kerja": "2025-01-01",
  "status_pekerjaan": "aktif",
  "deskripsi_pekerjaan": "Developing web applications"
}
\`\`\`

**PUT /api/pekerjaan/:id** - Update job (Admin only)
\`\`\`
PUT http://localhost:3000/api/pekerjaan/1
Authorization: Bearer ADMIN_TOKEN_HERE
Content-Type: application/json

{
  "nama_perusahaan": "Updated Company",
  "posisi_jabatan": "Senior Developer",
  "bidang_industri": "Technology",
  "lokasi_kerja": "Surabaya",
  "gaji_range": "12-15 juta",
  "tanggal_mulai_kerja": "2025-01-01",
  "status_pekerjaan": "aktif",
  "deskripsi_pekerjaan": "Leading development team"
}
\`\`\`

**DELETE /api/pekerjaan/:id** - Delete job (Admin only)
\`\`\`
DELETE http://localhost:3000/api/pekerjaan/1
Authorization: Bearer ADMIN_TOKEN_HERE
\`\`\`

## Default Users
- **Admin**: username: `admin`, password: `123456`
- **User**: username: `user1`, password: `123456`

## Notes
- All protected endpoints require `Authorization: Bearer TOKEN` header
- Admin-only endpoints will return 403 Forbidden for regular users
- Tokens expire after 24 hours
