package customerAuthentication

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/customerAuth"
	customerMiddleware "security_provider_backend/dto/customer/middleware"

	"security_provider_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch customer By ID
// @Description Fetch customer By ID
// @Tags customer authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customer/profile/get-customer-data [get]
func FetchCustomerById(c *fiber.Ctx) error {

	var customer entity.CustomerEntity

	customerData := customerMiddleware.GetCustomerMiddlewareData(c)

	customerColl := database.GetCollection("customer")

	err := customerColl.FindOne(ctx, bson.M{"_id": customerData.CustomerId}).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
	}

	customerRes := customerAuth.CustomerResDto{
		Id:    customer.Id,
		Name:  customer.Name,
		Email: customer.Email,
		Image: customer.Image,
		PhoneNumber: customerAuth.PhoneNumber{
			DialCode:    customer.PhoneNumber.DialCode,
			CountryCode: customer.PhoneNumber.CountryCode,
			Number:      customer.PhoneNumber.Number,
		},
		CreatedAt:   customer.CreatedAt,
		UpdatedAt:   customer.UpdatedAt,
		HasPassword: hasPassword,
		AppleId:     customer.AppleId,
		GoogleId:    customer.GoogleId,
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "customer data retrieved successfully",
		Customer: &customerRes,
	})
}
