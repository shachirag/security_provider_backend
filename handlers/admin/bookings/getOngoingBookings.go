package bookingsHandler

import (
	"security_provider_backend/database"
	bookings "security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	dataAccess "security_provider_backend/utils/dataAccess"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch appointments
// @Description Fetch appointments
// @Tags admin bookings
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param bookingType query string false "search by type"
// @Param bookingSubType query string false "search by subType"
// @Produce json
// @Success 200 {object} bookings.BookingRes
// @Router /admin/bookings/get-ongoing-bookings [get]
func FetchOngoingBookingsWithPagination(c *fiber.Ctx) error {
	bookingColl := database.GetCollection("booking")
	bookingType := c.Query("bookingType")
	bookingSubType := c.Query("bookingSubType")

	filter := bson.M{
		"status": "ongoing",
	}

	if bookingType != "" {
		filter["type"] = bookingType
	}

	if bookingSubType != "" {
		filter["guardType"] = bookingSubType
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := bookingColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
			Status:  false,
			Message: "Failed to fetch booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bookingData []bookings.GetBookingRes
	var customerIDs []primitive.ObjectID

	for cursor.Next(ctx) {
		var booking entity.BookingEntity
		if err := cursor.Decode(&booking); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to decode bookings data: " + err.Error(),
			})
		}

		customerIDs = append(customerIDs, booking.CustomerId)

		var mainGuardInfo *bookings.GuardInformation
		if booking.GuardVechileInformation != nil {
			for _, guard := range booking.GuardVechileInformation.Guards {
				if guard.Role == "leader" {
					mainGuardInfo = &bookings.GuardInformation{
						Id:        guard.Id,
						Image:     guard.Image,
						FirstName: guard.FirstName,
						Role:      guard.Role,
						LastName:  guard.LastName,
						PhoneNumber: bookings.PhoneNumber{
							DialCode:    guard.PhoneNumber.DialCode,
							CountryCode: guard.PhoneNumber.CountryCode,
							Number:      guard.PhoneNumber.Number,
						},
					}
					break
				}
			}
		}

		var mainVehicleInfo *bookings.VehicleInformation
		if booking.GuardVechileInformation != nil {
			for _, vehicle := range booking.GuardVechileInformation.Vehicles {
				if vehicle.Role == "main" {
					mainVehicleInfo = &bookings.VehicleInformation{
						Id:          vehicle.Id,
						Image:       vehicle.Image,
						AssetNumber: vehicle.AssetNumber,
						Role:        vehicle.Role,
						Name:        vehicle.Name,
					}
					break
				}
			}
		}

		var subType string
		if booking.SubType != nil {
			subType = *booking.SubType
		}

		var isMoreThanOneLocationEntourage bool
		var entourageMoreLocations []bookings.MoreLocations

		var entouragePolylines []bookings.PolyLines

		var securityRideShareDressCode string
		var securityRideShareDressImage string
		var securityRideShareVehicleType string
		var securityRidePickupAddress string
		var securityRidePickupCoordinates []float64
		var securityRideDropAddress string
		var securityRideDropCoordinates []float64
		var onsiteSiteAddress string
		var onsiteSiteCoordinates []float64
		var onsiteSiteWillGuardLeavePropertyStatus bool
		var onsiteSiteWillGuardOtherLocation []bookings.OtherLocationsRes
		if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
			onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
		}
		var onsiteLocationLocations []bookings.OtherLocationsRes
		var onsitePolylines []bookings.PolyLines
		var securityRidePolylines []bookings.PolyLines
		var dressName string
		var dressImage string
		var noOfGuards int64
		var notesOnsite *string
		var noOfVehicles *int64
		var noOfLuvs *int64
		var noOfSuvs *int64
		var vehiclesType string
		var guardsRoleAndResponsiblities string
		var willNeedPatrolServices bool
		var neededHours int64
		var arrivalTime *time.Time
		var arrivalTimeForEachDay *time.Time
		var endTimeForEachDay *time.Time
		var isMulitpleDaysStatus bool
		// var arrivalTime time.Time
		// var arrivalTimeForEachDay time.Time
		// var endTimeForEachDay time.Time

		var arrivalTimeEntourage *time.Time
		var arrivalTimeForEachDayEntourage *time.Time
		var endTimeForEachDayEntourage *time.Time
		var isMulitpleDaysStatusEntourage bool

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
				isMulitpleDaysStatus = booking.OnSiteLocation.IsMulitpleDays.Status
				if booking.OnSiteLocation != nil {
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
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "no booking type found",
			})
		}

		var adminLocationUnreadCounts int32
		if booking.StreamChannelIds != nil && booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
			adminLocationUnreadCounts = *booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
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

		if booking.Entourage != nil && booking.Entourage.IsMulitpleDays != nil && booking.DateTime != nil {
			dateTimeEntourage = *booking.DateTime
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

		bookingData = append(bookingData, bookings.GetBookingRes{
			Id:                 booking.Id,
			BookingId:          booking.BookingId,
			BookingGroupId:     booking.BookingGroupId,
			Type:               booking.Type,
			GuardType:          booking.GuardType,
			Status:             booking.Status,
			SubType:            &subType,
			OngoingStatus:      &booking.OngoingStatus,
			Customer:           bookings.Customer{},
			VehicleInformation: mainVehicleInfo,
			GuardInformation:   mainGuardInfo,
			StreamChannelIds: &bookings.StreamChannelIds{
				CustomerAdminChannelId: customerAdminChannelId,
				GuardAdminChannelId:    guardAdminChannelId,
				CustomerGuardChannelId: customerGuardChannelId,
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
				IsGateCode:                   isGateCodeOnsite,
				BookingNewType:               bookingNewTypeOnsite,
				BusinessInformation:          businessAddressOnsite,
				CustomerInformation:          customerAddressOnsite,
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
			GuardCurrentLocation:                   &leaderGuardCurrentLocation,
			GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
		})
	}

	var customerDetails map[primitive.ObjectID]entity.CustomerEntity
	if len(customerIDs) > 0 {
		customerDetails, err = dataAccess.FetchCustomerDetails(customerIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(bookings.BookingRes{
				Status:  false,
				Message: "Failed to fetch customer details: " + err.Error(),
			})
		}
	}

	for i, _ := range bookingData {
		customer, exists := customerDetails[customerIDs[i]]
		if exists {
			bookingData[i].Customer.Name = customer.Name
			bookingData[i].Customer.Id = customer.Id
		}
	}

	if len(bookingData) == 0 {
		return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
			Status:  false,
			Message: "No bookings data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(bookings.BookingRes{
		Status:  true,
		Message: "Successfully fetched bookings",
		Data:    bookingData,
	})
}
