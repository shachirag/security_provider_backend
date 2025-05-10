package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"
	"security_provider_backend/utils/websocket"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary accept route
// @Tags guard bookings
// @Description accept route
// @Accept multipart/form-data
// @Param Authorization header	string true	"Authentication header"
// @Param guard body guardBookings.AcceptRouteReqDto true "accept route"
// @Produce json
// @Success 200 {object} guardBookings.AcceptRouteResDto
// @Router /guard/bookings/accept-route [put]
func AcceptRoute(c *fiber.Ctx) error {
	var (
		bookingColl = database.GetCollection("booking")
		data        guardBookings.AcceptRouteReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.PolyLineId.IsZero() {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.AcceptRouteResDto{
			Status:  false,
			Message: "booking Id is mandatory",
		})
	}

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status": "ongoing",
		"guardVechileInformation.guards": bson.M{
			"$elemMatch": bson.M{
				"id": guardData.Id,
			},
		},
		"isDeleted": false,
	}

	var booking entity.BookingEntity
	result := bookingColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardBookings.AcceptRouteResDto{
				Status:  false,
				Message: "booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
			Status:  false,
			Message: "internal server error",
		})
	}

	err = result.Decode(&booking)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
			Status:  false,
			Message: "Failed to decode booking data: " + err.Error(),
		})
	}

	isMainGuard := false
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			if guardData.Id == guard.Id && guard.Role == "leader" {
				isMainGuard = true
			}
		}
	}

	update := bson.M{}
	polyLineFilter := bson.M{}

	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			_, err := bookingColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"onSiteLocation.polyLines.$[].status": false}})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
					Status:  false,
					Message: "Failed to update existing polylines status: " + err.Error(),
				})
			}

			polyLineFilter = bson.M{
				"onSiteLocation.polyLines": bson.M{
					"$elemMatch": bson.M{
						"id": data.PolyLineId,
					},
				},
			}

			update = bson.M{
				"$set": bson.M{
					"onSiteLocation.polyLines.$.status": true,
				},
			}

		}

	case "Security Ride Share":
		if booking.Location != nil {
			_, err := bookingColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"location.polyLines.$[].status": false}})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
					Status:  false,
					Message: "Failed to update existing polylines status: " + err.Error(),
				})
			}

			polyLineFilter = bson.M{
				"location.polyLines": bson.M{
					"$elemMatch": bson.M{
						"id": data.PolyLineId,
					},
				},
			}

			update = bson.M{
				"$set": bson.M{
					"location.polyLines.$.status": true,
				},
			}
		}
	case "Entourage":
		if booking.Entourage != nil {
			_, err := bookingColl.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"entourage.polyLines.$[].status": false}})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
					Status:  false,
					Message: "Failed to update existing polylines status: " + err.Error(),
				})
			}

			polyLineFilter = bson.M{
				"entourage.polyLines": bson.M{
					"$elemMatch": bson.M{
						"id": data.PolyLineId,
					},
				},
			}

			update = bson.M{
				"$set": bson.M{
					"entourage.polyLines.$.status": true,
				},
			}

		}
	}

	updateRes, err := bookingColl.UpdateOne(ctx, polyLineFilter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.AcceptRouteResDto{
			Status:  false,
			Message: "Failed to update booking data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(guardBookings.AcceptRouteResDto{
			Status:  false,
			Message: "booking not found",
		})
	}

	websocket.SendWebsocketBookingData(booking.Id, true, false, true, true)
	websocket.SendNormalGuardWebsocketData(booking.Id, isMainGuard)

	return c.Status(fiber.StatusOK).JSON(guardBookings.AcceptRouteResDto{
		Status:  true,
		Message: "Route Accepted Successfully",
	})
}
