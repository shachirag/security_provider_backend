package bookingsHandler

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch admin unread counts
// @Description Fetch admin unread counts
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} adminAuth.AdminUnreadCountsResDto
// @Router /admin/bookings/admin-unread-counts [get]
func FetchAdminUnreadCounts(c *fiber.Ctx) error {

	var admin entity.AdminEntity

	adminData := middleware.GetMiddlewareData(c)

	adminColl := database.GetCollection("admin")

	err := adminColl.FindOne(ctx, bson.M{"_id": adminData.Id}).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.AdminUnreadCountsResDto{
				Status:  false,
				Message: "admin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.AdminUnreadCountsResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.AdminUnreadCountsResDto{
		Status:               true,
		Message:              "Admin data retrieved successfully",
		UnreadCounts:         admin.TotalUnreadCounts,
		LocationUnreadCounts: admin.TotalLocationUnreadCounts,
	})
}
