package securityRideHandler

import (
	"context"
	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/securityRideShare"
	"security_provider_backend/entity"
	stripedetailsHandler "security_provider_backend/handlers/customer/stripeHandler"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"
	"strconv"
	"time"

	"github.com/aidarkhanov/nanoid"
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

	customerID, err := primitive.ObjectIDFromHex(data.UserID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid securityGuard ID",
		})
	}

	var user entity.CustomerEntity
	filter := bson.M{"_id": customerID}
	err = database.GetCollection("customer").FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to get customer",
		})
	}

	bookingId, err := nanoid.Generate(nanoid.DefaultAlphabet, 8)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to generate bookingId",
		})
	}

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

	originLatitude, err := strconv.ParseFloat(data.Locations.PickUp.PickupLat, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid originLongitude format",
		})
	}

	originLongitude, err := strconv.ParseFloat(data.Locations.PickUp.PickupLng, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid originLongitude format",
		})
	}

	destinationLatitude, err := strconv.ParseFloat(data.Locations.Drop.DropLat, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid destinationLatitude format",
		})
	}

	destinationLongitude, err := strconv.ParseFloat(data.Locations.Drop.DropLng, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Invalid destinationLongitude format",
		})
	}

	var polylines []entity.PolyLine
	for _, polyline := range data.Locations.PolyLine {
		polylines = append(polylines, entity.PolyLine{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}

	var distanceInKm float64
	var distancePrice float64
	if data.Price.DistancePrice != nil {
		distanceInKm = data.Price.DistancePrice.DistanceInKm
		distancePrice = data.Price.DistancePrice.Price
	} else {
		data.Price.DistancePrice = nil
	}

	var durationInKm int64
	var durationPrice float64
	if data.Price.DurationPrice != nil {
		durationInKm = data.Price.DurationPrice.DurationInHour
		durationPrice = data.Price.DurationPrice.Price
	} else {
		data.Price.DurationPrice = nil
	}

	otp := utils.Generate4DigitOtp()
	id := primitive.NewObjectID()
	bookingEntity = entity.BookingEntity{
		Id:                 id,
		GuardType:          data.GuardType,
		Type:               "Security Ride Share",
		GuardOverTimePrice: data.GuardOverTimePrice,
		SubType:            &data.SubType,
		BookingId:          bookingId,
		Otp:                otp,
		PaymentStatus:      "initiated",
		CustomerId:         customerID,
		Location: &entity.Locations{
			VehiclesType: data.Locations.VehiclesType,
			DressCode: entity.DressCode{
				Name:  data.Locations.DressCode.Name,
				Image: data.Locations.DressCode.Image,
			},
			PickUp: entity.PickUp{
				Coordinates:   []float64{originLongitude, originLatitude},
				Type:          "Point",
				PickupAddress: data.Locations.PickUp.PickupAddress,
			},
			Drop: entity.Drop{
				Coordinates: []float64{destinationLongitude, destinationLatitude},
				Type:        "Point",
				DropAddress: data.Locations.Drop.DropAddress,
			},
			DistanceInKm:   data.Locations.DistanceInKm,
			DurationInMint: data.Locations.DurationInMint,
			PolyLines: []entity.PolyLines{
				{
					Id:       primitive.NewObjectID(),
					Status:   true,
					PolyLine: polylines,
				},
			},
		},
		Price: entity.Price{
			DurationPrice: &entity.DurationPrice{
				DurationInHour: durationInKm,
				Price:          durationPrice,
			},
			DistancePrice: &entity.DistancePrice{
				DistanceInKm: distanceInKm,
				Price:        distancePrice,
			},
			SubTotal:    data.Price.SubTotal,
			MichTax:     data.Price.MichTax,
			FedTax:      data.Price.FedTax,
			TotalTaxes:  data.Price.TotalTaxes,
			TotalAmount: data.Price.TotalAmount,
		},
		IsDeleted:                            false,
		GuardNearByNotificationSent:          false,
		GuardNearDestinationNotificationSent: false,
		Reason:                               data.Purpose,
		DateTime:                             &dateTime,
		Status:                               "pending",
		OngoingStatus:                        "pending",
		CreatedAt:                            time.Now().UTC(),
		UpdatedAt:                            time.Now().UTC(),
	}

	_, err = bookingColl.InsertOne(ctx, bookingEntity)
	if err != nil {
		return c.Status(500).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to add route: " + err.Error(),
		})
	}

	paymentIntentId, err := stripedetailsHandler.CreatePaymentIntent(bookingId, "Security Ride Share", "", data.Price.TotalAmount, user, "booking")
	if err != nil {
		return c.Status(500).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to create payment intent: " + err.Error(),
		})
	}

	var securityRideShareComission entity.SecurityRideShareCommissionEntity
	err = database.GetCollection("misc").FindOne(ctx, bson.M{"_id": "securityRideShareComission"}).Decode(&securityRideShareComission)
	if err != nil {
		return c.Status(500).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to find securityRideShare Comission: " + err.Error(),
		})
	}

	guardAmount := data.Price.TotalAmount * (securityRideShareComission.GuardCommissionInPercentage / 100)
	updateQuery := bson.M{
		"$set": bson.M{
			"payments.paymentIntentId": paymentIntentId,
			"payments.totalAmount":     data.Price.TotalAmount,
			"payments.guardAmount":     guardAmount,
		},
	}

	_, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": id}, updateQuery)
	if err != nil {
		return c.Status(500).JSON(securityRideShare.AddBookingResDto{
			Status:  false,
			Message: "Failed to update payment intent in booking",
		})
	}

	websocket.SendWebsocketBookingData(id, true, false, false)

	return c.Status(200).JSON(securityRideShare.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}

