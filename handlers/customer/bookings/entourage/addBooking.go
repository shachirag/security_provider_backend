package entourage

import (
	"context"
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

	var noOfGuards int64
	var vehicleType string
	var noOfVehicles *int64
	var noOfSUVs *int64
	var noOfLuvs *int64
	var allotedTimeInHrsNonPackage float64
	if data.Price.NonPackage != nil {
		noOfGuards = data.Price.NonPackage.NoOfGuards
		vehicleType = data.Price.NonPackage.VehicleType
		noOfVehicles = &data.Price.NonPackage.NoOfVehicles
		noOfSUVs = &data.Price.NonPackage.NoOfSUVs
		noOfLuvs = &data.Price.NonPackage.NoOfLuvs
		allotedTimeInHrsNonPackage = data.Price.NonPackage.AllotedTimeInHrs
	}

	var packageId primitive.ObjectID
	var packageName string
	var allotedTimeInHrs int64
	var noOfGuardsPackage int64
	var packageCharge float64
	if data.Price.Package != nil {
		packageId = data.Price.Package.Id
		packageName = data.Price.Package.Name
		allotedTimeInHrs = data.Price.Package.AllotedTimeInHrs
		noOfGuardsPackage = data.Price.Package.NoOfGuards
		packageCharge = data.Price.Package.PackageCharge
	}

	otp := utils.Generate4DigitOtp()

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
				Package: &entity.Package{
					Id:               packageId,
					Name:             packageName,
					AllotedTimeInHrs: allotedTimeInHrs,
					GuardsAssigned:   noOfGuardsPackage,
					PackageCharge:    packageCharge,
				},
				NonPackage: &entity.NonPackage{
					NoOfVehicles:     noOfVehicles,
					NoOfSUVs:         noOfSUVs,
					NoOfLuvs:         noOfLuvs,
					NoOfGuards:       noOfGuards,
					VehiclesType:     vehicleType,
					AllotedTimeInHrs: allotedTimeInHrsNonPackage,
				},
				CompanyVehicle: entity.CompanyVehicle{
					NeedCompanyVehicle: data.Price.Package.CompanyVehicle.NeedCompanyVehicle,
					VehicleName:        data.Price.Package.CompanyVehicle.VehicleName,
					AddionalCharges:    data.Price.Package.CompanyVehicle.AddionalCharges,
				},
			},
		},
		Entourage: &entity.Entourage{
			IsMoreThanOneLocation: data.Entourage.IsMoreThanOneLocation,
			PolyLines: []entity.PolyLines{
				{
					Id:       primitive.NewObjectID(),
					Status:   true,
					PolyLine: polylines,
				},
			},
			BusinessInformation: entity.BusinessInformationEntourage{
				Name:  data.Entourage.BusinesssInformation.Name,
				Email: data.Entourage.BusinesssInformation.Email,
				Business: entity.BusinessBookingEntity{
					Name: data.Entourage.BusinesssInformation.Business.Name,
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
			},
			MoreLocations: moreLocations,
		},
		PaymentStatus:                        "initiated",
		Status:                               "pending",
		OngoingStatus:                        "pending",
		GuardNearByNotificationSent:          false,
		GuardNearDestinationNotificationSent: false,
		CreatedAt:                            time.Now().UTC(),
		UpdatedAt:                            time.Now().UTC(),
	}

	paymentIntentId, err := stripedetailsHandler.CreatePaymentIntent(bookingId, "", data.Price.TotalAmount, user, "booking")
	if err != nil {
		return c.Status(500).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to create payment intent: " + err.Error(),
		})
	}

	bookingEntity.PaymentIntentId = &paymentIntentId

	_, err = bookingColl.InsertOne(ctx, bookingEntity)
	if err != nil {
		return c.Status(500).JSON(entourage.AddBookingResDto{
			Status:  false,
			Message: "Failed to add route: " + err.Error(),
		})
	}

	websocket.SendWebsocketBookingData(id, true, false, false)

	return c.Status(200).JSON(entourage.AddBookingResDto{
		Status:  true,
		Message: "Booking created successfully",
	})
}
