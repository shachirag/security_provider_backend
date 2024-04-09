package guardBookingHandler

import (
	"context"
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Get bookings
// @Tags guard bookings
// @Description Get bookings
// @Produce json
// @Success 200 {object} guardBookings.OnsiteBookingResData
// @Router /guard/get-onsite-bookings [get]
func GetOnsiteBookings(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")

	filter := bson.M{
		"status":        "pending",
		"paymentStatus": "initiated",
		"type":          "Onsite Protection",
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.OnsiteBookingResData{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []guardBookings.GetOnsiteBookingRes
	var customerIDs []primitive.ObjectID

	for cursor.Next(ctx) {
		var guard entity.BookingEntity
		if err := cursor.Decode(&guard); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.OnsiteBookingResData{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, guard.CustomerId)

		bookingData = append(bookingData, guardBookings.GetOnsiteBookingRes{
			Id:              guard.Id,
			Type:            guard.Type,
			GuardType:       guard.GuardType,
			BookingDateTime: guard.DateTime,
			TotalAmount:     guard.Price.TotalAmount,
			Status:          guard.Status,
		})
	}

	customerDetails := map[primitive.ObjectID]entity.CustomerEntity{}
	if len(customerIDs) > 0 {
		customerFilter := bson.M{"_id": bson.M{"$in": customerIDs}}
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
		guard, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Id = guard.Id
			bookingData[i].Customer.Name = guard.Name
			bookingData[i].Customer.Image = guard.Image
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(guardBookings.OnsiteBookingResData{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.OnsiteBookingResData{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}

// func getCustomersByID(ctx context.Context, customerIDs []primitive.ObjectID) (map[primitive.ObjectID]guardBookings.CustomerData, error) {
// 	customerColl := database.GetCollection("customer")
// 	filter := bson.M{"_id": bson.M{"$in": customerIDs}}
// 	cursor, err := customerColl.Find(ctx, filter)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer cursor.Close(ctx)

// 	var customers []entity.CustomerEntity
// 	if err := cursor.All(ctx, &customers); err != nil {
// 		return nil, err
// 	}

// 	if len(customers) == 0 {
// 		return nil, fmt.Errorf("no customer data found for the given IDs")
// 	}

// 	customerData := make(map[primitive.ObjectID]guardBookings.CustomerData)
// 	abc, _ := json.Marshal(customerData)
// 	fmt.Println(string(abc))
// 	for _, customer := range customers {
// 		customerData[customer.Id] = guardBookings.CustomerData{
// 			Id:    customer.Id,
// 			Name:  customer.Name,
// 			Image: customer.Image,
// 		}
// 	}

// 	return customerData, nil
// }
