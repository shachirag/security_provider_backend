package customerAuthentication

import (
	"security_provider_backend/database"
	customerAuth "security_provider_backend/dto/customer/customerAuth"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary logout customer
// @Description logout customer
// @Tags customer authorization
// @Accept json
// @Param id query string true "customer ID"
// @Produce json
// @Success 200 {object} customerAuth.LogoutCustomerResDto
// @Router /customer/logout [put]
func LogoutCustomer(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("customer")
	)

	userId := c.Query("id", "")

	userObjId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LogoutCustomerResDto{
			Status:  false,
			Message: "Failed to convert objectId: " + err.Error(),
		})
	}

	filter := bson.M{"_id": userObjId}

	update := bson.M{
		"$set": bson.M{
			"deviceInfo.token": "",
			"deviceInfo.type":  "",
			"updatedAt":        time.Now().UTC(),
		},
	}

	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LogoutCustomerResDto{
			Status:  false,
			Message: "Failed to update customer data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(customerAuth.LogoutCustomerResDto{
			Status:  false,
			Message: "Customer not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.LogoutCustomerResDto{
		Status:  true,
		Message: "Logout Successfully",
	})
}
