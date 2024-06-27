package customerAuthentication

import (
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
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

// @Summary Update customer
// @Description Update customer
// @Tags customer authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer formData customerAuth.UpdateCustomerReqDto true "Update data of customer"
// @Param newCustomerImage formData file false "customer profile image"
// @Produce json
// @Success 200 {object} customerAuth.UpdateCustomerResDto
// @Router /customer/profile/update-customer-data [put]
func UpdateCustomer(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("customer")
		customer     entity.CustomerEntity
		data         customerAuth.UpdateCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{"_id": middlewareData.Id}
	result := customerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("newCustomerImage")
	var imageURL string
	if err != nil {
		imageURL = data.Image
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("customer/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"name": data.Name,
			"phoneNumber": bson.M{
				"dialCode":    data.DialCode,
				"number":      data.PhoneNumber,
				"countryCode": data.CountryCode,
			},
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to update customer data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "customer not found",
		})
	}

	err = getStreamChatHandler.UpdateStreamUserProfile(customer.Id.Hex(), data.Name, imageURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to update Stream user profile: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UpdateCustomerResDto{
		Status:  true,
		Message: "Customer data updated successfully",
	})
}
