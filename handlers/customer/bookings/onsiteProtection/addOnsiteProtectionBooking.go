package onsiteProtection

import (
	"context"
	"fmt"
	"time"

	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	"security_provider_backend/entity"
	stripedetailsHandler "security_provider_backend/handlers/customer/stripeHandler"
	"security_provider_backend/utils"
	"security_provider_backend/utils/websocket"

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

	var user entity.CustomerEntity
	filter := bson.M{"_id": customerID}
	err = database.GetCollection("customer").FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to get customer",
		})
	}

	bookingId, err := nanoid.Generate(nanoid.DefaultAlphabet, 8)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to generate bookingId",
		})
	}

	var dateTime time.Time
	if data.Location.IsMulitpleDays.DateTime != nil {
		dateTime, err = time.Parse(time.DateTime, *data.Location.IsMulitpleDays.DateTime)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Failed to parse dateTime date: " + err.Error(),
			})
		}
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

	var fromDate time.Time
	if data.Location.IsMulitpleDays.FromDate != nil {
		fromDate, err = time.Parse(time.DateTime, *data.Location.IsMulitpleDays.FromDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Failed to parse FromDate date: " + err.Error(),
			})
		}
	}

	var toDate time.Time
	if data.Location.IsMulitpleDays.ToDate != nil {
		toDate, err = time.Parse(time.DateTime, *data.Location.IsMulitpleDays.ToDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: "Failed to parse toDate date: " + err.Error(),
			})
		}
	}

	var distanceInKm float64
	var distancePrice float64

	if data.Price.DistancePrice != nil {
		distanceInKm = data.Price.DistancePrice.DistanceInKm
		distancePrice = data.Price.DistancePrice.Price
	} else {
		data.Price.DistancePrice = nil
	}

	var durationInHour int64
	var durationPrice float64
	if data.Price.DurationPrice != nil {
		durationInHour = data.Price.DurationPrice.DurationInHour
		durationPrice = data.Price.DurationPrice.Price
	} else {
		data.Price.DurationPrice = nil
	}

	var arrivalTime *time.Time
	if data.Location.IsMulitpleDays.ArrivalTime != nil {
		parsedArrivalTime, err := time.Parse(time.TimeOnly, *data.Location.IsMulitpleDays.ArrivalTime)
		if err != nil {
			return c.Status(400).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid arrivalTime format: %v", err),
			})
		}
		arrivalTime = &parsedArrivalTime
	}

	var arrivalTimeForEachDay *time.Time
	if data.Location.IsMulitpleDays.ArrivalTimeForEachDay != nil {
		parsedArrivalTimeForEachDay, err := time.Parse(time.TimeOnly, *data.Location.IsMulitpleDays.ArrivalTimeForEachDay)
		if err != nil {
			return c.Status(400).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid arrivalTimeForEachDay format: %v", err),
			})
		}
		arrivalTimeForEachDay = &parsedArrivalTimeForEachDay
	}

	var endTimeForEachDay *time.Time
	if data.Location.IsMulitpleDays.EndTimeForEachDay != nil {
		parsedEndTimeForEachDay, err := time.Parse(time.TimeOnly, *data.Location.IsMulitpleDays.EndTimeForEachDay)
		if err != nil {
			return c.Status(400).JSON(onsiteProtection.AddBookingResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid EndTimeForEachDay format: %v", err),
			})
		}
		endTimeForEachDay = &parsedEndTimeForEachDay
	}

	otp := utils.Generate4DigitOtp()
	var businessAddress *entity.BusinessInformation
	if data.Location.BusinessInformation != nil {
		businessAddress = &entity.BusinessInformation{
			Name:  data.Location.BusinessInformation.Name,
			Email: data.Location.BusinessInformation.Email,
			Business: entity.BusinessBookingEntity{
				Name: data.Location.BusinessInformation.Business.Name,
				// Price: data.Location.BusinessInformation.Business.Price,
			},
			ContactInformation: entity.ContactInformation{
				FirstName: data.Location.BusinessInformation.ContactInformation.FirstName,
				LastName:  data.Location.BusinessInformation.ContactInformation.LastName,
				Email:     data.Location.BusinessInformation.ContactInformation.Email,
				PhoneNumber: entity.PhoneNumber{
					DialCode:    data.Location.BusinessInformation.ContactInformation.PhoneNumber.DialCode,
					Number:      data.Location.BusinessInformation.ContactInformation.PhoneNumber.Number,
					CountryCode: data.Location.BusinessInformation.ContactInformation.PhoneNumber.CountryCode,
				},
			},
		}
	} else {
		data.Location.BusinessInformation = nil
	}

	var customerAddress *entity.CustomerInformation
	if data.Location.CustomerInformation != nil {
		customerAddress = &entity.CustomerInformation{
			FirstName:     data.Location.CustomerInformation.FirstName,
			LastName:      data.Location.CustomerInformation.LastName,
			Email:         data.Location.CustomerInformation.Email,
			StreetAddress: data.Location.CustomerInformation.StreetAddress,
			PhoneNumber: entity.PhoneNumber{
				DialCode:    data.Location.CustomerInformation.PhoneNumber.DialCode,
				Number:      data.Location.CustomerInformation.PhoneNumber.Number,
				CountryCode: data.Location.CustomerInformation.PhoneNumber.CountryCode,
			},
			SecondaryPhoneNumber: entity.PhoneNumber{
				DialCode:    data.Location.CustomerInformation.SecondaryPhoneNumber.DialCode,
				Number:      data.Location.CustomerInformation.SecondaryPhoneNumber.Number,
				CountryCode: data.Location.CustomerInformation.SecondaryPhoneNumber.CountryCode,
			},
		}
	} else {
		data.Location.CustomerInformation = nil
	}

	var bookingEntities []entity.BookingEntity
	if data.Location.IsMulitpleDays.Status {
		for day := fromDate; !day.After(toDate); day = day.Add(24 * time.Hour) {
			bookingIdWithSuffix := fmt.Sprintf("%s-%d", bookingId, int(day.Sub(fromDate).Hours()/24)+1)

			bookingEntity = entity.BookingEntity{
				Id:                 primitive.NewObjectID(),
				GuardType:          data.GuardType,
				Type:               "Onsite Protection",
				BookingId:          bookingId,
				GuardOverTimePrice: data.GuardOverTimePrice,
				BookingGroupId:     &bookingIdWithSuffix,
				Reason:             data.Purpose,
				CustomerId:         customerID,
				Otp:                otp,
				DateTime:           &dateTime,
				Price: entity.Price{
					DurationPrice: &entity.DurationPrice{
						DurationInHour: durationInHour,
						Price:          durationPrice,
					},
					DistancePrice: &entity.DistancePrice{
						DistanceInKm: distanceInKm,
						Price:        distancePrice,
					},
					PatrolServicePrice: data.Price.PatrolServicePrice,
					SubTotal:           data.Price.SubTotal,
					MichTax:            data.Price.MichTax,
					FedTax:             data.Price.FedTax,
					TotalTaxes:         data.Price.TotalTaxes,
					TotalAmount:        data.Price.TotalAmount,
				},
				OnSiteLocation: &entity.OnSiteLocation{
					DressCode: entity.DressCode{
						Image: data.Location.DressCode.Image,
						Name:  data.Location.DressCode.Name,
					},
					NoOfVehicles:                 data.Location.NoOfVehicles,
					NoOfSUVs:                     data.Location.NoOfSUVs,
					NoOfLuvs:                     data.Location.NoOfLuvs,
					NoOfGuards:                   data.Location.NoOfGuards,
					VehiclesType:                 data.Location.VehicleType,
					BusinessInformation:          businessAddress,
					CustomerInformation:          customerAddress,
					GuardsRoleAndResponsiblities: data.Location.GuardsRoleAndResponsiblities,
					NeededHours:                  data.Location.NeededHours,
					WillNeedPatrolServices:       data.Location.WillNeedPatrolServices,
					BookingNewType:               data.Location.BookingNewType,
					IsMulitpleDays: entity.IsMulitpleDays{
						Status:                data.Location.IsMulitpleDays.Status,
						ArrivalTime:           arrivalTime,
						ArrivalTimeForEachDay: arrivalTimeForEachDay,
						EndTimeForEachDay:     endTimeForEachDay,
						FromDate:              &fromDate,
						ToDate:                &toDate,
					},
					PolyLines: []entity.PolyLines{
						{
							Id:       primitive.NewObjectID(),
							Status:   true,
							PolyLine: polylines,
						},
					},
					WillGuardLeaveProperty: entity.WillGuardLeaveProperty{
						Status:         data.Location.WillGuardLeaveProperty.Status,
						OtherLocations: &otherLocationAddress,
					},
					Notes:      data.Location.Notes,
					IsGateCode: data.Location.IsGateCode,
					Site: entity.Site{
						Coordinates: []float64{data.Location.Site.SiteLng, data.Location.Site.SiteLat},
						Type:        "Point",
						SiteAddress: data.Location.Site.SiteAddress,
					},
					DistanceInKm:   data.Location.DistanceInKm,
					DurationInMint: data.Location.DurationInMint,
				},
				IsDeleted:                            false,
				PaymentStatus:                        "initiated",
				Status:                               "pending",
				OngoingStatus:                        "pending",
				GuardNearByNotificationSent:          false,
				GuardNearDestinationNotificationSent: false,
				CreatedAt:                            time.Now().UTC(),
				UpdatedAt:                            time.Now().UTC(),
			}
			bookingEntities = append(bookingEntities, bookingEntity)
		}
	} else {
		bookingEntity = entity.BookingEntity{
			Id:                 primitive.NewObjectID(),
			GuardType:          data.GuardType,
			Type:               "Onsite Protection",
			BookingId:          bookingId,
			Reason:             data.Purpose,
			CustomerId:         customerID,
			GuardOverTimePrice: data.GuardOverTimePrice,
			Otp:                otp,
			DateTime:           &dateTime,
			Price: entity.Price{
				DurationPrice: &entity.DurationPrice{
					DurationInHour: durationInHour,
					Price:          durationPrice,
				},
				DistancePrice: &entity.DistancePrice{
					DistanceInKm: distanceInKm,
					Price:        distancePrice,
				},
				PatrolServicePrice: data.Price.PatrolServicePrice,
				SubTotal:           data.Price.SubTotal,
				MichTax:            data.Price.MichTax,
				FedTax:             data.Price.FedTax,
				TotalTaxes:         data.Price.TotalTaxes,
				TotalAmount:        data.Price.TotalAmount,
			},
			OnSiteLocation: &entity.OnSiteLocation{
				DressCode: entity.DressCode{
					Image: data.Location.DressCode.Image,
					Name:  data.Location.DressCode.Name,
				},
				Notes:                        data.Location.Notes,
				NoOfVehicles:                 data.Location.NoOfVehicles,
				NoOfSUVs:                     data.Location.NoOfSUVs,
				NoOfLuvs:                     data.Location.NoOfLuvs,
				NoOfGuards:                   data.Location.NoOfGuards,
				VehiclesType:                 data.Location.VehicleType,
				BusinessInformation:          businessAddress,
				CustomerInformation:          customerAddress,
				IsGateCode:                   data.Location.IsGateCode,
				BookingNewType:               data.Location.BookingNewType,
				GuardsRoleAndResponsiblities: data.Location.GuardsRoleAndResponsiblities,
				NeededHours:                  data.Location.NeededHours,
				WillNeedPatrolServices:       data.Location.WillNeedPatrolServices,
				IsMulitpleDays: entity.IsMulitpleDays{
					Status:                data.Location.IsMulitpleDays.Status,
					ArrivalTime:           arrivalTime,
					ArrivalTimeForEachDay: arrivalTimeForEachDay,
					EndTimeForEachDay:     endTimeForEachDay,
					FromDate:              &fromDate,
					ToDate:                &toDate,
				},
				PolyLines: []entity.PolyLines{
					{
						Id:       primitive.NewObjectID(),
						Status:   true,
						PolyLine: polylines,
					},
				},
				WillGuardLeaveProperty: entity.WillGuardLeaveProperty{
					Status:         data.Location.WillGuardLeaveProperty.Status,
					OtherLocations: &otherLocationAddress,
				},
				Site: entity.Site{
					Coordinates: []float64{data.Location.Site.SiteLng, data.Location.Site.SiteLat},
					Type:        "Point",
					SiteAddress: data.Location.Site.SiteAddress,
				},
				DistanceInKm:   data.Location.DistanceInKm,
				DurationInMint: data.Location.DurationInMint,
			},
			IsDeleted:                   false,
			PaymentStatus:               "initiated",
			Status:                      "pending",
			OngoingStatus:               "pending",
			GuardNearByNotificationSent: false,
			CreatedAt:                   time.Now().UTC(),
			UpdatedAt:                   time.Now().UTC(),
		}
		bookingEntities = append(bookingEntities, bookingEntity)
	}

	var bookings []any
	for _, booking := range bookingEntities {
		bookings = append(bookings, booking)
	}

	result, err := bookingColl.InsertMany(ctx, bookings)
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to add bookings: " + err.Error(),
		})
	}

	paymentIntentId, err := stripedetailsHandler.CreatePaymentIntent(bookingId, "Onsite Protection", "", data.Price.TotalAmount, user, "booking")
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to create payment intent: " + err.Error(),
		})
	}

	var insertedIDs []primitive.ObjectID
	for _, id := range result.InsertedIDs {
		if objID, ok := id.(primitive.ObjectID); ok {
			insertedIDs = append(insertedIDs, objID)
		}
	}

	updateQuery := bson.M{
		"$set": bson.M{"payments.paymentIntentId": paymentIntentId},
	}

	_, err = bookingColl.UpdateMany(ctx, bson.M{"_id": bson.M{"$in": insertedIDs}}, updateQuery)
	if err != nil {
		return c.Status(500).JSON(onsiteProtection.AddBookingResDto{
			Status:  false,
			Message: "Failed to update payment ID in bookings: " + err.Error(),
		})
	}

	for i, booking := range bookingEntities {
		if i == 0 {
			websocket.SendWebsocketBookingData(booking.Id, true, false, false)
		}
	}

	return c.Status(200).JSON(onsiteProtection.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}
