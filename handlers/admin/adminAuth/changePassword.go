package adminAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	adminMiddleware "security_provider_backend/dto/admin/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Change admin Password
// @Description change admin Password
// @Tags admin authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body adminAuth.ChangeAdminPasswordReqDto true "Change password of admin"
// @Produce json
// @Success 200 {object} adminAuth.ChangeAdminPasswordResDto
// @Router /admin/profile/change-password [put]
func ChangeAdminPassword(c *fiber.Ctx) error {

	var (
		adminColl = database.GetCollection("admin")
		data      adminAuth.ChangeAdminPasswordReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	adminData := adminMiddleware.GetAdminMiddlewareData(c)

	filter := bson.M{"_id": adminData.AdminId}

	result := adminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "admin not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by finding admin " + err.Error(),
		})
	}

	var admin entity.AdminEntity
	err = result.Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to decode admin data: " + err.Error(),
		})
	}

	if data.CurrentPassword != "" {
		err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(data.CurrentPassword))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "Current password is incorrect",
			})
		}
	}

	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to hash the new password",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	updateRes, err := adminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to update admin password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "admin not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.ChangeAdminPasswordResDto{
		Status:  true,
		Message: "Admin password updated successfully",
	})
}
