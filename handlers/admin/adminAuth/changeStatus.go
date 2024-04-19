package adminAuthentication

import (
	"errors"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		result, err := bookingColl.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update Booking")
		}

		if result.ModifiedCount == 0 {
			return nil, errors.New("no Documents were Modified")
		}

		// if booking.GuardVechileInformation != nil {
		// 	guardId := booking.GuardVechileInformation.GuardId
		// 	vehicleId := booking.GuardVechileInformation.VehicleId

		// 	var guardUpdate bson.M
		// 	if status == "approved" {
		// 		guardUpdate = bson.M{
		// 			"$set": bson.M{
		// 				"isAvailable": false,
		// 			},
		// 		}
		// 	} else {
		// 		guardUpdate = bson.M{
		// 			"$set": bson.M{
		// 				"isAvailable": true,
		// 			},
		// 		}
		// 	}

		// 	securityGuardFilter := bson.M{"_id": guardId}
		// 	_, err = database.GetCollection("securityGuard").UpdateOne(sessCtx, securityGuardFilter, guardUpdate)
		// 	if err != nil {
		// 		return nil, errors.New("failed to update Security Guard")
		// 	}

		// 	var vehicleUpdate bson.M
		// 	if status == "approved" {
		// 		vehicleUpdate = bson.M{
		// 			"$set": bson.M{
		// 				"isAvailable": false,
		// 			},
		// 		}
		// 	} else {
		// 		vehicleUpdate = bson.M{
		// 			"$set": bson.M{
		// 				"isAvailable": true,
		// 			},
		// 		}
		// 	}

		// 	vehicleFilter := bson.M{"_id": vehicleId}
		// 	_, err = database.GetCollection("vehicle").UpdateOne(sessCtx, vehicleFilter, vehicleUpdate)
		// 	if err != nil {
		// 		return nil, errors.New("failed to update Vehicle")
		// 	}
		// }

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.StatusResDto{
			Status:  false,
			Message: "Failed to insert review data or update totalReviews" + err.Error(),
		})
	}

	if status == "rejected" {
		// fmt.Println("96")
		websocket.SendWebsocketBookingData(bookingObjID, true, false, false)
	} else if status == "approved" {
		// fmt.Println("99")
		websocket.SendWebsocketBookingData(bookingObjID, true, true, false)
	}

	response := adminAuth.StatusResDto{
		Status:  true,
		Message: "Success",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
