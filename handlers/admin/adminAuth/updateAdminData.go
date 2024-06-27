package adminAuthentication

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/adminAuth"
	middleware "security_provider_backend/dto/middleware"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	getStreamChatHandler "security_provider_backend/utils/getStream"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update admin
// @Description Update admin
// @Tags admin authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "customer ID"
// @Param admin formData adminAuth.UpdateAdminReqDto true "Update data of admin"
// @Param newAdminImage formData file false "admin profile image"
// @Produce json
// @Success 200 {object} adminAuth.UpdateAdminResDto
// @Router /admin/profile/update-admin-data [put]
func UpdateAdmin(c *fiber.Ctx) error {

	var (
		adminColl = database.GetCollection("admin")
		admin     entity.AdminEntity
		data      adminAuth.UpdateAdminReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.UpdateAdminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	adminData := middleware.GetMiddlewareData(c)

	filter := bson.M{"_id": adminData.Id}
	result := adminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.UpdateAdminResDto{
				Status:  false,
				Message: "admin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.UpdateAdminResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.UpdateAdminResDto{
			Status:  false,
			Message: "Failed to decode admin data: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("newAdminImage")
	var imageURL string
	if err != nil {
		imageURL = data.Image
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.UpdateAdminResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("admin/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.UpdateAdminResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": data.FirstName,
			"lastName":  data.LastName,
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := adminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.UpdateAdminResDto{
			Status:  false,
			Message: "Failed to update admin data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(adminAuth.UpdateAdminResDto{
			Status:  false,
			Message: "admin not found",
		})
	}

	err = getStreamChatHandler.UpdateStreamUserProfile(admin.Id.Hex(), data.FirstName+" "+data.LastName, imageURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.UpdateAdminResDto{
			Status:  false,
			Message: "Failed to update Stream user profile: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.UpdateAdminResDto{
		Status:  true,
		Message: "Admin data updated successfully",
		Data: adminAuth.UpdatedData{
			FirstName: data.FirstName,
			LastName:  data.LastName,
			Image:     imageURL,
			Email:     admin.Email,
			UpdatedAt: time.Now().UTC(),
		},
	})
}
