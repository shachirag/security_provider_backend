package adminAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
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

	status := c.Query("status")

	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	if data.VehicleId == &primitive.NilObjectID {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "vehicleId is mandatary",
		})
	}

	if data.GuardId == &primitive.NilObjectID {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "guardId is mandatary",
		})
	}

	filter := bson.M{"_id": bookingObjID}

	var update bson.M
	if status == "rejected" {
		update = bson.M{
			"$set": bson.M{
				"status":       status,
				"cancelReason": data.CancelReason,
				"updatedAt":    time.Now().UTC(),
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
	} else {
		update = bson.M{
			"$set": bson.M{
				"status":    status,
				"updatedAt": time.Now().UTC(),
			},
		}
	}

	result, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "Failed to change status: " + err.Error(),
		})
	}

	if result.ModifiedCount == 0 {
		return c.Status(fiber.StatusOK).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "No documents were modified",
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
