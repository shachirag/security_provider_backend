package adminAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary change booking status
// @Tags admin bookings
// @Description change booking status
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body adminAuth.BookingStatusReqDto true "forgot password for Customer"
// @Param bookingId query string true "booking Id"
// @Param status query string false "change status"
// @Produce json
// @Success 200 {object} adminAuth.StatusResDto
// @Router /admin/bookings/change-booking-status [put]
func ChangeBookingStatus(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
		data        adminAuth.BookingStatusReqDto
	)

	bookingId := c.Query("bookingId")
	bookingObjID, err := primitive.ObjectIDFromHex(bookingId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	adminData := middleware.GetMiddlewareData(c)
	status := c.Query("status")

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	filter := bson.M{"_id": bookingObjID}

	var booking entity.BookingEntity
	err = database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by finding booking " + err.Error(),
		})
	}

	var update bson.M

	if status == "rejected" {
		update = bson.M{
			"$set": bson.M{
				"status":          status,
				"cancelBy.reason": data.CancelReason,
				"cancelBy.id":     adminData.Id,
				"cancelBy.type":   "admin",
				"updatedAt":       time.Now().UTC(),
			},
		}

	} else if status == "approved" {
		update = bson.M{
			"$set": bson.M{
				"status": status,
				"guardVechileInformation": bson.M{
					"guardId":   data.GuardId,
					"vehicleId": data.VehicleId,
				},
				"updatedAt": time.Now().UTC(),
			},
		}
	}

	result, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by update booking",
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "No Documents were modified",
		})
	}

	if status == "rejected" {
		websocket.SendWebsocketBookingData(bookingObjID, true, false, false)
	} else if status == "approved" {
		websocket.SendWebsocketBookingData(bookingObjID, true, true, false)
	}

	response := adminAuth.StatusResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
