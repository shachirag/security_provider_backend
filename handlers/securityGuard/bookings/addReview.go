package guardBookingHandler

import (
	"security_provider_backend/database"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
	"security_provider_backend/entity"

	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Add Review for customer
// @Description Add Review for customer
// @Tags guard bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param review body guardBookings.ReviewsReqDto true "Review data"
// @Produce json
// @Success 200 {object} guardBookings.ReviewsResDto
// @Router /guard/bookings/add-review [post]
func AddCustomerReview(c *fiber.Ctx) error {
	var data guardBookings.ReviewsReqDto

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(guardBookings.ReviewsResDto{
			Status:  false,
			Message: "Invalid request format",
		})
	}

	id := primitive.NewObjectID()
	review := entity.CustomerReviewEntity{
		Id:          id,
		CustomerId:  data.CustomerId,
		Description: data.Description,
		GuardId:     data.GuardId,
		Rating:      data.Rating,
		BookingId:   data.BookingId,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.ReviewsResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	var newAverageRating float64
	var newTotalReviews int32

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		customeReviewColl := database.GetCollection("customerReview")
		var existingReviews entity.CustomerReviewEntity
		err1 := customeReviewColl.FindOne(sessCtx, bson.M{
			"customerId": review.CustomerId,
			"guardId":    review.GuardId,
			"bookingId":  review.BookingId,
		}).Decode(&existingReviews)
		if err1 != nil && err1 != mongo.ErrNoDocuments {
			return nil, err1
		}

		if err1 == mongo.ErrNoDocuments {
			if _, err := customeReviewColl.InsertOne(sessCtx, review); err != nil {
				return nil, err
			}
			var newAverageRating float64
			var newTotalReviews int32

			customerColl := database.GetCollection("customer")
			var customer entity.CustomerEntity
			filter := bson.M{"_id": review.CustomerId}
			err = customerColl.FindOne(sessCtx, filter).Decode(&customer)
			if err != nil {
				return nil, err
			}

			newTotalReviews = customer.Reviews.TotalReviews + 1
			newAverageRating = ((customer.Reviews.AvgRating * float64(customer.Reviews.TotalReviews)) +
				review.Rating) / float64(newTotalReviews)

			update := bson.M{
				"$set": bson.M{
					"reviews.totalReviews": newTotalReviews,
					"reviews.avgRating":    newAverageRating,
				},
			}

			_, err := customerColl.UpdateOne(
				sessCtx,
				bson.M{"_id": review.CustomerId},
				update,
			)
			if err != nil {
				return nil, err
			}
		} else {
			update := bson.M{
				"$set": bson.M{
					"description": review.Description,
					"rating":      review.Rating,
					"updatedAt":   time.Now().UTC(),
				},
			}
			_, err := customeReviewColl.UpdateOne(sessCtx, bson.M{
				"customerId": review.CustomerId,
				"guardId":    review.GuardId,
				"bookingId":  review.BookingId,
			}, update)
			if err != nil {
				return nil, err
			}

			customerColl := database.GetCollection("customer")
			var customer entity.CustomerEntity
			err = customerColl.FindOne(sessCtx, bson.M{"_id": review.CustomerId}).Decode(&customer)
			if err != nil {
				return nil, err
			}

			newTotalReviews = customer.Reviews.TotalReviews
			newAverageRating = ((customer.Reviews.AvgRating * float64(customer.Reviews.TotalReviews)) - existingReviews.Rating + review.Rating) / float64(newTotalReviews)

			update = bson.M{
				"$set": bson.M{
					"reviews.totalReviews": newTotalReviews,
					"reviews.avgRating":    newAverageRating,
				},
			}
			_, err = customerColl.UpdateOne(
				sessCtx,
				bson.M{"_id": review.CustomerId},
				update,
			)
			if err != nil {
				return nil, err
			}
		}
		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(guardBookings.ReviewsResDto{
			Status:  false,
			Message: "Failed to insert review data or update totalReviews" + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(guardBookings.ReviewsResDto{
		Status:  true,
		Message: "Review added successfully",
		Data: guardBookings.ReviewsRes{
			Id:          id,
			Description: data.Description,
			Rating:      data.Rating,
		},
	})
}
