# Module 6 - Pagination, Sorting & Search Testing Guide

## 🚀 Fitur yang Sudah Diimplementasikan

### ✅ Alumni Endpoint dengan Pagination
- **URL**: `GET /alumni`
- **Fungsi Service**: `GetAlumniWithPaginationService`
- **Repository**: `GetAlumniWithPagination`, `CountAlumni`

### ✅ Pekerjaan Endpoint dengan Pagination  
- **URL**: `GET /pekerjaan`
- **Fungsi Service**: `GetPekerjaanWithPaginationService`
- **Repository**: `GetPekerjaanWithPagination`, `CountPekerjaan`

## 📋 Parameter Query yang Tersedia

| Parameter | Default | Deskripsi | Contoh |
|-----------|---------|-----------|---------|
| `page` | 1 | Halaman yang ingin ditampilkan | `page=2` |
| `limit` | 10 | Jumlah data per halaman | `limit=5` |
| `sortBy` | id | Kolom untuk sorting | `sortBy=nama` |
| `order` | asc | Urutan sorting (asc/desc) | `order=desc` |
| `search` | "" | Keyword pencarian | `search=john` |

### Kolom Sorting Alumni:
- `id`, `nim`, `nama`, `jurusan`, `angkatan`, `tahun_lulus`, `created_at`

### Kolom Sorting Pekerjaan:
- `id`, `nama_perusahaan`, `posisi_jabatan`, `bidang_industri`, `lokasi_kerja`, `status_pekerjaan`, `tanggal_mulai_kerja`, `created_at`

## 🧪 Testing dengan Postman

### 1. Basic Pagination - Alumni
\`\`\`
GET http://localhost:8080/alumni
\`\`\`

### 2. Alumni dengan Parameter Lengkap
\`\`\`
GET http://localhost:8080/alumni?page=1&limit=5&sortBy=nama&order=asc&search=budi
\`\`\`

### 3. Basic Pagination - Pekerjaan
\`\`\`
GET http://localhost:8080/pekerjaan
\`\`\`

### 4. Pekerjaan dengan Parameter Lengkap
\`\`\`
GET http://localhost:8080/pekerjaan?page=2&limit=3&sortBy=nama_perusahaan&order=desc&search=teknologi
\`\`\`

### 5. Search Alumni berdasarkan NIM
\`\`\`
GET http://localhost:8080/alumni?search=434231
\`\`\`

### 6. Search Pekerjaan berdasarkan Posisi
\`\`\`
GET http://localhost:8080/pekerjaan?search=developer
\`\`\`

### 7. Sorting Alumni berdasarkan Angkatan (Descending)
\`\`\`
GET http://localhost:8080/alumni?sortBy=angkatan&order=desc
\`\`\`

### 8. Pagination Halaman 3 dengan Limit 2
\`\`\`
GET http://localhost:8080/alumni?page=3&limit=2
\`\`\`

## 📊 Format Response yang Diharapkan

\`\`\`json
{
  "message": "Berhasil mengambil data alumni",
  "success": true,
  "data": [
    {
      "id": 1,
      "nim": "434231101",
      "nama": "Budi Santoso",
      "jurusan": "Teknik Informatika",
      "angkatan": 2019,
      "tahun_lulus": 2023,
      "email": "budi@email.com",
      "no_telepon": "081234567890",
      "alamat": "Surabaya",
      "komisariat": "Surabaya",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 50,
    "pages": 5,
    "sortBy": "id",
    "order": "asc",
    "search": ""
  }
}
\`\`\`

## 🔧 Troubleshooting

### Error: "undefined: service.GetAlumniWithPaginationService"

**Solusi:**
1. Pastikan semua file sudah di-save
2. Restart Go server dengan `go run main.go`
3. Cek import di route/route.go:
   \`\`\`go
   import (
       "database/sql"
       "clean-arch/app/service"
       "github.com/gofiber/fiber/v2"
   )
   \`\`\`

### Error: "function not found"

**Solusi:**
1. Cek apakah fungsi ada di service file
2. Pastikan nama fungsi sama persis
3. Build ulang project: `go mod tidy && go run main.go`

## 📝 Checklist Testing

- [ ] GET /alumni (basic)
- [ ] GET /alumni dengan pagination
- [ ] GET /alumni dengan sorting
- [ ] GET /alumni dengan search
- [ ] GET /alumni dengan kombinasi semua parameter
- [ ] GET /pekerjaan (basic)
- [ ] GET /pekerjaan dengan pagination
- [ ] GET /pekerjaan dengan sorting
- [ ] GET /pekerjaan dengan search
- [ ] GET /pekerjaan dengan kombinasi semua parameter

## 🎯 Expected Output Sesuai Module 6

Response harus mengandung:
1. **Data array** - List alumni/pekerjaan sesuai filter
2. **Meta object** - Informasi pagination (page, limit, total, pages, sortBy, order, search)
3. **Success message** - Status berhasil/gagal
4. **HTTP Status Code** - 200 untuk sukses, 500 untuk error

Semua fitur sudah diimplementasikan sesuai requirement Tugas 6!
