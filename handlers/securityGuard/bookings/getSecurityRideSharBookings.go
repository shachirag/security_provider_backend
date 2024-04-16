package guardBookingHandler

import (
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get bookings
// @Tags guard bookings
// @Description Get bookings
// @Produce json
// @Success 200 {object} guardBookings.SecurityRideShareBookingResData
// @Router /guard/bookings/get-securityRideShare-bookings [get]
func GetSecurityRideShareBookings(c *fiber.Ctx) error {

	var (
		bookingColl = database.GetCollection("booking")
	)

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{
		"status":                          "pending",
		"paymentStatus":                   "initiated",
		"type":                            "Security Ride Share",
		"guardVehicleInformation.guardId": guardData.Id,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.SecurityRideShareBookingResData{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	customerIds := []primitive.ObjectID{}
	var bookingData []guardBookings.GetSecurityRideShareBookingRes
	for cursor.Next(ctx) {
		var guard entity.BookingEntity
		if err := cursor.Decode(&guard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.SecurityRideShareBookingResData{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIds = append(customerIds, guard.CustomerId)

		var subtype string
		if guard.SubType != nil {
			subtype = *guard.SubType
		}

		bookingData = append(bookingData, guardBookings.GetSecurityRideShareBookingRes{
			Id:              guard.Id,
			Type:            guard.Type,
			SubType:         subtype,
			GuardType:       guard.GuardType,
			BookingDateTime: guard.DateTime,
			TotalAmount:     guard.Price.TotalAmount,
			Status:          guard.Status,
		})
	}

	customerDetails := map[primitive.ObjectID]entity.CustomerEntity{}
	if len(customerIds) > 0 {
		customerFilter := bson.M{"_id": bson.M{"$in": customerIds}}
		customerCur, err := database.GetCollection("customer").Find(ctx, customerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.OnsiteBookingResData{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
		defer customerCur.Close(ctx)

		for customerCur.Next(ctx) {
			var customer entity.CustomerEntity
			err := customerCur.Decode(&customer)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.OnsiteBookingResData{
					Status:  false,
					Message: "Failed to decode customer data: " + err.Error(),
				})
			}
			customerDetails[customer.Id] = customer
		}
	}

	for i, _ := range bookingData {
		guard, exists := customerDetails[customerIds[i]]
		if exists {
			bookingData[i].Customer.Id = guard.Id
			bookingData[i].Customer.Name = guard.Name
			bookingData[i].Customer.Image = guard.Image
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.SecurityRideShareBookingResData{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.SecurityRideShareBookingResData{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
