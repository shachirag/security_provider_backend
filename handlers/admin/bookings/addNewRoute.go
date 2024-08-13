package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Add New Route
// @Tags admin bookings
// @Description Add New Route
// @Accept multipart/form-data
// @Param Authorization header	string true	"Authentication header"
// @Param admin body bookings.AddnewRouteReqDto true "add fitnessCenter"
// @Produce json
// @Success 200 {object} bookings.AddnewRouteResDto
// @Router /admin/bookings/add-new-route [post]
func AddNewRoute(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
		data        bookings.AddnewRouteReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.BookingId.IsZero() {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "booking Id is mandatory",
		})
	}

	bookingId, err := primitive.ObjectIDFromHex(data.BookingId.Hex())
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "Invalid booking ID format",
		})
	}

	filter := bson.M{"_id": bookingId}
	var booking entity.BookingEntity
	result := bookingColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.AddnewRouteResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "internal server error",
		})
	}

	err = result.Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "Failed to decode booking data: " + err.Error(),
		})
	}

	var newPolyLines []entity.PolyLine
	for _, polylineData := range data.PolyLines {
		newPolyLines = append(newPolyLines, entity.PolyLine{
			Lat: polylineData.Lat,
			Lng: polylineData.Lng,
		})
	}

	update := bson.M{}

	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			_, err := bookingColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"onSiteLocation.polyLines.$[].status": false}})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
					Status:  false,
					Message: "Failed to update existing polylines status: " + err.Error(),
				})
			}
			update = bson.M{
				"$addToSet": bson.M{
					"onSiteLocation.polyLines": bson.M{
						"$each": []entity.PolyLines{
							{
								Id:       primitive.NewObjectID(),
								Status:   true,
								PolyLine: newPolyLines,
							},
						},
					},
				},
			}
		}

	case "Security Ride Share":
		if booking.Location != nil {
			_, err := bookingColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"location.polyLines.$[].status": false}})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
					Status:  false,
					Message: "Failed to update existing polylines status: " + err.Error(),
				})
			}
			update = bson.M{
				"$addToSet": bson.M{
					"location.polyLines": bson.M{
						"$each": []entity.PolyLines{
							{
								Id:       primitive.NewObjectID(),
								Status:   true,
								PolyLine: newPolyLines,
							},
						},
					},
				},
			}
		}
	}

	updateRes, err := bookingColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "Failed to update booking data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "booking not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.AddnewRouteResDto{
		Status:  true,
		Message: "New Route Updated Successfully",
	})
}
