# Postman Commands untuk Module 6 - Pagination, Sorting & Search

## 1. Login untuk mendapatkan JWT Token

**POST** `http://localhost:3000/api/login`

Headers:
\`\`\`
Content-Type: application/json
\`\`\`

Body (raw JSON):
\`\`\`json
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

---

## 2. GET Alumni dengan Pagination, Sorting & Search

### 2.1 Basic Pagination
**GET** `http://localhost:3000/alumni?page=1&limit=5`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

**Expected Response:**
\`\`\`json
{
  "message": "Berhasil mengambil data alumni",
  "success": true,
  "data": [
    {
      "id": 1,
      "nim": "434231101",
      "nama": "Ahmad Rizki Pratama",
      "jurusan": "Teknik Informatika",
      "angkatan": 2019,
      "tahun_lulus": 2023,
      "email": "ahmad.rizki@email.com",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
    // ... 4 more records
  ],
  "meta": {
    "page": 1,
    "limit": 5,
    "total": 50,
    "pages": 10,
    "sortBy": "id",
    "order": "asc",
    "search": ""
  }
}
\`\`\`

### 2.2 Sorting by Name (Descending)
**GET** `http://localhost:3000/alumni?page=1&limit=5&sortBy=nama&order=desc`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

### 2.3 Search by Name
**GET** `http://localhost:3000/alumni?page=1&limit=5&search=Ahmad`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

### 2.4 Combined: Pagination + Sorting + Search
**GET** `http://localhost:3000/alumni?page=2&limit=3&sortBy=angkatan&order=desc&search=Teknik`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

---

## 3. GET Pekerjaan dengan Pagination, Sorting & Search

### 3.1 Basic Pagination
**GET** `http://localhost:3000/pekerjaan?page=1&limit=5`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

**Expected Response:**
\`\`\`json
{
  "message": "Berhasil mengambil data pekerjaan",
  "success": true,
  "data": [
    {
      "id": 1,
      "alumni_id": 1,
      "nama_perusahaan": "PT Teknologi Maju",
      "posisi_jabatan": "Software Engineer",
      "bidang_industri": "Teknologi Informasi",
      "lokasi_kerja": "Jakarta",
      "status_pekerjaan": "Full-time",
      "tanggal_mulai_kerja": "2023-07-01T00:00:00Z",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
    // ... 4 more records
  ],
  "meta": {
    "page": 1,
    "limit": 5,
    "total": 100,
    "pages": 20,
    "sortBy": "id",
    "order": "asc",
    "search": ""
  }
}
\`\`\`

### 3.2 Sorting by Company Name
**GET** `http://localhost:3000/pekerjaan?page=1&limit=5&sortBy=nama_perusahaan&order=asc`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

### 3.3 Search by Company or Position
**GET** `http://localhost:3000/pekerjaan?page=1&limit=5&search=Engineer`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

### 3.4 Filter by Location and Sort by Date
**GET** `http://localhost:3000/pekerjaan?page=1&limit=5&search=Jakarta&sortBy=tanggal_mulai_kerja&order=desc`

Headers:
\`\`\`
Authorization: Bearer YOUR_JWT_TOKEN_HERE
\`\`\`

---

## 4. Parameter Options

### Alumni Sorting Options:
- `id` (default)
- `nim`
- `nama`
- `jurusan`
- `angkatan`
- `tahun_lulus`
- `created_at`

### Pekerjaan Sorting Options:
- `id` (default)
- `nama_perusahaan`
- `posisi_jabatan`
- `bidang_industri`
- `lokasi_kerja`
- `status_pekerjaan`
- `tanggal_mulai_kerja`
- `created_at`

### Order Options:
- `asc` (default) - Ascending
- `desc` - Descending

### Default Values:
- `page`: 1
- `limit`: 10
- `sortBy`: "id"
- `order`: "asc"
- `search`: "" (empty string)

---

## 5. Testing Scenarios

### Scenario 1: Test Pagination
1. GET `/alumni?page=1&limit=3`
2. GET `/alumni?page=2&limit=3`
3. GET `/alumni?page=3&limit=3`

### Scenario 2: Test Sorting
1. GET `/alumni?sortBy=nama&order=asc`
2. GET `/alumni?sortBy=nama&order=desc`
3. GET `/alumni?sortBy=angkatan&order=desc`

### Scenario 3: Test Search
1. GET `/alumni?search=Ahmad`
2. GET `/alumni?search=Teknik`
3. GET `/pekerjaan?search=Engineer`

### Scenario 4: Test Combined Features
1. GET `/alumni?page=1&limit=5&sortBy=nama&order=asc&search=Teknik`
2. GET `/pekerjaan?page=2&limit=3&sortBy=nama_perusahaan&order=desc&search=Jakarta`

---

## 6. Expected Output Format

Setiap response harus memiliki struktur:
\`\`\`json
{
  "message": "string",
  "success": boolean,
  "data": [array_of_objects],
  "meta": {
    "page": number,
    "limit": number,
    "total": number,
    "pages": number,
    "sortBy": "string",
    "order": "string",
    "search": "string"
  }
}
\`\`\`

Metadata `meta` memberikan informasi lengkap tentang pagination dan filter yang digunakan, sesuai dengan requirement Module 6.
