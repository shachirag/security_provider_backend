package router

import (
	"os"
	"security_provider_backend/handlers"
	commonApis "security_provider_backend/handlers/customer/bookings/commonApis"
	entourageHandler "security_provider_backend/handlers/customer/bookings/entourage"
	onsiteProtectionHandler "security_provider_backend/handlers/customer/bookings/onsiteProtection"
	securityRideHandler "security_provider_backend/handlers/customer/bookings/securityRideShare"
	customerAuthentication "security_provider_backend/handlers/customer/customerAuth"
	googleApiHandlers "security_provider_backend/handlers/customer/googleApis"
	stripedetailsHandler "security_provider_backend/handlers/customer/stripeHandler"

	"security_provider_backend/middlewares"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	app.Post("/payment-intent-status", stripedetailsHandler.PaymentIntentStatusWebhookNew)
	app.Get("/get-businesses", commonApis.FetchBusiness)
	app.Get("/get-dress-codes", commonApis.FetchDressCodes)
	app.Get("/get-entourage-packages", commonApis.FetchEntouragePackages)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	customer := app.Group("/customer")

	customer.Post("/login", customerAuthentication.LoginCustomer)
	customer.Put("/logout", customerAuthentication.LogoutCustomer)
	customer.Post("/forgot-password", customerAuthentication.ForgotPassword)
	customer.Post("/verify-otp", customerAuthentication.VerifyOtp)
	customer.Put("/reset-password", customerAuthentication.ResetPasswordAfterOtp)
	customer.Post("/social-login", customerAuthentication.SocialSignupLoginCustomer)
	customer.Post("/signup", customerAuthentication.SignupCustomer)
	customer.Post("/verify-otp-for-signup", customerAuthentication.VerifyOtpForSignup)
	customer.Get("/get-misc-data", customerAuthentication.FetchAllMiscData)
	customer.Get("/get-security-ride-share-prices", securityRideHandler.FetchSecurityRideSharePrices)
	customer.Get("/get-onsite-protection-prices", onsiteProtectionHandler.FetchOnsiteProtectionPrices)
	customer.Get("/get-entourage-prices", entourageHandler.FetchEntouragePrices)

	customerProfile := customer.Group("/profile")
	customerProfile.Use(jwt, middlewares.Data)
	customerProfile.Get("/get-customer-data", customerAuthentication.FetchCustomerById)
	customerProfile.Put("/change-password", customerAuthentication.ChangeCustomerPassword)
	customerProfile.Put("/update-customer-data", customerAuthentication.UpdateCustomer)

	stripe := customer.Group("/stripe")
	stripe.Post("/checkCard", stripedetailsHandler.CheckCard)
	stripe.Post("/setDefaultCard", stripedetailsHandler.AddCardAsDefault)
	stripe.Post("/listCard", stripedetailsHandler.ListUserCards)
	stripe.Post("/deleteCard", stripedetailsHandler.DeleteCustomerCard)
	stripe.Post("/addCard", stripedetailsHandler.AddCard)
	stripe.Post("/addLatestCardAsDefault", stripedetailsHandler.AddLatestCardAsDefault)

	// bookings
	bookings := customer.Group("/bookings")
	// bookings.Use(jwt, middlewares.Data)
	bookings.Post("/add-securityRide-booking", securityRideHandler.AddSecurityRideBooking)
	bookings.Post("/add-onsiteProtection-booking", onsiteProtectionHandler.AddOnsiteProtectionBooking)
	bookings.Post("/add-entourage-booking", entourageHandler.AddEntourageBooking)
	bookings.Put("/change-payment-status", commonApis.ChangePaymentStatus)
	bookings.Get("/get-pending-bookings", commonApis.FetchPendingBookingsWithPagination)
	bookings.Get("/get-time-price-detail/:id", commonApis.FetchTimerPriceBookingById)
	bookings.Put("/update-timer-payment/:id", commonApis.UpdateTimePayment)
	bookings.Post("/send-alerts", commonApis.SendTwoTypeNotification)
	bookings.Get("/get-approved-bookings", commonApis.FetchApprovedBookingsWithPagination)
	bookings.Get("/get-guard-data", commonApis.FetchGuardByBooking)
	bookings.Get("/get-past-bookings", commonApis.GetPastBookings)
	bookings.Get("/generate-timer-otp", commonApis.GenerateTimerOtp)
	bookings.Get("/get-approved-booking-detail/:id", commonApis.FetchBookingById)
	bookings.Post("/add-review", commonApis.AddGuardReview)
	bookings.Get("/get-booking-status", commonApis.CheckBookingStatus)
	bookings.Put("/endMainTimerOrStartExtraTime", commonApis.EndMainTimerOrStartExtraTime)
	bookings.Get("/get-notifications", commonApis.GetAllNotifications)

	//google apis
	app.Get("/placeId", googleApiHandlers.GooglePlacesAutocomplete)
	app.Get("/place-details", googleApiHandlers.GooglePlaceAddressComponents)
}
