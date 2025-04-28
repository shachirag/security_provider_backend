package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch appointments detatl
// @Description Fetch appointments detatl
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "booking ID"
// @Produce json
// @Success 200 {object} bookings.BookingDetailResDto
// @Router /admin/bookings/get-booking-detail/{id} [get]
func FetchBookingById(c *fiber.Ctx) error {

	var booking entity.BookingEntity

	idParam := c.Params("id")

	bookingObjIdID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Invalid booking ID",
		})
	}

	err = database.GetCollection("booking").FindOne(ctx, bson.M{"_id": bookingObjIdID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Booking not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Failed to fetch booking from MongoDB: " + err.Error(),
		})
	}

	guardId := primitive.ObjectID{}
	var vehicleInfo []bookings.VehicleInfo
	var guardInfo []bookings.SecurityGuardDetails
	if booking.GuardVechileInformation != nil {
		var leaderGuards []bookings.SecurityGuardDetails
		var otherGuards []bookings.SecurityGuardDetails

		for _, guard := range booking.GuardVechileInformation.Guards {
			guardDetails := bookings.SecurityGuardDetails{
				Id:        guard.Id,
				Image:     guard.Image,
				FirstName: guard.FirstName,
				LastName:  guard.LastName,
				Email:     guard.Email,
				Role:      guard.Role,
				PhoneNumber: bookings.PhoneNumber{
					DialCode:    guard.PhoneNumber.DialCode,
					Number:      guard.PhoneNumber.Number,
					CountryCode: guard.PhoneNumber.CountryCode,
				},
			}

			if guard.Role == "leader" {
				leaderGuards = append(leaderGuards, guardDetails)
				guardId = guard.Id
			} else {
				otherGuards = append(otherGuards, guardDetails)
			}
		}

		guardInfo = append(leaderGuards, otherGuards...)

		var mainVehicle []bookings.VehicleInfo
		var otherVehicles []bookings.VehicleInfo

		for _, vehicle := range booking.GuardVechileInformation.Vehicles {
			vehicleDetails := bookings.VehicleInfo{
				Id:          vehicle.Id,
				AssetNumber: vehicle.AssetNumber,
				Role:        vehicle.Role,
				Image:       vehicle.Image,
				Name:        vehicle.Name,
			}

			if vehicle.Role == "main" {
				mainVehicle = append(mainVehicle, vehicleDetails)
			} else {
				otherVehicles = append(otherVehicles, vehicleDetails)
			}
		}

		vehicleInfo = append(mainVehicle, otherVehicles...)
	}

	var customerReview entity.CustomerReviewEntity

	customerReviewFilter := bson.M{
		"customerId": booking.CustomerId,
		"bookingId":  bookingObjIdID,
		"guardId":    guardId,
	}

	if err := database.GetCollection("customerReview").FindOne(ctx, customerReviewFilter).Decode(&customerReview); err != nil {
		if err != mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Failed to find customer review: " + err.Error(),
			})
		}
	}

	var guardReview entity.GuardReviewEntity

	guardReviewFilter := bson.M{
		"customerId": booking.CustomerId,
		"bookingId":  bookingObjIdID,
		"guardId":    guardId,
	}

	if err := database.GetCollection("guardReview").FindOne(ctx, guardReviewFilter).Decode(&guardReview); err != nil {
		if err != mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
				Status:  false,
				Message: "Failed to find guard review: " + err.Error(),
			})
		}
	}

	var customer entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": booking.CustomerId}).Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Failed to get the customer: " + err.Error(),
		})
	}

	cancelReason := ""
	cancelBy := ""
	var cancelTime time.Time
	if booking.CancelBy != nil {
		cancelReason = booking.CancelBy.Reason
		cancelTime = booking.CancelBy.CancelOn
		cancelBy = booking.CancelBy.Type
	}

	// security ride share
	var securityRideShareDressCode string
	var securityRideShareDressImage string
	var securityRideShareVehicleType string
	var securityRidePickupAddress string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var securityRidePolylines []bookings.PolyLines

	// onsite protection
	var dressName string
	var dressImage string
	var noOfGuards int64
	var notesOnsite *string
	var noOfVehicles *int64
	var noOfLuvs *int64
	var noOfSuvs *int64
	var vehiclesType string
	var guardsRoleAndResponsiblities *string
	var willNeedPatrolServices bool
	var neededHours int64
	var isMulitpleDaysStatus bool
	var isMulitpleDaysStatusEntourage bool
	var onsiteSiteAddress string
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []bookings.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []bookings.OtherLocationsRes
	var onsitePolylines []bookings.PolyLines
	var arrivalTime *time.Time
	var arrivalTimeForEachDay *time.Time
	var endTimeForEachDay *time.Time

	var arrivalTimeEntourage *time.Time
	var arrivalTimeForEachDayEntourage *time.Time
	var endTimeForEachDayEntourage *time.Time

	// entourage
	var isMoreThanOneLocationEntourage bool
	var entourageMoreLocations []bookings.MoreLocations
	var entouragePolylines []bookings.PolyLines

	var businessAddressEntourage *bookings.BusinessInformation
	var customerAddressEntourage *bookings.CustomerInformation
	var isGateCodeEntourage *string
	var bookingNewTypeEntourage string

	var notesEntourage *string
	var businessAddressOnsite *bookings.BusinessInformation
	var customerAddressOnsite *bookings.CustomerInformation
	var isGateCodeOnsite *string
	var bookingNewTypeOnsite string
	switch booking.Type {
	case "Onsite Protection":
		if booking.OnSiteLocation != nil {
			if booking.OnSiteLocation.BusinessInformation != nil {
				businessAddressOnsite = &bookings.BusinessInformation{
					Name:  booking.OnSiteLocation.BusinessInformation.Name,
					Email: booking.OnSiteLocation.BusinessInformation.Email,
					Business: bookings.BusinessBookingDto{
						Type: booking.OnSiteLocation.BusinessInformation.Business.Name,
						// Price:  booking.OnSiteLocation.BusinessInformation.Business.Price,
					},
					ContactInformation: bookings.ContactInformation{
						FirstName: booking.OnSiteLocation.BusinessInformation.ContactInformation.FirstName,
						LastName:  booking.OnSiteLocation.BusinessInformation.ContactInformation.LastName,
						Email:     booking.OnSiteLocation.BusinessInformation.ContactInformation.Email,
						PhoneNumber: bookings.PhoneNumber{
							DialCode:    booking.OnSiteLocation.BusinessInformation.ContactInformation.PhoneNumber.DialCode,
							Number:      booking.OnSiteLocation.BusinessInformation.ContactInformation.PhoneNumber.Number,
							CountryCode: booking.OnSiteLocation.BusinessInformation.ContactInformation.PhoneNumber.CountryCode,
						},
					},
				}
			}

			if booking.OnSiteLocation.CustomerInformation != nil {
				customerAddressOnsite = &bookings.CustomerInformation{
					FirstName:     booking.OnSiteLocation.CustomerInformation.FirstName,
					LastName:      booking.OnSiteLocation.CustomerInformation.LastName,
					Email:         booking.OnSiteLocation.CustomerInformation.Email,
					StreetAddress: booking.OnSiteLocation.CustomerInformation.StreetAddress,
					PhoneNumber: bookings.PhoneNumber{
						DialCode:    booking.OnSiteLocation.CustomerInformation.PhoneNumber.DialCode,
						Number:      booking.OnSiteLocation.CustomerInformation.PhoneNumber.Number,
						CountryCode: booking.OnSiteLocation.CustomerInformation.PhoneNumber.CountryCode,
					},
					SecondaryPhoneNumber: bookings.PhoneNumber{
						DialCode:    booking.OnSiteLocation.CustomerInformation.SecondaryPhoneNumber.DialCode,
						Number:      booking.OnSiteLocation.CustomerInformation.SecondaryPhoneNumber.Number,
						CountryCode: booking.OnSiteLocation.CustomerInformation.SecondaryPhoneNumber.CountryCode,
					},
				}
			}

			isGateCodeOnsite = booking.OnSiteLocation.IsGateCode
			notesOnsite = booking.OnSiteLocation.Notes
			bookingNewTypeOnsite = booking.OnSiteLocation.BookingNewType
			arrivalTime = booking.OnSiteLocation.IsMulitpleDays.ArrivalTime
			arrivalTimeForEachDay = booking.OnSiteLocation.IsMulitpleDays.ArrivalTimeForEachDay
			endTimeForEachDay = booking.OnSiteLocation.IsMulitpleDays.EndTimeForEachDay
			isMulitpleDaysStatus = booking.OnSiteLocation.IsMulitpleDays.Status
			onsiteSiteAddress = booking.OnSiteLocation.Site.SiteAddress
			onsiteSiteCoordinates = booking.OnSiteLocation.Site.Coordinates
			onsiteSiteWillGuardLeavePropertyStatus = booking.OnSiteLocation.WillGuardLeaveProperty.Status
			onsiteLocationLocations = onsiteSiteWillGuardOtherLocation

			dressName = booking.OnSiteLocation.DressCode.Name
			dressImage = booking.OnSiteLocation.DressCode.Image
			noOfGuards = booking.OnSiteLocation.NoOfGuards
			noOfVehicles = booking.OnSiteLocation.NoOfVehicles
			noOfLuvs = booking.OnSiteLocation.NoOfLuvs
			noOfSuvs = booking.OnSiteLocation.NoOfSUVs
			vehiclesType = booking.OnSiteLocation.VehiclesType
			guardsRoleAndResponsiblities = booking.OnSiteLocation.GuardsRoleAndResponsiblities
			willNeedPatrolServices = booking.OnSiteLocation.WillNeedPatrolServices
			neededHours = booking.OnSiteLocation.NeededHours

			for _, polyLine := range booking.OnSiteLocation.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := bookings.PolyLines{
							Lat: line.Lat,
							Lng: line.Lng,
						}
						onsitePolylines = append(onsitePolylines, polyline)
					}
				}
			}
		}
	case "Security Ride Share":
		if booking.Location != nil {
			securityRideShareDressCode = booking.Location.DressCode.Name
			securityRideShareDressImage = booking.Location.DressCode.Image
			securityRideShareVehicleType = booking.Location.VehiclesType
			securityRidePickupAddress = booking.Location.PickUp.PickupAddress
			securityRidePickupCoordinates = booking.Location.PickUp.Coordinates
			securityRideDropAddress = booking.Location.Drop.DropAddress
			securityRideDropCoordinates = booking.Location.Drop.Coordinates
			if booking.Location != nil {
				for _, polyLine := range booking.Location.PolyLines {
					if polyLine.Status {
						for _, line := range polyLine.PolyLine {
							polyline := bookings.PolyLines{
								Lat: line.Lat,
								Lng: line.Lng,
							}
							securityRidePolylines = append(securityRidePolylines, polyline)
						}
					}
				}
			}
		}
	case "Entourage":
		if booking.Entourage != nil {
			if booking.Entourage.BusinessInformation != nil {
				businessAddressEntourage = &bookings.BusinessInformation{
					Name:  booking.Entourage.BusinessInformation.Name,
					Email: booking.Entourage.BusinessInformation.Email,
					Business: bookings.BusinessBookingDto{
						Type: booking.Entourage.BusinessInformation.Business.Name,
						// Price:  booking.OnSiteLocation.BusinessInformation.Business.Price,
					},
					ContactInformation: bookings.ContactInformation{
						FirstName: booking.Entourage.BusinessInformation.ContactInformation.FirstName,
						LastName:  booking.Entourage.BusinessInformation.ContactInformation.LastName,
						Email:     booking.Entourage.BusinessInformation.ContactInformation.Email,
						PhoneNumber: bookings.PhoneNumber{
							DialCode:    booking.Entourage.BusinessInformation.ContactInformation.PhoneNumber.DialCode,
							Number:      booking.Entourage.BusinessInformation.ContactInformation.PhoneNumber.Number,
							CountryCode: booking.Entourage.BusinessInformation.ContactInformation.PhoneNumber.CountryCode,
						},
					},
				}
			}

			if booking.Entourage.CustomerInformation != nil {
				customerAddressEntourage = &bookings.CustomerInformation{
					FirstName:     booking.Entourage.CustomerInformation.FirstName,
					LastName:      booking.Entourage.CustomerInformation.LastName,
					Email:         booking.Entourage.CustomerInformation.Email,
					StreetAddress: booking.Entourage.CustomerInformation.StreetAddress,
					PhoneNumber: bookings.PhoneNumber{
						DialCode:    booking.Entourage.CustomerInformation.PhoneNumber.DialCode,
						Number:      booking.Entourage.CustomerInformation.PhoneNumber.Number,
						CountryCode: booking.Entourage.CustomerInformation.PhoneNumber.CountryCode,
					},
					SecondaryPhoneNumber: bookings.PhoneNumber{
						DialCode:    booking.Entourage.CustomerInformation.SecondaryPhoneNumber.DialCode,
						Number:      booking.Entourage.CustomerInformation.SecondaryPhoneNumber.Number,
						CountryCode: booking.Entourage.CustomerInformation.SecondaryPhoneNumber.CountryCode,
					},
				}
			}

			if booking.Entourage.IsMulitpleDays != nil {
				arrivalTimeEntourage = booking.Entourage.IsMulitpleDays.ArrivalTime
				arrivalTimeForEachDayEntourage = booking.Entourage.IsMulitpleDays.ArrivalTimeForEachDay
				endTimeForEachDayEntourage = booking.Entourage.IsMulitpleDays.EndTimeForEachDay
				isMulitpleDaysStatusEntourage = booking.Entourage.IsMulitpleDays.Status
			} else {
				booking.Entourage.IsMulitpleDays = nil
			}

			isGateCodeEntourage = booking.Entourage.IsGateCode
			notesEntourage = booking.Entourage.Notes
			bookingNewTypeEntourage = booking.Entourage.BookingNewType

			for _, polyLine := range booking.Entourage.PolyLines {
				if polyLine.Status {
					for _, line := range polyLine.PolyLine {
						polyline := bookings.PolyLines{
							Lat: line.Lat,
							Lng: line.Lng,
						}
						entouragePolylines = append(entouragePolylines, polyline)
					}
				}
			}
			isMoreThanOneLocationEntourage = booking.Entourage.IsMoreThanOneLocation
			entourageMoreLocations = ConvertEntityMoreLocationsToEntourageMoreLocations(booking.Entourage.MoreLocations)
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingDetailResDto{
			Status:  false,
			Message: "Invalid Booking Type",
		})
	}
	var durationTime int64
	if booking.Price.DurationPrice != nil {
		durationTime = booking.Price.DurationPrice.DurationInHour
	}

	var adminLocationUnreadCounts int32
	if booking.StreamChannelIds != nil && booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
		adminLocationUnreadCounts = *booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
	}

	customerAdminChannelId := ""
	guardAdminChannelId := ""
	customerGuardChannelId := ""
	var adminUnreadCountsInGuardAdminChannel int64
	var adminLocationUnreadCountsInGuardAdminChannel int64
	var adminUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerGuardChannel int64
	var guardUnreadCountsInGuardAdminChannel int64
	var guardUnreadCountsInCustomerGuardChannel int64
	if booking.StreamChannelIds != nil {
		customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
		guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
		customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
		adminLocationUnreadCountsInGuardAdminChannel = int64(adminLocationUnreadCounts)
		adminUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.AdminUnreadCounts
		adminUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.AdminUnreadCounts
		customerUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.CustomerUnreadCounts
		customerUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.CustomerUnreadCounts
		guardUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.GuardUnreadCounts
		guardUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.GuardUnreadCounts
	}

	var isNeedMultipleGuard bool
	if booking.Type == "Onsite Protection" && booking.OnSiteLocation != nil {
		if booking.OnSiteLocation.NoOfGuards > 1 {
			isNeedMultipleGuard = true
		}
	} else if booking.Type == "Entourage" {
		if booking.Price.Entourage != nil {
			if booking.Price.Entourage.NonPackage != nil {
				if booking.Price.Entourage.NonPackage.NoOfGuards > 1 {
					isNeedMultipleGuard = true
				} else {
					isNeedMultipleGuard = false
				}
			} else if booking.Price.Entourage.Package != nil {
				isNeedMultipleGuard = true
			} else {
				isNeedMultipleGuard = false
			}
		}
	} else if booking.Type == "Security Ride Share" {
		isNeedMultipleGuard = false
	}

	var fromDate time.Time
	var toDate time.Time
	var dateTime time.Time

	if booking.OnSiteLocation != nil && booking.OnSiteLocation.IsMulitpleDays.FromDate != nil {
		fromDate = *booking.OnSiteLocation.IsMulitpleDays.FromDate
	}

	if booking.OnSiteLocation != nil && booking.OnSiteLocation.IsMulitpleDays.ToDate != nil {
		toDate = *booking.OnSiteLocation.IsMulitpleDays.ToDate
	}

	if booking.OnSiteLocation != nil && booking.DateTime != nil {
		dateTime = *booking.DateTime
	}

	var fromDateEntourage time.Time
	var toDateEntourage time.Time
	var dateTimeEntourage time.Time

	if booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil && booking.Entourage.IsMulitpleDays.FromDate != nil {
		fromDateEntourage = *booking.Entourage.IsMulitpleDays.FromDate
	}

	if booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil && booking.Entourage.IsMulitpleDays.ToDate != nil {
		toDateEntourage = *booking.Entourage.IsMulitpleDays.ToDate
	}

	if booking.Entourage != nil && booking.DateTime != nil {
		dateTimeEntourage = *booking.DateTime
	}

	var leaderGuardCurrentLocation []bookings.GuardCurrentLocation
	if booking.GuardCurrentLocation != nil {
		for _, guard := range *booking.GuardCurrentLocation {
			leaderGuardCurrentLocation = append(leaderGuardCurrentLocation, bookings.GuardCurrentLocation{
				GuardId:                      guard.GuardId,
				Coordinates:                  guard.Coordinates,
				GuardLastLocationUpdatedTime: guard.GuardLastLocationUpdatedTime,
				GuardRole:                    guard.GuardRole,
				Type:                         guard.Type,
				RemainingDistanceInKm:        guard.RemainingDistanceInKm,
				Heading:                      guard.Heading,
			})
		}
	}

	var dressNameNonPackage string
	var dressImageNonPackage string
	var entouragePackage *bookings.Package
	var entourageNonPackage *bookings.NonPackage

	if booking.Price.Entourage != nil {
		if booking.Price.Entourage.Package != nil {
			entouragePackage = &bookings.Package{
				NoOfGuards:       booking.Price.Entourage.Package.GuardsAssigned,
				Name:             booking.Price.Entourage.Package.Name,
				AllotedTimeInHrs: booking.Price.Entourage.Package.AllotedTimeInHrs,
				VehicleType:      booking.Price.Entourage.CompanyVehicle.VehicleName,
			}
		} else if booking.Price.Entourage.NonPackage != nil {
			entourageNonPackage = &bookings.NonPackage{
				NoOfGuards:       booking.Price.Entourage.NonPackage.NoOfGuards,
				VehiclesType:     booking.Price.Entourage.NonPackage.VehiclesType,
				NoOfVehicles:     booking.Price.Entourage.NonPackage.NoOfVehicles,
				NoOfSUVs:         booking.Price.Entourage.NonPackage.NoOfSUVs,
				NoOfLuvs:         booking.Price.Entourage.NonPackage.NoOfLuvs,
				AllotedTimeInHrs: booking.Price.Entourage.NonPackage.AllotedTimeInHrs,
			}
		}
	}

	if booking.Entourage != nil {
		dressNameNonPackage = booking.Entourage.DressCode.Name
		dressImageNonPackage = booking.Entourage.DressCode.Image
	}

	bookingRes := bookings.GetBookingDetailResDto{
		Id:                  booking.Id,
		Type:                booking.Type,
		IsNeedMultipleGuard: isNeedMultipleGuard,
		BookingId:           booking.BookingId,
		GuardType:           booking.GuardType,
		TotalAmount:         booking.Price.TotalAmount,
		SubType:             booking.SubType,
		BookingDateTime:     booking.DateTime,
		Purpose:             booking.Reason,
		SecurityGuard:       &guardInfo,
		// GuardLastLocationUpdatedTime: booking.GuardLastLocationUpdatedTime,
		Customer: bookings.CustomerInfo{
			Id:    customer.Id,
			Name:  customer.Name,
			Image: customer.Image,
			Email: customer.Email,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    customer.PhoneNumber.DialCode,
				CountryCode: customer.PhoneNumber.CountryCode,
				Number:      customer.PhoneNumber.Number,
			},
		},
		VehicleInformation: &vehicleInfo,
		CustomerFeedback: &bookings.Feedback{
			Rating:      guardReview.Rating,
			Description: guardReview.Description,
		},
		GuardFeedback: &bookings.Feedback{
			Rating:      customerReview.Rating,
			Description: customerReview.Description,
		},
		SecurityRideShareLocation: &bookings.SecurityRideShareLocation{
			DressCode: bookings.DressCode{
				Name:  securityRideShareDressCode,
				Image: securityRideShareDressImage,
			},
			VehiclesType: securityRideShareVehicleType,
			PickUp: bookings.PickUp{
				PickupAddress: securityRidePickupAddress,
				Type:          "Point",
				Coordinates:   securityRidePickupCoordinates,
			},
			Drop: bookings.Drop{
				DropAddress: securityRideDropAddress,
				Type:        "Point",
				Coordinates: securityRideDropCoordinates,
			},
			Polylines: securityRidePolylines,
		},
		OnSiteLocation: &bookings.OnSiteLocation{
			DressCode: bookings.DressCode{
				Name:  dressName,
				Image: dressImage,
			},
			Notes:                        notesOnsite,
			NoOfVehicles:                 noOfVehicles,
			NoOfGuards:                   noOfGuards,
			NoOfSUVs:                     noOfSuvs,
			NoOfLuvs:                     noOfLuvs,
			VehicleType:                  vehiclesType,
			BusinessInformation:          businessAddressOnsite,
			CustomerInformation:          customerAddressOnsite,
			IsGateCode:                   isGateCodeOnsite,
			BookingNewType:               bookingNewTypeOnsite,
			GuardsRoleAndResponsiblities: guardsRoleAndResponsiblities,
			NeededHours:                  neededHours,
			WillNeedPatrolServices:       willNeedPatrolServices,
			IsMulitpleDays: bookings.IsMulitpleDays{
				ArrivalTime:           arrivalTime,
				ArrivalTimeForEachDay: arrivalTimeForEachDay,
				EndTimeForEachDay:     endTimeForEachDay,
				Status:                isMulitpleDaysStatus,
				FromDate:              &fromDate,
				ToDate:                &toDate,
				DateTime:              &dateTime,
			},
			Site: bookings.SiteAddress{
				SiteAddress: onsiteSiteAddress,
				Type:        "Point",
				Coordinates: onsiteSiteCoordinates,
			},
			WillGuardLeaveProperty: bookings.WillGuardLeavePropertyRes{
				Status:         onsiteSiteWillGuardLeavePropertyStatus,
				OtherLocations: &onsiteLocationLocations,
			},
			Polylines: onsitePolylines,
		},
		Entourage: &bookings.Entourage{
			DressCode: bookings.DressCode{
				Name:  dressNameNonPackage,
				Image: dressImageNonPackage,
			},
			IsMulitpleDays: &bookings.IsMulitpleDays{
				ArrivalTime:           arrivalTimeEntourage,
				ArrivalTimeForEachDay: arrivalTimeForEachDayEntourage,
				EndTimeForEachDay:     endTimeForEachDayEntourage,
				Status:                isMulitpleDaysStatusEntourage,
				FromDate:              &fromDateEntourage,
				ToDate:                &toDateEntourage,
				DateTime:              &dateTimeEntourage,
			},
			Notes:                 notesEntourage,
			Package:               entouragePackage,
			NonPackage:            entourageNonPackage,
			PolyLines:             entouragePolylines,
			IsMoreThanOneLocation: isMoreThanOneLocationEntourage,
			MoreLocations:         entourageMoreLocations,
			BusinessInformation:   businessAddressEntourage,
			CustomerInformation:   customerAddressEntourage,
			IsGateCode:            isGateCodeEntourage,
			BookingNewType:        bookingNewTypeEntourage,
		},
		CancelBy:                               &cancelBy,
		CancelReason:                           &cancelReason,
		CancelOn:                               &cancelTime,
		RequiredHour:                           &durationTime,
		GuardCurrentLocation:                   &leaderGuardCurrentLocation,
		GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
		StreamChannelIds: &bookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: bookings.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts:         adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts:         guardUnreadCountsInGuardAdminChannel,
			AdminLocationUnreadCounts: adminLocationUnreadCountsInGuardAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: bookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: bookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
		},
		OngoingStatus: booking.OngoingStatus,
		Status:        booking.Status,
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingDetailResDto{
		Status:   true,
		Message:  "Booking Detail Fetched Successfully",
		Customer: bookingRes,
	})
}

func ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(entityLoc []entity.OtherLocations) []bookings.OtherLocationsRes {
	if entityLoc == nil {
		return nil
	}
	onsiteLocs := make([]bookings.OtherLocationsRes, len(entityLoc))
	for i, loc := range entityLoc {
		onsiteLocs[i] = bookings.OtherLocationsRes{
			Type:        "Point",
			Coordinates: loc.Coordinates,
			Address:     loc.Address,
		}
	}
	return onsiteLocs
}

func ConvertEntityMoreLocationsToEntourageMoreLocations(entityLoc []entity.MoreLocations) []bookings.MoreLocations {
	if entityLoc == nil {
		return nil
	}
	entourageLocs := make([]bookings.MoreLocations, len(entityLoc))
	for i, loc := range entityLoc {
		entourageLocs[i] = bookings.MoreLocations{
			Type:              "Point",
			Coordinates:       loc.Coordinates,
			Address:           loc.Address,
			StayTimeInMinutes: loc.StayTimeInMinutes,
		}
	}
	return entourageLocs
}

func ConvertEntityPolylinesToOnsiteProtectionPolylines(entityPolylines *[]entity.GuardLocationToPickupLocationPolylines) *[]bookings.GuardLocationToPickupLocationPolylines {
	if entityPolylines == nil {
		return nil
	}
	var polylines []bookings.GuardLocationToPickupLocationPolylines
	for _, polyline := range *entityPolylines {
		var bookingPolylines []bookings.Polylines
		for _, p := range polyline.Polylines {
			bookingPolylines = append(bookingPolylines, bookings.Polylines{
				Lat: p.Lat,
				Lng: p.Lng,
			})
		}
		polylines = append(polylines, bookings.GuardLocationToPickupLocationPolylines{
			GuardId:   polyline.GuardId,
			GuardRole: polyline.GuardRole,
			Polylines: bookingPolylines,
		})

	}
	return &polylines
}
