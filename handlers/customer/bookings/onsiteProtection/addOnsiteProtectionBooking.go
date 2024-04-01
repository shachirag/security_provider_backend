package onsiteProtection

import (
	"context"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary add booking
// @Description add booking
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body onsiteProtection.AddBookingReqDto true "add booking"
// @Produce json
// @Success 200 {object} onsiteProtection.AddBookingResDto
// @Router /customer/bookings/add-onsiteProtection-booking [post]
func AddOnsiteProtectionBooking(c *fiber.Ctx) error {
	var (
		bookingColl   = database.GetCollection("booking")
		data          onsiteProtection.AddBookingReqDto
		bookingEntity entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	securityGuardID, err := primitive.ObjectIDFromHex(data.GuardId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	customerID, err := primitive.ObjectIDFromHex(data.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	currentCount, err := bookingColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to count documents in service collection: " + err.Error(),
		})
	}

	bookingId := fmt.Sprintf("%06d", currentCount+1)

	var dateTime time.Time
	if data.DateTime != "" {
		dateTime, err = time.Parse(time.DateTime, data.DateTime)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Failed to parse dateTime date: " + err.Error(),
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "dateTime is mandatory",
		})
	}

	var polylines []entity.PolyLines
	for _, polyline := range data.Polylines {
		polylines = append(polylines, entity.PolyLines{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}

	// if polylines != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
	// 		Status:  false,
	// 		Message: "polylines comes nil",
	// 	})
	// }

	var pickupAddresses []entity.Destinations
	for i := range data.PickupAddress {
		latitude, err := strconv.ParseFloat(data.Latitude[i], 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Invalid latitude format",
			})
		}

		longitude, err := strconv.ParseFloat(data.Longitude[i], 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Invalid longitude format",
			})
		}

		pickupAddresses = append(pickupAddresses, entity.Destinations{
			Coordinates: []float64{longitude, latitude},
			Add:         data.PickupAddress[i],
			Type:        "Point",
		})
	}

	id := primitive.NewObjectID()
	bookingEntity = entity.BookingEntity{
		Id:        id,
		GuardType: data.GuardType,
		Type:      data.Type,
		BookingId: bookingId,
		HowMuchTime: &entity.HowMuchTime{
			Hour:  data.HowMuchTime.Hour,
			Price: data.HowMuchTime.Price,
		},
		Reason:     data.Purpose,
		CustomerId: customerID,
		Price: entity.Price{
			TotalAmount: data.TotalAmount,
		},
		DateTime:               dateTime,
		WillGuardLeaveProperty: &data.WillGuardLeaveProperty,
		Destinations:           &pickupAddresses,
		PolyLines:              &polylines,
		GuardVechileInformation: entity.GuardVechileInformation{
			GuardId: securityGuardID,
		},
		PaymentStatus: "initiated",
		Status:        "pending",
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	_, err = bookingColl.InsertOne(ctx, bookingEntity)
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to add route: " + err.Error(),
		})
	}

	return c.Status(200).JSON(onsiteProtection.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}
