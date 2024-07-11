package adminAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch admin By ID
// @Description Fetch admin By ID
// @Tags admin authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} adminAuth.LoginAdminResDto
// @Router /admin/profile/get-admin-data [get]
func FetchAdminById(c *fiber.Ctx) error {

	var admin entity.AdminEntity

	adminData := middleware.GetMiddlewareData(c)

	adminColl := database.GetCollection("admin")

	err := adminColl.FindOne(ctx, bson.M{"_id": adminData.Id}).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "admin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Failed to fetch admin from MongoDB: " + err.Error(),
		})
	}

	adminRes := adminAuth.AdminResDto{
		Id:        admin.Id,
		FirstName: admin.FirstName,
		LastName:  admin.LastName,
		Email:     admin.Email,
		Image:     admin.Image,
		CreatedAt: admin.CreatedAt,
		UpdatedAt: admin.UpdatedAt,
		GetStreamInfo: adminAuth.GetStreamInfo{
			StreamToken: admin.GetStreamInfo.StreamToken,
			StreamId:    admin.GetStreamInfo.StreamId,
		},
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.LoginAdminResDto{
		Status:   true,
		Message:  "Admin data retrieved successfully",
		Customer: &adminRes,
	})
}
