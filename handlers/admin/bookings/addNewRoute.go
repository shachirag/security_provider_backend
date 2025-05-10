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

	if len(data.PolyLines) == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.AddnewRouteResDto{
			Status:  false,
			Message: "polylines is mandatory",
		})
	}

	filter := bson.M{
		"$or": []bson.M{
			{"streamChannelIds.customerAdminChannel.customerAdminChannelId": data.ChannelId},
			{"streamChannelIds.guardAdminChannel.guardAdminChannelId": data.ChannelId},
			{"streamChannelIds.customerGuardChannel.customerGuardChannelId": data.ChannelId},
		},
		"isDeleted": false,
	}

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

	polyLineId := primitive.NewObjectID()

	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			update = bson.M{
				"$addToSet": bson.M{
					"onSiteLocation.polyLines": bson.M{
						"$each": []entity.PolyLines{
							{
								Id:       polyLineId,
								Status:   false,
								PolyLine: newPolyLines,
							},
						},
					},
				},
			}
		}

	case "Security Ride Share":
		if booking.Location != nil {
			update = bson.M{
				"$addToSet": bson.M{
					"location.polyLines": bson.M{
						"$each": []entity.PolyLines{
							{
								Id:       polyLineId,
								Status:   false,
								PolyLine: newPolyLines,
							},
						},
					},
				},
			}
		}
	case "Entourage":
		if booking.Entourage != nil {
			update = bson.M{
				"$addToSet": bson.M{
					"entourage.polyLines": bson.M{
						"$each": []entity.PolyLines{
							{
								Id:       polyLineId,
								Status:   false,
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
		Id:      polyLineId,
	})
}
