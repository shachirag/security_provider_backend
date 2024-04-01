package securityRideHandler

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/securityRideShare"
	"security_provider_backend/entity"
	"strconv"
	"time"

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
// @Param customer body securityRideShare.AddBookingReqDto true "add booking"
// @Produce json
// @Success 200 {object} securityRideShare.AddBookingResDto
// @Router /customer/bookings/add-securityRide-booking [post]
func AddSecurityRideBooking(c *fiber.Ctx) error {
	var (
		bookingColl   = database.GetCollection("booking")
		data          securityRideShare.AddBookingReqDto
		bookingEntity entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	securityGuardID, err := primitive.ObjectIDFromHex(data.GuardId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	customerID, err := primitive.ObjectIDFromHex(data.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	currentCount, err := bookingColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to count documents in service collection: " + err.Error(),
		})
	}

	bookingId := fmt.Sprintf("%06d", currentCount+1)

	var dateTime time.Time
	if data.DateTime != "" {
		dateTime, err = time.Parse(time.DateTime, data.DateTime)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.AddBookingResDto{
				Status:  false,
				Message: "Failed to parse dateTime date: " + err.Error(),
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "dateTime is mandatory",
		})
	}

	var hour int64
	var price float64
	if data.HowMuchTime != nil {
		hour = data.HowMuchTime.Hour
		price = data.HowMuchTime.Price
	}

	originLatitude, err := strconv.ParseFloat(data.OriginLat, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid originLongitude format",
		})
	}

	originLongitude, err := strconv.ParseFloat(data.OriginLng, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid originLatitude format",
		})
	}

	destinationLatitude, err := strconv.ParseFloat(data.DestinationLat, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid originLongitude format",
		})
	}

	destinationLongitude, err := strconv.ParseFloat(data.DestinationLng, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid originLatitude format",
		})
	}

	id := primitive.NewObjectID()
	bookingEntity = entity.BookingEntity{
		Id:        id,
		GuardType: data.GuardType,
		Type:      data.Type,
		SubType:   &data.SubType,
		BookingId: bookingId,
		HowMuchTime: &entity.HowMuchTime{
			Hour:  hour,
			Price: price,
		},
		PaymentStatus: "initiated",
		CustomerId:    customerID,
		Location: &entity.Location{
			PickUpPoint: entity.LocationPoint{
				Coordinates: []float64{originLongitude, originLatitude},
				Add:         data.PickupAddress,
				Type:        "Point",
			},
			DestinationPoint: entity.LocationPoint{
				Coordinates: []float64{destinationLongitude, destinationLatitude},
				Add:         data.DestintionAddress,
				Type:        "Point",
			},
		},
		Price: entity.Price{
			TotalAmount: data.TotalAmount,
		},
		Reason:   data.Purpose,
		DateTime: dateTime,
		GuardVechileInformation: entity.GuardVechileInformation{
			GuardId: securityGuardID,
		},
		Status:    "pending",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	originLat := originLatitude
	originLong := originLongitude
	destLat := destinationLatitude
	destLong := destinationLongitude

	polyline, err := calculatePolyline(originLat, originLong, destLat, destLong)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "error calculating polylines",
		})
	}

	if polyline == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "error polylines nil",
		})
	}

	bookingEntity.PolyLines = &polyline

	_, err = bookingColl.InsertOne(ctx, bookingEntity)
	if err != nil {
		return c.Status(500).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to add route: " + err.Error(),
		})
	}

	return c.Status(200).JSON(securityRideShare.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}

func calculatePolyline(originLat, originLong, destLat, destLong float64) ([]entity.PolyLines, error) {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/directions/json?origin=%f,%f&destination=%f,%f&key=%s", originLat, originLong, destLat, destLong, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return []entity.PolyLines{}, fmt.Errorf("Error making HTTP request: %v", err)
	}
	defer response.Body.Close()

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return []entity.PolyLines{}, fmt.Errorf("Error reading response body: %v", err)
	}

	var directionsResponse securityRideShare.DirectionsResponse
	if err := json.Unmarshal(body, &directionsResponse); err != nil {
		return []entity.PolyLines{}, fmt.Errorf("Error unmarshaling response JSON: %v", err)
	}

	if len(directionsResponse.Routes) == 0 || len(directionsResponse.Routes[0].Legs) == 0 {
		return []entity.PolyLines{}, fmt.Errorf("No legs available in the API response")
	}

	var polyline []entity.PolyLines

	for _, step := range directionsResponse.Routes[0].Legs[0].Steps {
		for _, polylinePoint := range decodePolyline(step.Polyline.Points) {
			polyline = append(polyline, polylinePoint)
		}
	}

	return polyline, nil
}

func decodePolyline(encoded string) []entity.PolyLines {
	var polyline []entity.PolyLines
	index := 0
	lat := 0
	lng := 0

	for index < len(encoded) {
		shift := 0
		result := 0
		for {
			b := int(encoded[index]) - 63
			index++
			result |= (b & 0x1f) << shift
			shift += 5
			if b < 0x20 {
				break
			}
		}
		deltaLat := (result >> 1) ^ -(result & 1)
		lat += deltaLat

		shift = 0
		result = 0
		for {
			b := int(encoded[index]) - 63
			index++
			result |= (b & 0x1f) << shift
			shift += 5
			if b < 0x20 {
				break
			}
		}
		deltaLng := (result >> 1) ^ -(result & 1)
		lng += deltaLng

		polyline = append(polyline, entity.PolyLines{
			Lat: float64(lat) / 1e5,
			Lng: float64(lng) / 1e5,
		})
	}

	return polyline
}
