package router

import (
	"security_provider_backend/handlers"
	adminAuthentication "security_provider_backend/handlers/admin/adminAuth"

	"github.com/gofiber/fiber/v2"
)

func AdminSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	// secret := os.Getenv("JWT_SECRET_KEY")
	// jwt := middlewares.NewAuthMiddleware(secret)

	// provider authentication
	admin := app.Group("/admin")
	admin.Post("/login", adminAuthentication.LoginAdmin)
	admin.Post("/forgot-password", adminAuthentication.ForgotPassword)
	admin.Post("/verify-otp", adminAuthentication.VerifyOtp)
	admin.Put("/reset-password", adminAuthentication.ResetPasswordAfterOtp)

	adminProfile := app.Group("/profile")
	adminProfile.Get("/get-admin-data", adminAuthentication.FetchAdminById)
	adminProfile.Put("/change-password", adminAuthentication.ChangeAdminPassword)
	adminProfile.Put("/update-admin-data", adminAuthentication.UpdateAdmin)
}
