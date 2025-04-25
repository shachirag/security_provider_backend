package entourage

import (
	"context"
	"fmt"
	"time"

	"security_provider_backend/database"
	"security_provider_backend/dto/customer/bookings/entourage"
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

// @Summary add entourage booking
// @Description add entourage booking
// @Tags customer booking
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body entourage.AddBookingReqDto true "add entourage booking"
// @Produce json
// @Success 200 {object} entourage.AddBookingResDto
// @Router /customer/bookings/add-entourage-booking [post]
func AddEntourageBooking(c *fiber.Ctx) error {
	var (
		bookingColl   = database.GetCollection("booking")
		data          entourage.AddBookingReqDto
		bookingEntity entity.BookingEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	customerID, err := primitive.ObjectIDFromHex(data.UserID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	var user entity.CustomerEntity
	filter := bson.M{"_id": customerID}
	err = database.GetCollection("customer").FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to get customer",
		})
	}

	bookingId, err := nanoid.Generate(nanoid.DefaultAlphabet, 8)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to generate bookingId",
		})
	}

	var dateTime time.Time
	dateTime, err = time.Parse(time.DateTime, data.DateTime)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to parse dateTime date: " + err.Error(),
		})
	}

	var polylines []entity.PolyLine
	for _, polyline := range data.Entourage.PolyLine {
		polylines = append(polylines, entity.PolyLine{
			Lat: polyline.Lat,
			Lng: polyline.Lng,
		})
	}

	var moreLocations []entity.MoreLocations
	for _, location := range data.Entourage.MoreLocations {
		moreLocations = append(moreLocations, entity.MoreLocations{
			Coordinates:       []float64{location.Lng, location.Lat},
			Address:           location.Address,
			Type:              "Point",
			StayTimeInMinutes: location.StayTimeInMinutes,
		})
	}

	var needCompanyVehicle bool
	var vehicleNamePackage *string
	var additionalCharges *float64
	if data.Price.Package != nil {
		needCompanyVehicle = data.Price.Package.CompanyVehicle.NeedCompanyVehicle
		vehicleNamePackage = data.Price.Package.CompanyVehicle.VehicleName
		additionalCharges = data.Price.Package.CompanyVehicle.AddionalCharges
	}

	var packageDetails *entity.Package
	var nonPackageDetails *entity.NonPackage

	if data.Price.Package != nil {
		packageDetails = &entity.Package{
			Id:               data.Price.Package.Id,
			Name:             data.Price.Package.Name,
			AllotedTimeInHrs: data.Price.Package.AllotedTimeInHrs,
			GuardsAssigned:   data.Price.Package.NoOfGuards,
			PackageCharge:    data.Price.Package.PackageCharge,
		}
		nonPackageDetails = nil
	} else if data.Price.NonPackage != nil {
		packageDetails = nil
		nonPackageDetails = &entity.NonPackage{
			NoOfVehicles:     data.Price.NonPackage.NoOfVehicles,
			NoOfSUVs:         data.Price.NonPackage.NoOfSUVs,
			NoOfLuvs:         data.Price.NonPackage.NoOfLuvs,
			NoOfGuards:       data.Price.NonPackage.NoOfGuards,
			VehiclesType:     data.Price.NonPackage.VehicleType,
			AllotedTimeInHrs: data.Price.NonPackage.AllotedTimeInHrs,
		}
	}

	var businessAddress *entity.BusinessInformationEntourage
	if data.Entourage.BusinesssInformation != nil {
		businessAddress = &entity.BusinessInformationEntourage{
			Name:  data.Entourage.BusinesssInformation.Name,
			Email: data.Entourage.BusinesssInformation.Email,
			Business: entity.BusinessBookingEntity{
				Name: data.Entourage.BusinesssInformation.Business.Name,
				// Price: data.Location.BusinessInformation.Business.Price,
			},
			ContactInformation: entity.ContactInformation{
				FirstName: data.Entourage.BusinesssInformation.ContactInformation.FirstName,
				LastName:  data.Entourage.BusinesssInformation.ContactInformation.LastName,
				Email:     data.Entourage.BusinesssInformation.ContactInformation.Email,
				PhoneNumber: entity.PhoneNumber{
					DialCode:    data.Entourage.BusinesssInformation.ContactInformation.PhoneNumber.DialCode,
					Number:      data.Entourage.BusinesssInformation.ContactInformation.PhoneNumber.Number,
					CountryCode: data.Entourage.BusinesssInformation.ContactInformation.PhoneNumber.CountryCode,
				},
			},
		}
	}

	var customerAddress *entity.CustomerInformation
	if data.Entourage.CustomerInformation != nil {
		customerAddress = &entity.CustomerInformation{
			FirstName:     data.Entourage.CustomerInformation.FirstName,
			LastName:      data.Entourage.CustomerInformation.LastName,
			Email:         data.Entourage.CustomerInformation.Email,
			StreetAddress: data.Entourage.CustomerInformation.StreetAddress,
			PhoneNumber: entity.PhoneNumber{
				DialCode:    data.Entourage.CustomerInformation.PhoneNumber.DialCode,
				Number:      data.Entourage.CustomerInformation.PhoneNumber.Number,
				CountryCode: data.Entourage.CustomerInformation.PhoneNumber.CountryCode,
			},
			SecondaryPhoneNumber: entity.PhoneNumber{
				DialCode:    data.Entourage.CustomerInformation.SecondaryPhoneNumber.DialCode,
				Number:      data.Entourage.CustomerInformation.SecondaryPhoneNumber.Number,
				CountryCode: data.Entourage.CustomerInformation.SecondaryPhoneNumber.CountryCode,
			},
		}
	}

	otp := utils.Generate4DigitOtp()
	fmt.Println("235")
	id := primitive.NewObjectID()
	bookingEntity = entity.BookingEntity{
		Id:                 id,
		GuardType:          data.GuardType,
		Type:               "Entourage",
		GuardOverTimePrice: data.GuardOverTimePrice,
		BookingId:          bookingId,
		Reason:             data.Purpose,
		CustomerId:         customerID,
		Otp:                otp,
		DateTime:           &dateTime,
		Price: entity.Price{
			SubTotal:    data.Price.SubTotal,
			MichTax:     data.Price.MichTax,
			FedTax:      data.Price.FedTax,
			TotalTaxes:  data.Price.TotalTaxes,
			TotalAmount: data.Price.TotalAmount,
			Entourage: &entity.EntouragePrice{
				Package:    packageDetails,
				NonPackage: nonPackageDetails,
				CompanyVehicle: entity.CompanyVehicle{
					NeedCompanyVehicle: needCompanyVehicle,
					VehicleName:        vehicleNamePackage,
					AddionalCharges:    additionalCharges,
				},
			},
		},
		Entourage: &entity.Entourage{
			DressCode: entity.DressCode{
				Name:  data.Entourage.DressCode.Name,
				Image: data.Entourage.DressCode.Image,
			},
			Notes:                 data.Entourage.Notes,
			IsMoreThanOneLocation: data.Entourage.IsMoreThanOneLocation,
			PolyLines: []entity.PolyLines{
				{
					Id:       primitive.NewObjectID(),
					Status:   true,
					PolyLine: polylines,
				},
			},
			BusinessInformation: businessAddress,
			CustomerInformation: customerAddress,
			IsGateCode:          data.Entourage.IsGateCode,
			BookingNewType:      data.Entourage.BookingNewType,
			MoreLocations:       moreLocations,
		},
		PaymentStatus:                        "initiated",
		Status:                               "pending",
		OngoingStatus:                        "pending",
		GuardNearByNotificationSent:          false,
		GuardNearDestinationNotificationSent: false,
		CreatedAt:                            time.Now().UTC(),
		UpdatedAt:                            time.Now().UTC(),
	}

	fmt.Println("235")
	_, err = bookingColl.InsertOne(ctx, bookingEntity)
	if err != nil {
		return c.Status(500).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to add route: " + err.Error(),
		})
	}

	paymentIntentId, err := stripedetailsHandler.CreatePaymentIntent(bookingId, "Entourage", "", data.Price.TotalAmount, user, "booking")
	if err != nil {
		return c.Status(500).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to create payment intent: " + err.Error(),
		})
	}

	updateQuery := bson.M{
		"$set": bson.M{
			"payments.paymentIntentId": paymentIntentId,
		},
	}

	_, err = database.GetCollection("booking").UpdateOne(ctx, bson.M{"_id": id}, updateQuery)
	if err != nil {
		return c.Status(500).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to update payment intent in booking",
		})
	}

	websocket.SendWebsocketBookingData(id, true, false, false)

	return c.Status(200).JSON(entourage.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}
