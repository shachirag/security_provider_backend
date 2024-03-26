package router

import (
	"os"
	"security_provider_backend/handlers"
	adminAuthentication "security_provider_backend/handlers/admin/adminAuth"
	securityGuardHandler "security_provider_backend/handlers/admin/securityGuard"
	vechileHandler "security_provider_backend/handlers/admin/vechiles"
	"security_provider_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func AdminSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	// provider authentication
	admin := app.Group("/admin")
	admin.Post("/login", adminAuthentication.LoginAdmin)
	admin.Post("/forgot-password", adminAuthentication.ForgotPassword)
	admin.Post("/verify-otp", adminAuthentication.VerifyOtp)
	admin.Put("/reset-password", adminAuthentication.ResetPasswordAfterOtp)
	admin.Post("/resend-otp", adminAuthentication.ResendOTP)

	adminProfile := admin.Group("/profile")
	adminProfile.Use(jwt, middlewares.AdminData)
	adminProfile.Get("/get-admin-data", adminAuthentication.FetchAdminById)
	adminProfile.Put("/change-password", adminAuthentication.ChangeAdminPassword)
	adminProfile.Put("/update-admin-data", adminAuthentication.UpdateAdmin)

	securityGuard := admin.Group("/securityGuard")
	securityGuard.Use(jwt, middlewares.AdminData)
	securityGuard.Post("/add-security-guard", securityGuardHandler.AddSecurityGuard)
	securityGuard.Put("/update-security-guard/:id", securityGuardHandler.UpdateSecurityGuard)
	securityGuard.Delete("/delete-security-guard/:id", securityGuardHandler.DeleteSecurityGuard)
	securityGuard.Get("/get-security-guards", securityGuardHandler.FetchSecurityGuardsWithPagination)
	securityGuard.Get("/get-security-guard/:id", securityGuardHandler.GetSecurityGuardByID)

	vehicle := admin.Group("/vehicle")
	vehicle.Use(jwt, middlewares.AdminData)
	securityGuard.Post("/add-vehicle", vechileHandler.AddVehicle)
	securityGuard.Put("/update-vehicle/:id", vechileHandler.AddVehicle)
	securityGuard.Get("/get-vehicles", vechileHandler.FetchVehicleWithPagination)
	securityGuard.Get("/get-vehicle/:id", vechileHandler.GetVehicleByID)
	securityGuard.Delete("/delete-vehicle/:id", vechileHandler.DeleteVehicle)
}
