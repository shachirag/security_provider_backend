package guardAuthentication

import (
	"fmt"
	"security_provider_backend/database"
	middleware "security_provider_backend/dto/middleware"
	guardAuthorization "security_provider_backend/dto/securityGuard/guardAuth"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	getStreamChatHandler "security_provider_backend/utils/getStream"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update guard
// @Description Update guard
// @Tags guard authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param guard formData guardAuthorization.UpdateGuardReqDto true "Update data of guard"
// @Param newGuardImage formData file false "guard profile image"
// @Produce json
// @Success 200 {object} guardAuthorization.UpdateGuardResDto
// @Router /guard/profile/update-guard-data [put]
func UpdateGuard(c *fiber.Ctx) error {

	var (
		guardColl = database.GetCollection("securityGuard")
		guard     entity.SecurityGuardEntity
		data      guardAuthorization.UpdateGuardReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(guardAuthorization.UpdateGuardResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	guardData := middleware.GetMiddlewareData(c)

	filter := bson.M{"_id": guardData.Id}
	result := guardColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(guardAuthorization.UpdateGuardResDto{
				Status:  false,
				Message: "guard not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(&guard)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("newGuardImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldImage
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("guard/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": data.FirstName,
			"lastName":  data.LastName,
			"phoneNumber": bson.M{
				"dialCode":    data.DialCode,
				"number":      data.PhoneNumber,
				"countryCode": data.CountryCode,
			},
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := guardColl.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, err
		}

		if updateRes.MatchedCount == 0 {
			return nil, err
		}

		bookingFilter := bson.M{
			"guardVechileInformation.guards": bson.M{
				"$elemMatch": bson.M{
					"id": guardData.Id,
				},
			},
			"isDeleted": false,
		}

		bookingUpdate := bson.M{
			"$set": bson.M{
				"guardVechileInformation.$.firstName":               data.FirstName,
				"guardVechileInformation.$.lastName":                data.LastName,
				"guardVechileInformation.$.image":                   imageURL,
				"guardVechileInformation.$.phoneNumber.dialCode":    data.DialCode,
				"guardVechileInformation.$.phoneNumber.number":      data.PhoneNumber,
				"guardVechileInformation.$.phoneNumber.countryCode": data.CountryCode,
			},
		}

		_, err = database.GetCollection("booking").UpdateMany(ctx, bookingFilter, bookingUpdate)
		if err != nil {
			return nil, err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
			Status:  false,
			Message: "Failed to end session" + err.Error(),
		})
	}

	err = getStreamChatHandler.UpdateStreamUserProfile(guard.Id.Hex(), data.FirstName+" "+data.LastName, imageURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardAuthorization.UpdateGuardResDto{
			Status:  false,
			Message: "Failed to update Stream user profile: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardAuthorization.UpdateGuardResDto{
		Status:  true,
		Message: "Security Guard Profile Updated Successfully",
	})
}
