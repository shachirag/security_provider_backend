package securityGuardHandler

import (
	"fmt"
	"strconv"
	"time"

	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary update SecurityGuard
// @Tags admin securityGuard
// @Description update SecurityGuard
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param provider formData securityGuard.UpdateSecurityGuardReqDto true "add fitnessCenter"
// @Param id path string true "security guard ID"
// @Param securityGuardImage formData file false "securityGuardImage"
// @Param idProofs formData []file false "idProofs"
// @Param qualifications formData []file false "qualifications"
// @Produce json
// @Success 200 {object} securityGuard.UpdateSecurityGuardResDto
// @Router /admin/securityGuard/update-security-guard/{id} [put]
func UpdateSecurityGuard(c *fiber.Ctx) error {
	var (
		securityGuardColl = database.GetCollection("securityGuard")
		data              securityGuard.UpdateSecurityGuardReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	securityGuardID := c.Params("id")

	objUserID, err := primitive.ObjectIDFromHex(securityGuardID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "Invalid objUser ID format",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("securityGuardImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldSecurityGuardImage
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("securityGuard/%v-profilepic.jpg", id.Hex())

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	qualifications := make([]entity.Qualifications, 0)

	for addQualificationIndex := 0; addQualificationIndex < len(data.OldQualificationName); addQualificationIndex++ {
		formFiles := form.File["qualifications#"+strconv.Itoa(addQualificationIndex)]
		formFileValues := form.Value["oldQualifications#"+strconv.Itoa(addQualificationIndex)]
		if formFiles != nil && len(formFiles) > 0 {
			formFile := formFiles[0]
			file, err := formFile.Open()
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(securityGuard.AddSecurityGuardResDto{
					Status:  false,
					Message: "Failed to upload qualification image to S3: " + err.Error(),
				})
			}

			id := primitive.NewObjectID()
			fileName := fmt.Sprintf("qualifications/%v-documents-%s", id.Hex(), formFile.Filename)

			imageURL, err := utils.UploadToS3(fileName, file)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.AddSecurityGuardResDto{
					Status:  false,
					Message: "Failed to upload content image to S3: " + err.Error(),
				})
			}
			addQualificationObj := entity.Qualifications{
				Document: imageURL,
				Name:     data.OldQualificationName[addQualificationIndex],
			}
			qualifications = append(qualifications, addQualificationObj)

		} else if formFileValues != nil && len(formFileValues) > 0 {
			addContentObj := entity.Qualifications{
				Name:     data.OldQualificationName[addQualificationIndex],
				Document: formFileValues[0],
			}
			qualifications = append(qualifications, addContentObj)
		} else {
			addContentObj := entity.Qualifications{
				Name: data.OldQualificationName[addQualificationIndex],
			}
			qualifications = append(qualifications, addContentObj)
		}
	}

	idProofsFormFiles := form.File["idProofs"]

	newIdProofsURLs := make([]string, 0)
	for _, formFile := range idProofsFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(securityGuard.UpdateSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload qualifications to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("newIdProofs/%v-documents-%s.jpg", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload newIdProofs to S3: " + err.Error(),
			})
		}

		newIdProofsURLs = append(newIdProofsURLs, imageURL)
	}

	updateFields := bson.M{
		"firstName": data.FirstName,
		"lastName":  data.LastName,
		"address":   data.Address,
		"phoneNumber": bson.M{
			"dialCode":    data.DialCode,
			"countryCode": data.CountryCode,
			"number":      data.Number,
		},
		"qualifications": qualifications,
		"image":          imageURL,
		"updatedAt":      time.Now().UTC(),
	}

	updateFields["idProofs"] = append(data.OldIdProofs, newIdProofsURLs...)
	update := bson.M{"$set": updateFields}

	filter := bson.M{"_id": objUserID}

	_, err = securityGuardColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "Failed to update security guard data into MongoDB: " + err.Error(),
		})
	}

	fitnessRes := securityGuard.UpdateSecurityGuardResDto{
		Status:  true,
		Message: "Security Guard updated successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}

// formFiles := form.File["qualifications"]
// if len(formFiles) == 0 {
// 	return c.Status(fiber.StatusBadRequest).JSON(securityGuard.UpdateSecurityGuardResDto{
// 		Status:  false,
// 		Message: "No qualifications uploaded",
// 	})
// }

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
