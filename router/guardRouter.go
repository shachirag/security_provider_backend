package router

import (
	"os"
	"security_provider_backend/handlers"
	stripedetailsHandler "security_provider_backend/handlers/customer/stripeHandler"
	guardBookingHandler "security_provider_backend/handlers/securityGuard/bookings"
	guardAuthentication "security_provider_backend/handlers/securityGuard/guardAuthentication"
	websocketHandler "security_provider_backend/handlers/websocket"
	"security_provider_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func GuardSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")
	// app.Get("/get-channels", guardBookingHandler.GetUnreadChannels)
	// app.Get("/delete-channels", guardBookingHandler.DeleteChannels)

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)
	websocket := app.Group("/websocket")
	websocket.Post("/connect", websocketHandler.WebsocketConnect)
	// websocket.Post("/disconnect", websocketHandler.WebsocketDisconnect)
	websocket.Post("/location", websocketHandler.WebsocketLocation)
	websocket.Post("/guard-real-data", websocketHandler.GuardRealTimeData)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	guard := app.Group("/guard")
	guard.Post("/login", guardAuthentication.LoginGuard)
	guard.Post("/verify-otp-for-login", guardAuthentication.VerifyOtpForLogin)
	guard.Post("/forgot-password", guardAuthentication.ForgotPassword)
	guard.Post("/verify-otp", guardAuthentication.VerifyOtp)
	guard.Put("/reset-password", guardAuthentication.ResetPasswordAfterOtp)
	guard.Put("/logout", guardAuthentication.LogutGuard)
	guard.Get("/reauth", stripedetailsHandler.GuardReauth)
	guard.Get("/return", stripedetailsHandler.GuardReturn)

	profile := guard.Group("/profile")
	profile.Use(jwt, middlewares.Data, middlewares.DeleteMiddlewareUserBlockMiddleware)
	profile.Put("/change-password", guardAuthentication.ChangeGuardPassword)
	profile.Get("/get-guard-data", guardAuthentication.FetchGuardById)
	profile.Put("/update-guard-data", guardAuthentication.UpdateGuard)
	profile.Get("/get-connected-accounts", stripedetailsHandler.GetGuardConnectedAccountDetails)

	bookings := guard.Group("/bookings")
	bookings.Use(jwt, middlewares.Data, middlewares.DeleteMiddlewareUserBlockMiddleware)
	bookings.Get("/get-onsite-bookings", guardBookingHandler.GetOnsiteBookings)
	bookings.Get("/get-entourage-bookings", guardBookingHandler.GetEntourageBookings)
	bookings.Get("/get-securityRideShare-bookings", guardBookingHandler.GetSecurityRideShareBookings)
	bookings.Get("/get-onsite-booking/:id", guardBookingHandler.FetchOnsiteBookingById)
	bookings.Get("/get-entourage-booking/:id", guardBookingHandler.FetchEntourageBookingById)
	bookings.Get("/get-securityRideShare-booking/:id", guardBookingHandler.FetchSecurityRideShareById)
	bookings.Get("/get-past-bookings", guardBookingHandler.GetPastBookings)
	bookings.Put("/pickUp-point", guardBookingHandler.GetPickUpPoint)
	bookings.Put("/complete-booking", guardBookingHandler.CompleteBooking)
	bookings.Put("/end-emergency", guardBookingHandler.EndEmergency)
	bookings.Put("/end-timer", guardBookingHandler.EndTimeForBooking)
	bookings.Get("/get-booking-status", guardBookingHandler.CheckBookingStatus)
	bookings.Put("/cancel-booking", guardBookingHandler.CancelBooking)
	bookings.Post("/add-review", guardBookingHandler.AddCustomerReview)
	bookings.Get("/get-customer-data", guardBookingHandler.FetchCustomerByBooking)
	bookings.Get("/get-earning-bookings", guardBookingHandler.GetBookingsByDateWise)
	bookings.Post("/verify-otp-for-booking", guardBookingHandler.VerifyOtpForBooking)
	bookings.Post("/verify-timer-otp", guardBookingHandler.VerifyTimerOtpForBooking)
	bookings.Get("/get-vehicle/:id", guardBookingHandler.GetVehicleByID)
	bookings.Post("/add-new-polylines", guardBookingHandler.AddNewPolylines)
	bookings.Put("/accept-route", guardBookingHandler.AcceptRoute)
	bookings.Put("/add-emergency", guardBookingHandler.AddEmergency)
	bookings.Get("/get-notifications", guardBookingHandler.GetAllNotifications)
}
