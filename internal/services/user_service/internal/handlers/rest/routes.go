package rest

import (
	"github.com/alexey-dobry/medical-service/internal/pkg/authmw"
	"github.com/alexey-dobry/medical-service/internal/pkg/model"
	"github.com/gofiber/fiber/v2"
)

// Fiber вызывает обработчики в порядке регистрации, поэтому middleware
// аутентификации должен идти перед защищаемым обработчиком.
func (s *RESTServer) initRoutes() {
	authMiddleware := authmw.ValidateJWT(s.tokenValidator)
	adminOnly := authmw.RequireRole(model.AdminRole)

	api := s.fiberApp.Group("/api")
	api.Post("/register/patient", s.handleCreatePatientProfile())
	api.Post("/doctor", authMiddleware, adminOnly, s.handleCreateDoctor())

	admin := api.Group("/admin", authMiddleware, adminOnly)
	admin.Post("/register/doctor", authMiddleware, adminOnly, s.handleCreateDoctor())
	admin.Delete("/doctor/:doctor_id", s.handleDeleteDoctor())

	user := api.Group("/user", authMiddleware)
	user.Get("/profile/my", s.handleGetMyProfile())
	user.Patch("/profile", s.handleUpdateProfile())

	doctors := api.Group("/doctors")
	doctors.Get("/search", s.handleSearchDoctors())
	doctors.Get("/:doctor_id/details", s.handleGetDoctorCard())

	s.fiberApp.Get("/healthz", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "ok"})
	})
	s.fiberApp.Get("/readyz", s.handleReadinessCheck())
}
