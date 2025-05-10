package router

import (
	"os"
	"security_provider_backend/handlers"
	adminAuthentication "security_provider_backend/handlers/admin/adminAuth"
	bookingsHandler "security_provider_backend/handlers/admin/bookings"
	dashboardHandler "security_provider_backend/handlers/admin/dashboard"
	packageHandlers "security_provider_backend/handlers/admin/package"
	securityGuardHandler "security_provider_backend/handlers/admin/securityGuard"
	vechileHandler "security_provider_backend/handlers/admin/vechiles"
	streamWebhook "security_provider_backend/handlers/streamWebhook"
	"security_provider_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func AdminSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)
	app.Post("/stream-webhook", streamWebhook.StreamWebHook)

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
	adminProfile.Use(jwt, middlewares.Data)
	adminProfile.Get("/get-admin-data", adminAuthentication.FetchAdminById)
	adminProfile.Put("/change-password", adminAuthentication.ChangeAdminPassword)
	adminProfile.Put("/update-admin-data", adminAuthentication.UpdateAdmin)

	dashboard := admin.Group("/dashboard")
	dashboard.Use(jwt, middlewares.Data)
	dashboard.Get("/get-counts", dashboardHandler.CountAll)

	securityGuard := admin.Group("/securityGuard")
	securityGuard.Use(jwt, middlewares.Data)
	securityGuard.Post("/add-security-guard", securityGuardHandler.AddSecurityGuard)
	securityGuard.Put("/update-security-guard/:id", securityGuardHandler.UpdateSecurityGuard)
	securityGuard.Delete("/delete-security-guard/:id", securityGuardHandler.DeleteSecurityGuard)
	securityGuard.Delete("/delete-multiple-guards", securityGuardHandler.DeleteMultipleGuards)
	securityGuard.Get("/get-security-guards", securityGuardHandler.FetchSecurityGuardsWithPagination)
	securityGuard.Get("/get-security-guard/:id", securityGuardHandler.GetSecurityGuardByID)
	securityGuard.Get("/get-guard-completed-bookings", securityGuardHandler.FetchGuardCompletedBookings)

	vehicle := admin.Group("/vehicle")
	vehicle.Use(jwt, middlewares.Data)
	vehicle.Post("/add-vehicle", vechileHandler.AddVehicle)
	vehicle.Put("/update-vehicle/:id", vechileHandler.UpdateVehicle)
	vehicle.Get("/get-vehicles", vechileHandler.FetchVehicleWithPagination)
	vehicle.Get("/get-vehicle/:id", vechileHandler.GetVehicleByID)
	vehicle.Delete("/delete-vehicle/:id", vechileHandler.DeleteVehicle)

	bookings := admin.Group("/bookings")
	bookings.Use(jwt, middlewares.Data)
	bookings.Get("/get-pending-bookings", bookingsHandler.FetchPendingBookingsWithPagination)
	bookings.Get("/get-upcoming-bookings", bookingsHandler.FetchUpcomingBookingsWithPagination)
	bookings.Put("/update-emergency-status", bookingsHandler.UpdateEmergencyStatus)
	bookings.Get("/get-ongoing-bookings", bookingsHandler.FetchOngoingBookingsWithPagination)
	bookings.Get("/get-completed-bookings", bookingsHandler.FetchCompletedBookingsWithPagination)
	bookings.Get("/get-cancelled-bookings", bookingsHandler.FetchCancelledBookingsWithPagination)
	bookings.Get("/get-booking-detail/:id", bookingsHandler.FetchBookingById)
	bookings.Get("/admin-unread-counts", bookingsHandler.FetchAdminUnreadCounts)
	bookings.Get("/get-emergency-toasts", bookingsHandler.GetAllActiveEmergencyToasts)
	bookings.Get("/get-available-guardsVehicles", bookingsHandler.GetAvailableGuardsVehicles)
	bookings.Get("/remove-main-guard", bookingsHandler.GetRemoveMainGuardGuardsVehicles)
	bookings.Put("/change-booking-status", bookingsHandler.ChangeBookingStatus)
	bookings.Delete("/delete-multiple-bookings", bookingsHandler.DeleteMultipleBookings)
	bookings.Get("/get-guard-customer", bookingsHandler.GetGuardCustomerByBookingOd)
	bookings.Post("/add-new-route", bookingsHandler.AddNewRoute)

	packages := admin.Group("/packages")
	packages.Use(jwt, middlewares.Data)
	packages.Post("/add-package", packageHandlers.AddPackage)
	packages.Put("/update-package/:id", packageHandlers.UpdatePackage)
	packages.Get("/add-package/:id", packageHandlers.GetPackegeByID)
	packages.Get("/get-packages", packageHandlers.FetchPackagePagination)
	packages.Delete("/delete-package/:id", packageHandlers.DeletePackege)
}
