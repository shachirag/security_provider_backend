package securityGuardHandler

import (
	"errors"
	"fmt"
	"mime/multipart"
	"strconv"
	"time"

	"security_provider_backend/database"
	securityGuard "security_provider_backend/dto/admin/securityGuard"
	"security_provider_backend/entity"
	"security_provider_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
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

	qualifications, err := updateQualificationsData(data, form)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "Failed to update qualifications: " + err.Error(),
		})
	}

	idProofsFormFiles := form.File["idProofs"]
	if len(data.OldIdProofs) == 0 && len(idProofsFormFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "At least one ID proof is required",
		})
	}

	newIdProofsURLs := make([]string, 0)
	for _, formFile := range idProofsFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(securityGuard.UpdateSecurityGuardResDto{
				Status:  false,
				Message: "Failed to upload documents to S3: " + err.Error(),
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
			// "dialCode":    data.DialCode,
			// "countryCode": data.CountryCode,
			"number": data.Number,
		},
		"qualifications": qualifications,
		"image":          imageURL,
		"updatedAt":      time.Now().UTC(),
	}

	updateFields["idProofs"] = append(data.OldIdProofs, newIdProofsURLs...)
	update := bson.M{"$set": updateFields}

	filter := bson.M{"_id": objUserID}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		_, err = securityGuardColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("Failed to update security guard data into MongoDB: " + err.Error())
		}

		bookingGuardFilter := bson.M{
			"guardVechileInformation.guards": bson.M{
				"$elemMatch": bson.M{
					"id": objUserID,
				},
			},
			"isDeleted": false,
		}

		bookingGuardUpdate := bson.M{
			"$set": bson.M{
				"guardVechileInformation.guards.$.firstName": data.FirstName,
				"guardVechileInformation.guards.$.lastName":  data.LastName,
				// "guardVechileInformation.guards.$.phoneNumber.dialCode":    data.DialCode,
				"guardVechileInformation.guards.$.phoneNumber.number": data.Number,
				// "guardVechileInformation.guards.$.phoneNumber.countryCode": data.CountryCode,
				"guardVechileInformation.guards.$.image": imageURL,
			},
		}

		_, err = database.GetCollection("booking").UpdateMany(sessCtx, bookingGuardFilter, bookingGuardUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, errors.New("Failed to update booking data into MongoDB: " + err.Error())
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityGuard.UpdateSecurityGuardResDto{
			Status:  false,
			Message: "Failed to insert review data or update totalReviews" + err.Error(),
		})
	}

	fitnessRes := securityGuard.UpdateSecurityGuardResDto{
		Status:  true,
		Message: "Security Guard updated successfully",
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}

func updateQualificationsData(data securityGuard.UpdateSecurityGuardReqDto, form *multipart.Form) ([]entity.Qualifications, error) {
	if len(data.QualificationName) == 0 {
		return nil, errors.New("No qualification names provided")
	}

	qualifications := make([]entity.Qualifications, len(data.QualificationName))

	for addQualificationIndex := 0; addQualificationIndex < len(data.QualificationName); addQualificationIndex++ {

		formFiles := form.File["qualifications#"+strconv.Itoa(addQualificationIndex)]
		formFileValues := form.Value["oldQualificationsUrl#"+strconv.Itoa(addQualificationIndex)]

		var addContentObj entity.Qualifications

		if formFiles != nil && len(formFiles) > 0 {
			formFile := formFiles[0]
			file, err := formFile.Open()
			if err != nil {
				return nil, err
			}

			id := primitive.NewObjectID()
			fileName := fmt.Sprintf("qualifications/%v-documents-%s", id.Hex(), formFile.Filename)

			imageURL, err := utils.UploadToS3(fileName, file)
			if err != nil {
				return nil, err
			}

			addContentObj = entity.Qualifications{
				Document: imageURL,
				Name:     data.QualificationName[addQualificationIndex],
			}
		} else if formFileValues != nil && len(formFileValues) > 0 {
			addContentObj = entity.Qualifications{
				Name:     data.QualificationName[addQualificationIndex],
				Document: formFileValues[0],
			}
		} else {
			addContentObj = entity.Qualifications{
				Name: data.QualificationName[addQualificationIndex],
			}
		}

		qualifications[addQualificationIndex] = addContentObj
	}

	return qualifications, nil
}
