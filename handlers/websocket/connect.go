package websocket

import (
	"fmt"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"

	"github.com/gofiber/fiber/v2"
)

func WebsocketConnect(c *fiber.Ctx) error {
	fmt.Println(c)
	// fmt.Println(c.GetReqHeaders())
	fmt.Println(string(c.Request().Body()))
	// fmt.Println(c.Get("Sec-WebSocket-Key"))
	return c.Status(fiber.StatusOK).JSON(onsiteProtection.BookingDetailResDto{
		Status:  true,
		Message: "Booking Detail Fetched Successfully",
		// Customer: bookingRes,
	})
}
