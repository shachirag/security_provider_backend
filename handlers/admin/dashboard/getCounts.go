package dashboardHandler

import (
	"context"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/dashboard"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

var ctx = context.Background()

// @Summary Count All
// @Description Count the number of documents in various collections
// @Tags dashboard in admin pannel
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
// @Produce json
// @Success 200 {object} dashboard.GetAllCounts
// @Router /admin/dashboard/get-counts [get]
func CountAll(c *fiber.Ctx) error {

	var (
		bookingColl       = database.GetCollection("booking")
		vehicleColl       = database.GetCollection("vehicle")
		securityGuardColl = database.GetCollection("securityGuard")
	)

	vehicleFilter := bson.M{"isDeleted": false}
	guardFilter := bson.M{"isDeleted": false}
	bookingRequestFilter := bson.M{
		"status":        "pending",
		"paymentStatus": "success",
		"guardVechileInformation": bson.M{
			"$exists": false,
		}}
	upcomingBookingsFilter := bson.M{
		"status":        "pending",
		"paymentStatus": "success",
		"guardVechileInformation": bson.M{
			"$exists": true,
		}}
	ongoingBookingsFilter := bson.M{
		// "status":        "completed",
		"paymentStatus": "success",
	}
	bookingsCompletedFilter := bson.M{
		"status":        "completed",
		"paymentStatus": "success",
	}
	vehicleCount, err1 := vehicleColl.CountDocuments(ctx, vehicleFilter)
	guardCount, err2 := securityGuardColl.CountDocuments(ctx, guardFilter)
	bookingRequestCount, err3 := bookingColl.CountDocuments(ctx, bookingRequestFilter)
	ongoingBookingsCount, err4 := bookingColl.CountDocuments(ctx, ongoingBookingsFilter)
	upcomingBookingsCount, err5 := bookingColl.CountDocuments(ctx, upcomingBookingsFilter)
	bookingsCompletedCount, err6 := bookingColl.CountDocuments(ctx, bookingsCompletedFilter)

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil || err6 != nil {
		return c.Status(500).JSON(dashboard.GetAllCounts{
			Status:  false,
			Message: "Error while counting documents",
		})
	}

	return c.Status(200).JSON(dashboard.GetAllCounts{
		Status:  true,
		Message: "Successfully counted documents in various collections.",
		Data: dashboard.DashboardCount{
			VehiclesCount:     vehicleCount,
			GuardsCount:       guardCount,
			BookingRequests:   bookingRequestCount,
			OngoingBookings:   ongoingBookingsCount,
			UpcomingBookings:  upcomingBookingsCount,
			BookingsCompleted: bookingsCompletedCount,
		},
	})
}
