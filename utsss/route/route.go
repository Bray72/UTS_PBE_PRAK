package route

import (
	"database/sql"

	"clean-arch/app/service"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, db *sql.DB) {
	
	// Alumni routes
	app.Get("/alumni", func(c *fiber.Ctx) error {
		return service.GetAlumniWithPaginationService(c, db)
	})
	
	app.Get("/alumni/:id", func(c *fiber.Ctx) error {
		return service.GetAlumniByIDService(c, db)
	})
	
	app.Post("/alumni", func(c *fiber.Ctx) error {
		return service.CreateAlumniService(c, db)
	})
	
	app.Put("/alumni/:id", func(c *fiber.Ctx) error {
		return service.UpdateAlumniService(c, db)
	})
	
	app.Delete("/alumni/:id", func(c *fiber.Ctx) error {
		return service.DeleteAlumniService(c, db)
	})

	// If you need komisariat-specific route, use /alumni/komisariat/:komisariat instead

	// Pekerjaan routes
	app.Get("/pekerjaan", func(c *fiber.Ctx) error {
		return service.GetPekerjaanWithPaginationService(c, db)
	})
	app.Get("/pekerjaan/trash", func(c *fiber.Ctx) error {
		return service.GetPekerjaanTrashWithPaginationService(c, db)
	})
	app.Get("/pekerjaan/alumni/:alumni_id", func(c *fiber.Ctx) error {
		return service.GetPekerjaanByAlumniIDService(c, db)
	})
	app.Patch("/pekerjaan/:id/restore", func(c *fiber.Ctx) error {
		return service.RestorePekerjaanService(c, db)
	})
	app.Delete("/pekerjaan/:id/hard", func(c *fiber.Ctx) error {
		return service.HardDeletePekerjaanService(c, db)
	})

	// Detail by ID setelah yang spesifik
	app.Get("/pekerjaan/:id", func(c *fiber.Ctx) error {
		return service.GetPekerjaanByIDService(c, db)
	})

	app.Post("/pekerjaan", func(c *fiber.Ctx) error {
		return service.CreatePekerjaanService(c, db)
	})
	app.Put("/pekerjaan/:id", func(c *fiber.Ctx) error {
		return service.UpdatePekerjaanService(c, db)
	})
	app.Delete("/pekerjaan/:id", func(c *fiber.Ctx) error {
		return service.DeletePekerjaanService(c, db)
	})

	// Trash routes for pekerjaan

	// Original check route
	app.Post("/check/:key", func(c *fiber.Ctx) error {
		return service.CheckAlumniService(c, db)
	})
}