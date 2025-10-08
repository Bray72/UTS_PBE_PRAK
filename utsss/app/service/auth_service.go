package service

import (
	"clean-arch/app/model"
	"clean-arch/utils"
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
)

func LoginService(c *fiber.Ctx, db *sql.DB) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Request body tidak valid",
		})
	}

	// Validasi input
	if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Username dan password harus diisi",
		})
	}

	// Cari user di database
	var user model.User
	var passwordHash string
	err := db.QueryRow(`
		SELECT id, username, email, password_hash, role, created_at 
		FROM users  
		WHERE username = $1 OR email = $1
	`, req.Username).Scan(
		&user.ID, &user.Username, &user.Email, &passwordHash, &user.Role, &user.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(401).JSON(fiber.Map{
				"error": "Username atau password salah",
			})
		}
		log.Printf("Database error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Error database",
		})
	}

	// Check password
	if !utils.CheckPassword(req.Password, passwordHash) {
		return c.Status(401).JSON(fiber.Map{
			"error": "Username atau password salah",
		})
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user)
	if err != nil {
		log.Printf("Token generation error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Gagal generate token",
		})
	}

	response := model.LoginResponse{
		User:  user,
		Token: token,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Login berhasil",
		"data":    response,
	})
}

func GetProfileService(c *fiber.Ctx, db *sql.DB) error {
	userID := c.Locals("user_id").(int)
	username := c.Locals("username").(string)
	role := c.Locals("role").(string)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Profile berhasil diambil",
		"data": fiber.Map{
			"user_id":  userID,
			"username": username,
			"role":     role,
		},
	})
}
