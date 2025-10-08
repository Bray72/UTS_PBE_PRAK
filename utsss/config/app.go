package config

import (
	"database/sql"
	"log"

	"clean-arch/app/service"
	"clean-arch/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func NewApp(db *sql.DB) *fiber.App {
	app := fiber.New()
	
	app.Use(cors.New())
	app.Use(middleware.LoggerMiddleware)

	app.Static("/", "./public")

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendFile("./public/index.html")
	})

	api := app.Group("/api")
	
	// Public routes (tidak perlu login)
	api.Post("/login", func(c *fiber.Ctx) error {
		return service.LoginService(c, db)
	})

	// Protected routes (perlu login)
	protected := api.Group("", middleware.AuthRequired())
	protected.Get("/profile", func(c *fiber.Ctx) error {
		return service.GetProfileService(c, db)
	})

	// Alumni routes dengan kontrol akses
	alumni := protected.Group("/alumni")
	alumni.Get("/", func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("User %s mengakses GET /api/alumni", username)
		return service.GetAlumniWithPaginationService(c, db)
	})
	// alumni := protected.Group("/alumni")
	// alumni.Get("/", func(c *fiber.Ctx) error {
	// 	username := c.Locals("username").(string)
	// 	log.Printf("User %s mengakses GET /api/alumni", username)
	// 	return service.GetAllAlumniService(c, db)
	// })
	alumni.Get("/:id", func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("User %s mengakses GET /api/alumni/:id", username)
		return service.GetAlumniByIDService(c, db)
	})
	alumni.Post("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s menambah alumni baru", username)
		return service.CreateAlumniService(c, db)
	})
	alumni.Put("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s mengupdate alumni", username)
		return service.UpdateAlumniService(c, db)
	})
	alumni.Delete("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s menghapus alumni", username)
		return service.DeleteAlumniService(c, db)
	})

	// Pekerjaan routes dengan kontrol akses
	pekerjaan := protected.Group("/pekerjaan")

	// Tampilkan TRASH (soft-deleted) - ADMIN ONLY
	pekerjaan.Get("/trash", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s mengakses GET /api/pekerjaan/trash", username)
		return service.GetPekerjaanTrashWithPaginationService(c, db)
	})

	// GET pekerjaan by alumni ID - ADMIN ONLY
	pekerjaan.Get("/alumni/:alumni_id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s mengakses GET /api/pekerjaan/alumni/:alumni_id", username)
		return service.GetPekerjaanByAlumniIDService(c, db)
	})

	// List pekerjaan aktif (pagination + search)
	pekerjaan.Get("/", func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("User %s mengakses GET /api/pekerjaan", username)
		return service.GetPekerjaanWithPaginationService(c, db)
	})

	// Restore dan Hard Delete harus didefinisikan sebelum "/:id"
	pekerjaan.Patch("/:id/restore", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s melakukan RESTORE pekerjaan", username)
		return service.RestorePekerjaanService(c, db)
	})
	pekerjaan.Delete("/:id/hard", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s melakukan HARD DELETE pekerjaan", username)
		return service.HardDeletePekerjaanService(c, db)
	})

	// Detail by ID diletakkan SETELAH route yang lebih spesifik
	pekerjaan.Get("/:id", func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("User %s mengakses GET /api/pekerjaan/:id", username)
		return service.GetPekerjaanByIDService(c, db)
	})

	// Create / Update / Soft Delete
	pekerjaan.Post("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s menambah pekerjaan baru", username)
		return service.CreatePekerjaanService(c, db)
	})
	pekerjaan.Put("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s mengupdate pekerjaan", username)
		return service.UpdatePekerjaanService(c, db)
	})
	pekerjaan.Delete("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		log.Printf("Admin %s menghapus pekerjaan", username)
		return service.DeletePekerjaanService(c, db)
	})

	// Legacy route for compatibility
	app.Post("/check/:key", func(c *fiber.Ctx) error {
		return service.CheckAlumniService(c, db)
	})

	return app
}