# Panduan Penggunaan API dengan Pagination, Sorting & Search

## Fitur Baru Modul 6

### 1. Pagination
- **Parameter**: `page` (default: 1), `limit` (default: 10)
- **Contoh**: `?page=2&limit=5`

### 2. Sorting
- **Parameter**: `sortBy`, `order` (asc/desc)
- **Alumni sortBy**: id, nim, nama, jurusan, angkatan, tahun_lulus, created_at
- **Pekerjaan sortBy**: id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, status_pekerjaan, tanggal_mulai_kerja, created_at
- **Contoh**: `?sortBy=nama&order=desc`

### 3. Search
- **Parameter**: `search`
- **Alumni**: Mencari di nama, nim, jurusan, email
- **Pekerjaan**: Mencari di nama_perusahaan, posisi_jabatan, bidang_industri, nama alumni
- **Contoh**: `?search=teknik`

## Endpoint Baru dengan Pagination

### GET /alumni (dengan pagination)
\`\`\`
GET http://localhost:3000/alumni?page=1&limit=10&sortBy=nama&order=asc&search=ahmad
Authorization: Bearer YOUR_JWT_TOKEN
\`\`\`

**Response Format:**
\`\`\`json
{
  "success": true,
  "message": "Berhasil mengambil data alumni",
  "data": [
    {
      "id": 1,
      "nim": "2019001",
      "nama": "Ahmad Rizki Pratama",
      "jurusan": "Teknik Informatika",
      "angkatan": 2019,
      "tahun_lulus": 2023,
      "komisariat": "Surabaya",
      "email": "ahmad.rizki@email.com",
      "no_telepon": "081234567001",
      "alamat": "Jl. Merdeka No. 1, Surabaya",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 50,
    "pages": 5,
    "sortBy": "nama",
    "order": "asc",
    "search": "ahmad"
  }
}
\`\`\`

### GET /pekerjaan (dengan pagination)
\`\`\`
GET http://localhost:3000/pekerjaan?page=1&limit=10&sortBy=nama_perusahaan&order=desc&search=tokopedia
Authorization: Bearer YOUR_JWT_TOKEN
\`\`\`

**Response Format:**
\`\`\`json
{
  "success": true,
  "message": "Berhasil mengambil data pekerjaan",
  "data": [
    {
      "id": 1,
      "alumni_id": 1,
      "nama_perusahaan": "PT Tokopedia",
      "posisi_jabatan": "Software Engineer",
      "bidang_industri": "E-commerce",
      "lokasi_kerja": "Jakarta",
      "gaji_range": "15000000-20000000",
      "tanggal_mulai_kerja": "2023-07-01",
      "tanggal_selesai_kerja": null,
      "status_pekerjaan": "aktif",
      "deskripsi_pekerjaan": "",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 100,
    "pages": 10,
    "sortBy": "nama_perusahaan",
    "order": "desc",
    "search": "tokopedia"
  }
}
\`\`\`

## Contoh Penggunaan di Postman

### 1. Alumni dengan Pagination
- **URL**: `GET http://localhost:3000/alumni?page=1&limit=5&sortBy=nama&order=asc`
- **Headers**: `Authorization: Bearer YOUR_JWT_TOKEN`

### 2. Alumni dengan Search
- **URL**: `GET http://localhost:3000/alumni?search=teknik informatika`
- **Headers**: `Authorization: Bearer YOUR_JWT_TOKEN`

### 3. Pekerjaan dengan Sorting
- **URL**: `GET http://localhost:3000/pekerjaan?sortBy=tanggal_mulai_kerja&order=desc&limit=20`
- **Headers**: `Authorization: Bearer YOUR_JWT_TOKEN`

### 4. Kombinasi Semua Parameter
- **URL**: `GET http://localhost:3000/alumni?page=2&limit=5&sortBy=angkatan&order=desc&search=surabaya`
- **Headers**: `Authorization: Bearer YOUR_JWT_TOKEN`

## Metadata Response
Setiap response pagination akan menyertakan metadata:
- `page`: Halaman saat ini
- `limit`: Jumlah data per halaman
- `total`: Total semua data
- `pages`: Total halaman
- `sortBy`: Kolom yang digunakan untuk sorting
- `order`: Urutan sorting (asc/desc)
- `search`: Keyword pencarian yang digunakan
