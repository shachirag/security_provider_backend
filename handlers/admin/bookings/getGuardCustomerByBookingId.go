package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch guard-customer
// @Description Fetch guard-customer
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param bookingId query string true "booking ID"
// @Produce json
// @Success 200 {object} bookings.GuardCustomerResDto
// @Router /admin/bookings/get-guard-customer [get]
func GetGuardCustomerByBookingOd(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	idParam := c.Query("bookingId")

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.GuardCustomerResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.GuardCustomerResDto{
				Status:  false,
				Message: "Booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GuardCustomerResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	guardId := primitive.ObjectID{}
	var guard entity.SecurityGuardEntity

	if booking.GuardVechileInformation != nil {
		guardId = booking.GuardVechileInformation.GuardId
		err = database.GetCollection("securityGuard").FindOne(ctx, bson.M{"_id": guardId}).Decode(&guard)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.GuardCustomerResDto{
				Status:  false,
				Message: "Failed to get the guard: " + err.Error(),
			})
		}
	}

	var customer entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.GuardCustomerResDto{
			Status:  false,
			Message: "Failed to get the customer: " + err.Error(),
		})
	}

	var totalAdminUnreadMessages int32
	if booking.Chat.CustomerAdminChatRoom != nil {
		totalAdminUnreadMessages = booking.Chat.CustomerAdminChatRoom.AdminTotalUnreadMessaegs
	}

	var GuardAdminChatTotalAdminUnreadMessages int32
	if booking.Chat.GuardAdminChatRoom != nil {
		GuardAdminChatTotalAdminUnreadMessages = booking.Chat.GuardAdminChatRoom.AdminTotalUnreadLocations
	}

	bookingRes := bookings.Data{
		Customer: bookings.CustomerRes{
			Id:                  customer.Id,
			Type:                "Customer",
			Name:                customer.Name,
			Image:               customer.Image,
			ChatRoomType:        "customerAdminChatRoom",
			TotalUnreadMessages: totalAdminUnreadMessages,
		},
		Guard: bookings.GuardRes{
			Id:                  guard.Id,
			Type:                "Guard",
			FirstName:           guard.FirstName,
			LastName:            guard.LastName,
			ChatRoomType:        "guardAdminChatRoom",
			TotalUnreadMessages: GuardAdminChatTotalAdminUnreadMessages,
		},
	}

	return c.Status(fiber.StatusOK).JSON(bookings.GuardCustomerResDto{
		Status:  true,
		Message: "Booking Detail Fetched Successfully",
		Data:    bookingRes,
	})
}
