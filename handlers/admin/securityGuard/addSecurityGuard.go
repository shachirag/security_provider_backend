package securityGuardHandler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"
	getStreamChatHandler "security_provider_backend/utils/getStream"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

const charset = "11111111"

var ctx = context.Background()

// @Summary Add SecurityGuard
// @Tags admin securityGuard
// @Description Add SecurityGuard
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param provider formData securityGuard.AddSecurityGuardReqDto true "add fitnessCenter"
// @Param securityGuardImage formData file false "fitnessCenterImage"
// @Param qualifications formData []file false "qualifications"
// @Param idProofs formData []file false "idProofs"
// @Produce json
// @Success 200 {object} securityGuard.AddSecurityGuardResDto
// @Router /admin/securityGuard/add-security-guard [post]
func AddSecurityGuard(c *fiber.Ctx) error {

	var (
		securityGuardColl     = database.GetCollection("securityGuard")
		data                  securityGuard.AddSecurityGuardReqDto
		securityGuardData     entity.SecurityGuardEntity
		securityGuardImageUrl string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{
		"email":     smallEmail,
		"isDeleted": false,
	}

	exists, err := securityGuardColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	formFiles := form.File["qualifications"]
	if len(formFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "No qualifications uploaded",
		})
	}

	idProofsFormFiles := form.File["idProofs"]
	if len(idProofsFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "No idProofs uploaded",
		})
	}

	securityGuardImageFiles := form.File["securityGuardImage"]
	if len(securityGuardImageFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "SecurityGuard Image is required",
		})
	}

	for _, formFile := range securityGuardImageFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload securityGuardImage to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("securityGuard/%v-image-%s", id.Hex(), formFile.Filename)

		securityGuardImage, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload securityGuardImage to S3: " + err.Error(),
			})
		}

		securityGuardImageUrl = securityGuardImage
	}

	var qualifications []entity.Qualifications
	for i, formFile := range formFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload qualification to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("qualifications/%v-documents-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload qualification to S3: " + err.Error(),
			})
		}

		qualifications = append(qualifications, entity.Qualifications{
			Name:     data.QualificationName[i],
			Document: imageURL,
		})
	}

	// password := make([]byte, 8)

	// for i := range password {
	// 	password[i] = charset[rand.Intn(len(charset))]
	// }

	password := "Hi@12345"

	hashPass, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Internal server error, error while hashing the password: " + err.Error(),
		})
	}

	// _, err = utils.SendEmailToGuardForPassword(data.Email, data.FirstName+" "+data.LastName, string(password))
	// if err != nil {
	// 	return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
	// 		Status:  false,
	// 		Message: "Internal server error, sending email: " + err.Error(),
	// 	})
	// }

	guardId := primitive.NewObjectID()
	securityGuardData = entity.SecurityGuardEntity{
		Id:        guardId,
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     smallEmail,
		Address:   data.Address,
		PhoneNumber: entity.PhoneNumber{
			DialCode:    data.DialCode,
			Number:      data.Number,
			CountryCode: data.CountryCode,
		},
		IsAvailable:    true,
		Password:       string(hashPass),
		Image:          securityGuardImageUrl,
		Qualifications: qualifications,
		IdProofs:       make([]string, 0),
		Reviews: entity.Reviews{
			TotalReviews: 0,
			AvgRating:    0,
		},
		IsDeleted: false,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	for _, formFile := range idProofsFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload idProofs to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("idProofs/%v-documents-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload idProofs to S3: " + err.Error(),
			})
		}

		securityGuardData.IdProofs = append(securityGuardData.IdProofs, imageURL)
	}

	if securityGuardData.StripeDetails == nil {
		securityGuardData.StripeDetails = &entity.StripeDetails{}
	}

	securityGuardData.StripeDetails.StripeCustomerId, err = utils.CreateGuardStripeUser(&securityGuardData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Error creating stripe user: " + err.Error(),
		})
	}

	_, err = securityGuardColl.InsertOne(ctx, securityGuardData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Failed to insert security guard data into MongoDB: " + err.Error(),
		})
	}

	getStreamId, getStreamToken, err := getStreamChatHandler.CreateGetStreamUser(guardId, data.FirstName+" "+data.LastName, securityGuardImageUrl, securityGuardData.GetStreamInfo.StreamId, securityGuardData.GetStreamInfo.StreamToken, "guard")
	if err != nil {
		return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Failed to create GetStream admin: " + err.Error(),
		})
	}

	updateData := bson.M{
		"$set": bson.M{
			"getStreamInfo.streamId":    getStreamId,
			"getStreamInfo.streamToken": getStreamToken,
		},
	}

	_, err = securityGuardColl.UpdateOne(ctx, bson.M{"email": smallEmail, "isDeleted": false}, updateData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Failed to update device info into MongoDB: " + err.Error(),
		})
	}

	fitnessRes := securityGuard.AddSecurityGuardResDto{
		Status:  true,
		Message: "Security Guard added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}
