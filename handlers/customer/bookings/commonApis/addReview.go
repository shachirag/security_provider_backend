package commonApis

import (
	"security_provider_backend/database"
	onsiteProtection "security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"

	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Add Review for guard
// @Description Add Review for guard
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param review body onsiteProtection.ReviewsReqDto true "Review data"
// @Produce json
// @Success 200 {object} onsiteProtection.ReviewsResDto
// @Router /customer/bookings/add-review [post]
func AddGuardReview(c *fiber.Ctx) error {
	var data onsiteProtection.ReviewsReqDto

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.ReviewsResDto{
			Status:  false,
			Message: "Invalid request format",
		})
	}

	id := primitive.NewObjectID()
	review := entity.GuardReviewEntity{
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
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.ReviewsResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	var newAverageRating float64
	var newTotalReviews int32

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		guardReviewColl := database.GetCollection("guardReview")
		var existingReviews entity.GuardReviewEntity
		err1 := guardReviewColl.FindOne(sessCtx, bson.M{"guardId": review.GuardId,
			"customerId": review.CustomerId, "bookingId": data.BookingId}).Decode(&existingReviews)
		if err1 != nil && err1 != mongo.ErrNoDocuments {
			return nil, err1
		}

		if err1 == mongo.ErrNoDocuments {
			if _, err := guardReviewColl.InsertOne(sessCtx, review); err != nil {
				return nil, err
			}
			var newAverageRating float64
			var newTotalReviews int32

			securityGuardColl := database.GetCollection("securityGuard")
			var guard entity.SecurityGuardEntity
			filter := bson.M{"_id": review.GuardId}
			err = securityGuardColl.FindOne(sessCtx, filter).Decode(&guard)
			if err != nil {
				return nil, err
			}

			newTotalReviews = guard.Reviews.TotalReviews + 1
			newAverageRating = ((guard.Reviews.AvgRating * float64(guard.Reviews.TotalReviews)) +
				review.Rating) / float64(newTotalReviews)

			update := bson.M{
				"$set": bson.M{
					"reviews.totalReviews": newTotalReviews,
					"reviews.avgRating":    newAverageRating,
				},
			}

			_, err := securityGuardColl.UpdateOne(
				sessCtx,
				bson.M{"_id": review.GuardId},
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
			_, err := guardReviewColl.UpdateOne(
				sessCtx,
				bson.M{"guardId": review.GuardId, "customerId": review.CustomerId, "bookingId": data.BookingId},
				update,
			)
			if err != nil {
				return nil, err
			}

			securityGuardColl := database.GetCollection("securityGuard")
			var guard entity.SecurityGuardEntity
			err = securityGuardColl.FindOne(sessCtx, bson.M{"_id": review.GuardId}).Decode(&guard)
			if err != nil {
				return nil, err
			}

			newTotalReviews = guard.Reviews.TotalReviews
			newAverageRating = ((guard.Reviews.AvgRating * float64(guard.Reviews.TotalReviews)) - existingReviews.Rating + review.Rating) / float64(newTotalReviews)

			update = bson.M{
				"$set": bson.M{
					"reviews.totalReviews": newTotalReviews,
					"reviews.avgRating":    newAverageRating,
				},
			}
			_, err = securityGuardColl.UpdateOne(
				sessCtx,
				bson.M{"_id": review.GuardId},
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
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.ReviewsResDto{
			Status:  false,
			Message: "Failed to insert review data or update totalReviews" + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(onsiteProtection.ReviewsResDto{
		Status:  true,
		Message: "Review added successfully",
		Data: onsiteProtection.ReviewsRes{
			Id:          id,
			Description: data.Description,
			Rating:      data.Rating,
		},
	})
}
