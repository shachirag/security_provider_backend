package securityGuardHandler

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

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

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	// formFiles := form.File["qualifications"]
	// if len(formFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
	// 		Status:  false,
	// 		Message: "No qualifications uploaded",
	// 	})
	// }

	// idProofsFormFiles := form.File["idProofs"]
	// if len(idProofsFormFiles) == 0 {
	// 	return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
	// 		Status:  false,
	// 		Message: "No idProofs uploaded",
	// 	})
	// }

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

	// var qualifications []entity.Qualifications
	// for i, formFile := range formFiles {
	// 	file, err := formFile.Open()
	// 	if err != nil {
	// 		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
	// 			Status:  false,
	// 			Message: "Failed to upload qualification to S3: " + err.Error(),
	// 		})
	// 	}

	// 	id := primitive.NewObjectID()
	// 	fileName := fmt.Sprintf("qualifications/%v-documents-%s", id.Hex(), formFile.Filename)

	// 	imageURL, err := utils.UploadToS3(fileName, file)
	// 	if err != nil {
	// 		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
	// 			Status:  false,
	// 			Message: "Failed to upload qualification to S3: " + err.Error(),
	// 		})
	// 	}

	// 	qualifications = append(qualifications, entity.Qualifications{
	// 		Name:     data.QualificationName[i],
	// 		Document: imageURL,
	// 	})
	// }

	longitude, err := strconv.ParseFloat(data.Longitude, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Invalid longitude format",
		})
	}

	latitude, err := strconv.ParseFloat(data.Latitude, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Invalid latitude format",
		})
	}

	password := make([]byte, 8)

	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}

	hashPass, err := bcrypt.GenerateFromPassword(password, 12)
	if err != nil {
		return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Internal server error, error while hashing the password: " + err.Error(),
		})
	}

	_, err = utils.SendEmail(data.Email, string(hashPass))
	if err != nil {
		return c.Status(500).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Internal server error, sending email: " + err.Error(),
		})
	}

	securityGuardData = entity.SecurityGuardEntity{
		Id:        primitive.NewObjectID(),
		FirstName: data.FirstName,
		LastName:  data.LastName,
		Email:     data.Email,
		Address: entity.Address{
			Coordinates: []float64{longitude, latitude},
			Type:        "Point",
			Add:         data.Address,
		},
		PhoneNumber: entity.PhoneNumber{
			DialCode:    data.DialCode,
			Number:      data.Number,
			CountryCode: data.CountryCode,
		},
		Password:       string(hashPass),
		Image:          securityGuardImageUrl,
		// Qualifications: qualifications,
		IdProofs:       make([]string, 0),
		Reviews: entity.Reviews{
			TotalReviews: 0,
			AvgRating:    0,
		},
		IsDeleted: false,
		UpdatedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(),
	}

	// for _, formFile := range formFiles {
	// 	file, err := formFile.Open()
	// 	if err != nil {
	// 		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
	// 			Status:  false,
	// 			Message: "Failed to upload qualification to S3: " + err.Error(),
	// 		})
	// 	}

	// 	id := primitive.NewObjectID()
	// 	fileName := fmt.Sprintf("qualifications/%v-documents-%s", id.Hex(), formFile.Filename)

	// 	imageURL, err := utils.UploadToS3(fileName, file)
	// 	if err != nil {
	// 		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
	// 			Status:  false,
	// 			Message: "Failed to upload qualification to S3: " + err.Error(),
	// 		})
	// 	}

	// 	securityGuardData.Qualifications = append(securityGuardData.Qualifications, imageURL)
	// }

	// for _, formFile := range idProofsFormFiles {
	// 	file, err := formFile.Open()
	// 	if err != nil {
	// 		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
	// 			Status:  false,
	// 			Message: "Failed to upload idProofs to S3: " + err.Error(),
	// 		})
	// 	}

	// 	id := primitive.NewObjectID()
	// 	fileName := fmt.Sprintf("idProofs/%v-documents-%s", id.Hex(), formFile.Filename)

	// 	imageURL, err := utils.UploadToS3(fileName, file)
	// 	if err != nil {
	// 		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
	// 			Status:  false,
	// 			Message: "Failed to upload idProofs to S3: " + err.Error(),
	// 		})
	// 	}

	// 	securityGuardData.IdProofs = append(securityGuardData.IdProofs, imageURL)
	// }

	_, err = securityGuardColl.InsertOne(ctx, securityGuardData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
			Status:  false,
			Message: "Failed to insert security guard data into MongoDB: " + err.Error(),
		})
	}

	fitnessRes := securityGuard.AddSecurityGuardResDto{
		Status:  true,
		Message: "Security Guard added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}
