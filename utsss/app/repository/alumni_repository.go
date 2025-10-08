package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"log"
	"time"
	"clean-arch/app/model"
)

func GetAlumniWithPagination(db *sql.DB, search, sortBy, order string, limit, offset int) ([]model.Alumni, error) {
	// Validasi sortBy untuk keamanan
	validSortColumns := map[string]bool{
		"id": true, "nim": true, "nama": true, "jurusan": true, 
		"angkatan": true, "tahun_lulus": true, "created_at": true,
	}
	if !validSortColumns[sortBy] {
		sortBy = "id"
	}
	
	// Validasi order
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	var query string
	var args []interface{}
	
	if search != "" {
		query = fmt.Sprintf(`
			SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, komisariat, created_at, updated_at
			FROM alumni
			WHERE (nama ILIKE $1 OR nim ILIKE $1 OR jurusan ILIKE $1 OR email ILIKE $1)
			ORDER BY %s %s
			LIMIT $2 OFFSET $3
		`, sortBy, order)
		searchParam := "%" + search + "%"
		args = []interface{}{searchParam, limit, offset}
	} else {
		query = fmt.Sprintf(`
			SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, komisariat, created_at, updated_at
			FROM alumni
			ORDER BY %s %s
			LIMIT $1 OFFSET $2
		`, sortBy, order)
		args = []interface{}{limit, offset}
	}

		// 🔎 Debug log
	log.Println("===================================")
	log.Printf("[DEBUG] Final Query:\n%s", query)
	for i, arg := range args {
		log.Printf("[DEBUG] Arg %d = %#v", i+1, arg)
	}
	log.Printf("[DEBUG] Limit: %d, Offset: %d", limit, offset)
	log.Println("===================================")

	

	rows, err := db.Query(query, args...)
	if err != nil {
		println("[DEBUG] Query error:", err.Error())
		return nil, err
	}
	defer rows.Close()

	var alumniList []model.Alumni
	for rows.Next() {
		var alumni model.Alumni
		var komisariat sql.NullString
		
		err := rows.Scan(
			&alumni.ID, &alumni.NIM, &alumni.Nama, &alumni.Jurusan,
			&alumni.Angkatan, &alumni.TahunLulus, &alumni.Email,
			&alumni.NoTelepon, &alumni.Alamat, &komisariat, &alumni.CreatedAt, &alumni.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		
		if komisariat.Valid {
			alumni.Komisariat = komisariat.String
		} else {
			alumni.Komisariat = ""
		}
		
		alumniList = append(alumniList, alumni)
	}
	return alumniList, nil
}

func CountAlumni(db *sql.DB, search string) (int, error) {
	var total int
	if search != "" {
		countQuery := `SELECT COUNT(*) FROM alumni WHERE (nama ILIKE $1 OR nim ILIKE $1 OR jurusan ILIKE $1 OR email ILIKE $1)`
		err := db.QueryRow(countQuery, "%"+search+"%").Scan(&total)
		if err != nil && err != sql.ErrNoRows {
			return 0, err
		}
	} else {
		countQuery := `SELECT COUNT(*) FROM alumni`
		err := db.QueryRow(countQuery).Scan(&total)
		if err != nil && err != sql.ErrNoRows {
			return 0, err
		}
	}
	return total, nil
}

func GetAllAlumni(db *sql.DB) ([]model.Alumni, error) {
	query := `SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at 
	          FROM alumni ORDER BY created_at DESC`
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alumniList []model.Alumni
	for rows.Next() {
		var alumni model.Alumni
		err := rows.Scan(
			&alumni.ID, &alumni.NIM, &alumni.Nama, &alumni.Jurusan,
			&alumni.Angkatan, &alumni.TahunLulus, &alumni.Email,
			&alumni.NoTelepon, &alumni.Alamat, &alumni.CreatedAt, &alumni.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		alumniList = append(alumniList, alumni)
	}
	return alumniList, nil
}

func GetAlumniByID(db *sql.DB, id int) (*model.Alumni, error) {
    alumni := new(model.Alumni)
    var komisariat sql.NullString

    query := `
        SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, komisariat, created_at, updated_at
        FROM alumni
        WHERE id = $1
    `

    err := db.QueryRow(query, id).Scan(
        &alumni.ID, &alumni.NIM, &alumni.Nama, &alumni.Jurusan,
        &alumni.Angkatan, &alumni.TahunLulus, &alumni.Email,
        &alumni.NoTelepon, &alumni.Alamat, &komisariat, &alumni.CreatedAt, &alumni.UpdatedAt,
    )
    if err != nil {
        return nil, err
    }

    if komisariat.Valid {
        alumni.Komisariat = komisariat.String
    } else {
        alumni.Komisariat = ""
    }

    return alumni, nil
}

func GetAlumniByKomisariat(db *sql.DB, komisariat string) ([]model.Alumni, error) {
    query := `
        SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, komisariat, created_at, updated_at
        FROM alumni
        WHERE komisariat = $1
        ORDER BY created_at DESC
    `

    rows, err := db.Query(query, komisariat)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var result []model.Alumni
    for rows.Next() {
        var a model.Alumni
        var kom sql.NullString
        if err := rows.Scan(
            &a.ID, &a.NIM, &a.Nama, &a.Jurusan,
            &a.Angkatan, &a.TahunLulus, &a.Email,
            &a.NoTelepon, &a.Alamat, &kom, &a.CreatedAt, &a.UpdatedAt,
        ); err != nil {
            return nil, err
        }
        if kom.Valid {
            a.Komisariat = kom.String
        } else {
            a.Komisariat = ""
        }
        result = append(result, a)
    }

    return result, nil
}

func CreateAlumni(db *sql.DB, req model.CreateAlumniRequest) (*model.Alumni, error) {
	now := time.Now()
	var id int
	query := `INSERT INTO alumni (nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`

	err := db.QueryRow(query, req.NIM, req.Nama, req.Jurusan, req.Angkatan, req.TahunLulus,
		req.Email, req.NoTelepon, req.Alamat, now, now).Scan(&id)
	if err != nil {
		return nil, err
	}

	return GetAlumniByID(db, id)
}

func UpdateAlumni(db *sql.DB, id int, req model.UpdateAlumniRequest) (*model.Alumni, error) {
	now := time.Now()
	query := `UPDATE alumni SET nama = $1, jurusan = $2, angkatan = $3, tahun_lulus = $4, 
	          email = $5, no_telepon = $6, alamat = $7, updated_at = $8 WHERE id = $9`

	result, err := db.Exec(query, req.Nama, req.Jurusan, req.Angkatan, req.TahunLulus,
		req.Email, req.NoTelepon, req.Alamat, now, id)
	if err != nil {
		return nil, err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, sql.ErrNoRows
	}

	return GetAlumniByID(db, id)
}

func DeleteAlumni(db *sql.DB, id int) error {
	query := `DELETE FROM alumni WHERE id = $1`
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

func CheckAlumniByNim(db *sql.DB, nim string) (*model.Alumni, error) {
	alumni := new(model.Alumni)
	query := `SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at 
	          FROM alumni WHERE nim = $1`

	err := db.QueryRow(query, nim).Scan(
		&alumni.ID, &alumni.NIM, &alumni.Nama, &alumni.Jurusan,
		&alumni.Angkatan, &alumni.TahunLulus, &alumni.Email,
		&alumni.NoTelepon, &alumni.Alamat, &alumni.CreatedAt, &alumni.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return alumni, nil
}