// func calculatePolyline(originLat, originLong, destLat, destLong float64) ([]entity.PolyLines, error) {
// 	apiKey := os.Getenv("GOOGLE_API_KEY")
// 	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/directions/json?origin=%f,%f&destination=%f,%f&key=%s", originLat, originLong, destLat, destLong, apiKey)

// 	response, err := http.Get(apiURL)
// 	if err != nil {
// 		return []entity.PolyLines{}, fmt.Errorf("Error making HTTP request: %v", err)
// 	}
// 	defer response.Body.Close()

// 	body, err := ioutil.ReadAll(response.Body)
// 	if err != nil {
// 		return []entity.PolyLines{}, fmt.Errorf("Error reading response body: %v", err)
// 	}

// 	var directionsResponse securityRideShare.DirectionsResponse
// 	if err := json.Unmarshal(body, &directionsResponse); err != nil {
// 		return []entity.PolyLines{}, fmt.Errorf("Error unmarshaling response JSON: %v", err)
// 	}

// 	if len(directionsResponse.Routes) == 0 || len(directionsResponse.Routes[0].Legs) == 0 {
// 		return []entity.PolyLines{}, fmt.Errorf("No legs available in the API response")
// 	}

// 	var polyline []entity.PolyLines

// 	for _, step := range directionsResponse.Routes[0].Legs[0].Steps {
// 		for _, polylinePoint := range decodePolyline(step.Polyline.Points) {
// 			polyline = append(polyline, polylinePoint)
// 		}
// 	}

// 	return polyline, nil
// }

// func decodePolyline(encoded string) []entity.PolyLines {
// 	var polyline []entity.PolyLines
// 	index := 0
// 	lat := 0
// 	lng := 0

// 	for index < len(encoded) {
// 		shift := 0
// 		result := 0
// 		for {
// 			b := int(encoded[index]) - 63
// 			index++
// 			result |= (b & 0x1f) << shift
// 			shift += 5
// 			if b < 0x20 {
// 				break
// 			}
// 		}
// 		deltaLat := (result >> 1) ^ -(result & 1)
// 		lat += deltaLat

// 		shift = 0
// 		result = 0
// 		for {
// 			b := int(encoded[index]) - 63
// 			index++
// 			result |= (b & 0x1f) << shift
// 			shift += 5
// 			if b < 0x20 {
// 				break
// 			}
// 		}
// 		deltaLng := (result >> 1) ^ -(result & 1)
// 		lng += deltaLng

// 		polyline = append(polyline, entity.PolyLines{
// 			Lat: float64(lat) / 1e5,
// 			Lng: float64(lng) / 1e5,
// 		})
// 	}

// 	return polyline
// }
