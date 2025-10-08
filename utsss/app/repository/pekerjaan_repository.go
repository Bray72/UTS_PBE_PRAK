package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
	"clean-arch/app/model"
)

func GetPekerjaanWithPagination(db *sql.DB, search, sortBy, order string, limit, offset int) ([]model.PekerjaanAlumni, error) {
	// Validasi sortBy untuk keamanan
	validSortColumns := map[string]bool{
		"id": true, "nama_perusahaan": true, "posisi_jabatan": true, "bidang_industri": true,
		"lokasi_kerja": true, "status_pekerjaan": true, "tanggal_mulai_kerja": true, "created_at": true,
	}
	if !validSortColumns[sortBy] {
		sortBy = "id"
	}
	
	// Validasi order
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	query := fmt.Sprintf(`
    SELECT p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan, p.bidang_industri, p.lokasi_kerja,
           p.gaji_range, p.tanggal_mulai_kerja, p.tanggal_selesai_kerja, p.status_pekerjaan,
           p.deskripsi_pekerjaan, p.created_at, p.updated_at,
           a.nama as alumni_nama, a.nim as alumni_nim
    FROM pekerjaan_alumni p
    LEFT JOIN alumni a ON p.alumni_id = a.id
    WHERE (p.nama_perusahaan ILIKE $1 
        OR p.posisi_jabatan ILIKE $1 
        OR p.bidang_industri ILIKE $1 
        OR p.lokasi_kerja ILIKE $1
        OR a.nama ILIKE $1)
    ORDER BY p.%s %s
    LIMIT $2 OFFSET $3
`, sortBy, order)

	rows, err := db.Query(query, "%"+search+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pekerjaanList []model.PekerjaanAlumni
	for rows.Next() {
		var pekerjaan model.PekerjaanAlumni
		var tanggalMulai time.Time
		var tanggalSelesai *time.Time
		var alumniNama, alumniNim sql.NullString
		
		err := rows.Scan(
			&pekerjaan.ID, &pekerjaan.AlumniID, &pekerjaan.NamaPerusahaan,
			&pekerjaan.PosisiJabatan, &pekerjaan.BidangIndustri, &pekerjaan.LokasiKerja,
			&pekerjaan.GajiRange, &tanggalMulai, &tanggalSelesai,
			&pekerjaan.StatusPekerjaan, &pekerjaan.DeskripsiPekerjaan,
			&pekerjaan.CreatedAt, &pekerjaan.UpdatedAt, &alumniNama, &alumniNim,
		)
		if err != nil {
			return nil, err
		}
		
		pekerjaan.TanggalMulaiKerja = model.Date{Time: tanggalMulai}
		if tanggalSelesai != nil {
			pekerjaan.TanggalSelesaiKerja = &model.Date{Time: *tanggalSelesai}
		}
		
		pekerjaanList = append(pekerjaanList, pekerjaan)
	}
	return pekerjaanList, nil
}

func CountPekerjaan(db *sql.DB, search string) (int, error) {
	var total int
	countQuery := `
		SELECT COUNT(*) 
		FROM pekerjaan_alumni p
		LEFT JOIN alumni a ON p.alumni_id = a.id
		WHERE (p.nama_perusahaan ILIKE $1 
		    OR p.posisi_jabatan ILIKE $1 
		    OR p.bidang_industri ILIKE $1 
		    OR p.lokasi_kerja ILIKE $1
		    OR a.nama ILIKE $1)
	`
	err := db.QueryRow(countQuery, "%"+search+"%").Scan(&total)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	return total, nil
}

func GetAllPekerjaan(db *sql.DB) ([]model.PekerjaanAlumni, error) {
	query := `SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
	          gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan,
	          deskripsi_pekerjaan, created_at, updated_at 
	          FROM pekerjaan_alumni ORDER BY created_at DESC`
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pekerjaanList []model.PekerjaanAlumni
	for rows.Next() {
		var pekerjaan model.PekerjaanAlumni
		var tanggalMulai time.Time
		var tanggalSelesai *time.Time
		
		err := rows.Scan(
			&pekerjaan.ID, &pekerjaan.AlumniID, &pekerjaan.NamaPerusahaan,
			&pekerjaan.PosisiJabatan, &pekerjaan.BidangIndustri, &pekerjaan.LokasiKerja,
			&pekerjaan.GajiRange, &tanggalMulai, &tanggalSelesai,
			&pekerjaan.StatusPekerjaan, &pekerjaan.DeskripsiPekerjaan,
			&pekerjaan.CreatedAt, &pekerjaan.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		
		pekerjaan.TanggalMulaiKerja = model.Date{Time: tanggalMulai}
		if tanggalSelesai != nil {
			pekerjaan.TanggalSelesaiKerja = &model.Date{Time: *tanggalSelesai}
		}
		
		pekerjaanList = append(pekerjaanList, pekerjaan)
	}
	return pekerjaanList, nil
}

func GetPekerjaanByID(db *sql.DB, id int) (*model.PekerjaanAlumni, error) {
	pekerjaan := new(model.PekerjaanAlumni)
	query := `SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
	          gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan,
	          deskripsi_pekerjaan, created_at, updated_at 
	          FROM pekerjaan_alumni WHERE id = $1`

	var tanggalMulai time.Time
	var tanggalSelesai *time.Time

	err := db.QueryRow(query, id).Scan(
		&pekerjaan.ID, &pekerjaan.AlumniID, &pekerjaan.NamaPerusahaan,
		&pekerjaan.PosisiJabatan, &pekerjaan.BidangIndustri, &pekerjaan.LokasiKerja,
		&pekerjaan.GajiRange, &tanggalMulai, &tanggalSelesai,
		&pekerjaan.StatusPekerjaan, &pekerjaan.DeskripsiPekerjaan,
		&pekerjaan.CreatedAt, &pekerjaan.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	pekerjaan.TanggalMulaiKerja = model.Date{Time: tanggalMulai}
	if tanggalSelesai != nil {
		pekerjaan.TanggalSelesaiKerja = &model.Date{Time: *tanggalSelesai}
	}
	
	return pekerjaan, nil
}

func GetPekerjaanByAlumniID(db *sql.DB, alumniID int) ([]model.PekerjaanAlumni, error) {
	query := `SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
	          gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan,
	          deskripsi_pekerjaan, created_at, updated_at 
	          FROM pekerjaan_alumni WHERE alumni_id = $1 ORDER BY tanggal_mulai_kerja DESC`
	
	rows, err := db.Query(query, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pekerjaanList []model.PekerjaanAlumni
	for rows.Next() {
		var pekerjaan model.PekerjaanAlumni
		var tanggalMulai time.Time
		var tanggalSelesai *time.Time
		
		err := rows.Scan(
			&pekerjaan.ID, &pekerjaan.AlumniID, &pekerjaan.NamaPerusahaan,
			&pekerjaan.PosisiJabatan, &pekerjaan.BidangIndustri, &pekerjaan.LokasiKerja,
			&pekerjaan.GajiRange, &tanggalMulai, &tanggalSelesai,
			&pekerjaan.StatusPekerjaan, &pekerjaan.DeskripsiPekerjaan,
			&pekerjaan.CreatedAt, &pekerjaan.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		
		pekerjaan.TanggalMulaiKerja = model.Date{Time: tanggalMulai}
		if tanggalSelesai != nil {
			pekerjaan.TanggalSelesaiKerja = &model.Date{Time: *tanggalSelesai}
		}
		
		pekerjaanList = append(pekerjaanList, pekerjaan)
	}
	return pekerjaanList, nil
}

func CreatePekerjaan(db *sql.DB, req model.CreatePekerjaanRequest) (*model.PekerjaanAlumni, error) {
	now := time.Now()
	var id int
	query := `INSERT INTO pekerjaan_alumni (alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
	          lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan,
	          deskripsi_pekerjaan, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`

	var tanggalSelesai *time.Time
	if req.TanggalSelesaiKerja != nil {
		tanggalSelesai = &req.TanggalSelesaiKerja.Time
	}

	err := db.QueryRow(query, req.AlumniID, req.NamaPerusahaan, req.PosisiJabatan,
		req.BidangIndustri, req.LokasiKerja, req.GajiRange, req.TanggalMulaiKerja.Time,
		tanggalSelesai, req.StatusPekerjaan, req.DeskripsiPekerjaan, now, now).Scan(&id)
	if err != nil {
		return nil, err
	}

	return GetPekerjaanByID(db, id)
}

func UpdatePekerjaan(db *sql.DB, id int, req model.UpdatePekerjaanRequest) (*model.PekerjaanAlumni, error) {
	now := time.Now()
	query := `UPDATE pekerjaan_alumni SET nama_perusahaan = $1, posisi_jabatan = $2, bidang_industri = $3,
	          lokasi_kerja = $4, gaji_range = $5, tanggal_mulai_kerja = $6, tanggal_selesai_kerja = $7,
	          status_pekerjaan = $8, deskripsi_pekerjaan = $9, updated_at = $10 WHERE id = $11`

	var tanggalSelesai *time.Time
	if req.TanggalSelesaiKerja != nil {
		tanggalSelesai = &req.TanggalSelesaiKerja.Time
	}

	result, err := db.Exec(query, req.NamaPerusahaan, req.PosisiJabatan, req.BidangIndustri,
		req.LokasiKerja, req.GajiRange, req.TanggalMulaiKerja.Time, tanggalSelesai,
		req.StatusPekerjaan, req.DeskripsiPekerjaan, now, id)
	if err != nil {
		return nil, err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, sql.ErrNoRows
	}

	return GetPekerjaanByID(db, id)
}

func DeletePekerjaan(db *sql.DB, id int) error {
	query := `DELETE FROM pekerjaan_alumni WHERE id = $1`
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// func SoftDeletePekerjaan(id string) error {
// 	// Assume you have a database connection and a way to update items
// 	// This is a simplified example
// 	_, err := db.Collection("items").UpdateOne(
// 		context.Background(),
// 		bson.M{"_id": id},
// 		bson.M{"$set": bson.M{"deleted_at": time.Now()}},
// 	)
// 	return err
// }

func SoftDeletePekerjaan(db *sql.DB, id int) error {
	query := `UPDATE pekerjaan_alumni 
	          SET deleted_at = NOW() 
	          WHERE id = $1 AND deleted_at IS NULL`
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows // data tidak ditemukan / sudah terhapus
	}

	return nil
}

func GetPekerjaanAktif(db *sql.DB) ([]model.PekerjaanAlumni, error) {
	query := `SELECT id, nama_perusahaan, posisi_jabatan, tanggal_mulai_kerja
	          FROM pekerjaan_alumni
	          WHERE deleted_at IS NULL
	          ORDER BY created_at DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pekerjaans []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		var tanggalMulai time.Time

		err := rows.Scan(
			&p.ID,
			&p.NamaPerusahaan,
			&p.PosisiJabatan,
			&tanggalMulai,
		)
		if err != nil {
			return nil, err
		}

		// kalau kamu pakai custom type model.Date
		p.TanggalMulaiKerja = model.Date{Time: tanggalMulai}

		pekerjaans = append(pekerjaans, p)
	}

	return pekerjaans, nil
}

func GetTrashedPekerjaanWithPagination(db *sql.DB, search, sortBy, order string, limit, offset int) ([]model.PekerjaanAlumni, error) {
	validSortColumns := map[string]bool{
		"id": true, "nama_perusahaan": true, "posisi_jabatan": true, "bidang_industri": true,
		"lokasi_kerja": true, "status_pekerjaan": true, "tanggal_mulai_kerja": true, "created_at": true,
	}
	if !validSortColumns[sortBy] {
		sortBy = "id"
	}
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	query := fmt.Sprintf(`
		SELECT p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan, p.bidang_industri, p.lokasi_kerja,
		       p.gaji_range, p.tanggal_mulai_kerja, p.tanggal_selesai_kerja, p.status_pekerjaan,
		       p.deskripsi_pekerjaan, p.created_at, p.updated_at
		FROM pekerjaan_alumni p
		WHERE p.deleted_at IS NOT NULL
		  AND (p.nama_perusahaan ILIKE $1 
		    OR p.posisi_jabatan ILIKE $1 
		    OR p.bidang_industri ILIKE $1 
		    OR p.lokasi_kerja ILIKE $1)
		ORDER BY p.%s %s
		LIMIT $2 OFFSET $3
	`, sortBy, order)

	rows, err := db.Query(query, "%"+search+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		var tMulai time.Time
		var tSelesai *time.Time
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja,
			&p.GajiRange, &tMulai, &tSelesai, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.TanggalMulaiKerja = model.Date{Time: tMulai}
		if tSelesai != nil {
			p.TanggalSelesaiKerja = &model.Date{Time: *tSelesai}
		}
		list = append(list, p)
	}
	return list, nil
}

func CountTrashedPekerjaan(db *sql.DB, search string) (int,error){
	var total int
	query := `
		SELECT COUNT(*)
		FROM pekerjaan_alumni p
		WHERE p.deleted_at IS NOT NULL
		  AND (p.nama_perusahaan ILIKE $1 
		    OR p.posisi_jabatan ILIKE $1 
		    OR p.bidang_industri ILIKE $1 
		    OR p.lokasi_kerja ILIKE $1)
			`
		if err := db.QueryRow(query, "%"+search+"%").Scan(&total); err != nil && err != sql.ErrNoRows{
			return 0,err
		}
		return total, nil
	}

	func HardDeletePekerjaan(db *sql.DB, id int) error {
	query := `DELETE FROM pekerjaan_alumni WHERE id = $1 AND deleted_at IS NOT NULL`
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func RestorePekerjaan(db *sql.DB, id int) error {
	query := `UPDATE pekerjaan_alumni SET deleted_at = NULL, updated_at = NOW() WHERE id = $1 AND deleted_at IS NOT NULL`
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}


