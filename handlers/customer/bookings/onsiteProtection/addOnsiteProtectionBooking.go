package onsiteProtection

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/apigatewaymanagementapi"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary add booking
// @Description add booking
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body onsiteProtection.AddBookingReqDto true "add booking"
// @Produce json
// @Success 200 {object} onsiteProtection.AddBookingResDto
// @Router /customer/bookings/add-onsiteProtection-booking [post]
func AddOnsiteProtectionBooking(c *fiber.Ctx) error {
	var (
		bookingColl   = database.GetCollection("booking")
		data          onsiteProtection.AddBookingReqDto
		bookingEntity entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	customerID, err := primitive.ObjectIDFromHex(data.UserID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	currentCount, err := bookingColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to count documents in service collection: " + err.Error(),
		})
	}

	bookingId := fmt.Sprintf("%06d", currentCount+1)

	var dateTime time.Time
	if data.DateTime != "" {
		dateTime, err = time.Parse(time.DateTime, data.DateTime)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Failed to parse dateTime date: " + err.Error(),
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "dateTime is mandatory",
		})
	}

	var polylines []entity.PolyLine
	for _, polyline := range data.Location.PolyLine {
		polylines = append(polylines, entity.PolyLine{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}

	var otherLocationAddress []entity.OtherLocations
	if data.Location.WillGuardLeaveProperty.OtherLocations != nil {
		for _, location := range *data.Location.WillGuardLeaveProperty.OtherLocations {
			otherLocationAddress = append(otherLocationAddress, entity.OtherLocations{
				Coordinates: []float64{location.Lng, location.Lat},
				Address:     location.Address,
				Type:        "Point",
			})
		}
	}

	var distanceInKm float64
	var distancePrice float64
	if data.Price.DistancePrice.DistanceInKm > 0 && data.Price.DistancePrice.Price > 0 {
		distanceInKm = data.Price.DistancePrice.DistanceInKm
		distancePrice = data.Price.DistancePrice.Price
	}

	var durationInHour int64
	var durationPrice float64
	if data.Price.DurationPrice.DurationInHour > 0 && data.Price.DurationPrice.Price > 0 {
		durationInHour = data.Price.DurationPrice.DurationInHour
		durationPrice = data.Price.DurationPrice.Price
	}

	id := primitive.NewObjectID()
	bookingEntity = entity.BookingEntity{
		Id:         id,
		GuardType:  data.GuardType,
		Type:       "Onsite Protection",
		BookingId:  bookingId,
		Reason:     data.Purpose,
		CustomerId: customerID,
		Price: entity.Price{
			DurationPrice: &entity.DurationPrice{
				DurationInHour: durationInHour,
				Price:          durationPrice,
			},
			DistancePrice: &entity.DistancePrice{
				DistanceInKm: distanceInKm,
				Price:        distancePrice,
			},
			TotalAmount: data.Price.TotalAmount,
		},
		DateTime: dateTime,
		OnSiteLocation: &entity.OnSiteLocation{
			DistanceInKm:   data.Location.DistanceInKm,
			DurationInMint: data.Location.DurationInMint,
			PolyLine:       polylines,
			WillGuardLeaveProperty: entity.WillGuardLeaveProperty{
				Status:         data.Location.WillGuardLeaveProperty.Status,
				OtherLocations: &otherLocationAddress,
			},
			Site: entity.Site{
				Coordinates: []float64{data.Location.Site.SiteLng, data.Location.Site.SiteLat},
				Type:        "Point",
				SiteAddress: data.Location.Site.SiteAddress,
			},
		},
		PaymentStatus: "initiated",
		Status:        "pending",
		OngoingStatus: "ongoing",
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	_, err = bookingColl.InsertOne(ctx, bookingEntity)
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to add route: " + err.Error(),
		})
	}

	connectionID := extractConnectionID("wss://6fywjietz6.execute-api.us-east-1.amazonaws.com/dev/")
	if connectionID == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to extract connection ID from the web socket URL",
		})
	}

	customerCollection := database.GetCollection("customer")
	filter := bson.M{"_id": customerID}
	update := bson.M{"$set": bson.M{"connectionId": connectionID}}

	_, err = customerCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to update customer document: " + err.Error(),
		})
	}

	// err = sendConnectionIDToAPIGateway(connectionID)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
	// 		Status:  false,
	// 		Message: "Failed to send connection ID to API Gateway: " + err.Error(),
	// 	})
	// }

	return c.Status(200).JSON(onsiteProtection.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}

func extractConnectionID(wsURL string) string {
	u, err := url.Parse(wsURL)
	if err != nil {
		fmt.Println("Failed to parse WebSocket URL:", err)
		return ""
	}
	parts := strings.Split(u.Path, "/")
	if len(parts) < 3 {
		fmt.Println("Invalid WebSocket URL format")
		return ""
	}
	return parts[len(parts)-1]
}

func saveConnectionIDToBookingDocument(connectionID string, customerID primitive.ObjectID) error {
	bookingCollection := database.GetCollection("booking")
	filter := bson.M{"customerId": customerID}
	update := bson.M{"$set": bson.M{"connectionId": connectionID}}

	_, err := bookingCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}

func sendConnectionIDToAPIGateway(connectionID string) error {
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String("us-east-1"),
	})
	if err != nil {
		return err
	}

	svc := apigatewaymanagementapi.New(sess)
	input := &apigatewaymanagementapi.PostToConnectionInput{
		ConnectionId: aws.String(connectionID),
		Data:         []byte("Connection ID received successfully"),
	}

	_, err = svc.PostToConnection(input)
	if err != nil {
		return err
	}

	return nil
}
