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

		var businessNameEntourage string
		var businessEmailEntourage string
		var contactDialCodeEntourage string
		var contactNumberEntourage string
		var contactCountryCodeEntourage string
		var contactEmailEntourage string
		var contactFirstNameEntourage string
		var contactLastNameEntourage string
		var businessTypeEntourage string
		// var dressCodeNameEntourage string
		// var dressCodeImageEntourage string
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
		var noOfVehicles *int64
		var noOfLuvs *int64
		var noOfSuvs *int64
		var vehiclesType string
		var businessName string
		var businessEmail string
		var contactDialCode string
		var contactNumber string
		var contactCountryCode string
		var contactEmail string
		var contactFirstName string
		var contactLastName string
		// var businessPrice float64
		var businessType string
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
		switch booking.Type {
		case "Onsite Protection":
			if booking.OnSiteLocation != nil {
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

				businessName = booking.OnSiteLocation.BusinessInformation.Name
				businessEmail = booking.OnSiteLocation.BusinessInformation.Email
				contactDialCode = booking.OnSiteLocation.BusinessInformation.ContactInformation.PhoneNumber.DialCode
				contactNumber = booking.OnSiteLocation.BusinessInformation.ContactInformation.PhoneNumber.Number
				contactCountryCode = booking.OnSiteLocation.BusinessInformation.ContactInformation.PhoneNumber.CountryCode
				contactEmail = booking.OnSiteLocation.BusinessInformation.ContactInformation.Email
				contactFirstName = booking.OnSiteLocation.BusinessInformation.ContactInformation.FirstName
				contactLastName = booking.OnSiteLocation.BusinessInformation.ContactInformation.LastName
				businessType = booking.OnSiteLocation.BusinessInformation.Business.Name
				// businessPrice = booking.OnSiteLocation.BusinessInformation.Business.Price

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
				// dressCodeNameEntourage = booking.Entourage.DressCode.Name
				// dressCodeImageEntourage = booking.Entourage.DressCode.Image
				businessNameEntourage = booking.Entourage.BusinessInformation.Name
				businessEmailEntourage = booking.Entourage.BusinessInformation.Email
				contactDialCodeEntourage = booking.Entourage.BusinessInformation.ContactInformation.PhoneNumber.DialCode
				contactNumberEntourage = booking.Entourage.BusinessInformation.ContactInformation.PhoneNumber.Number
				contactCountryCodeEntourage = booking.Entourage.BusinessInformation.ContactInformation.PhoneNumber.CountryCode
				contactEmailEntourage = booking.Entourage.BusinessInformation.ContactInformation.Email
				contactFirstNameEntourage = booking.Entourage.BusinessInformation.ContactInformation.FirstName
				contactLastNameEntourage = booking.Entourage.BusinessInformation.ContactInformation.LastName
				businessTypeEntourage = booking.Entourage.BusinessInformation.Business.Name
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

		var noOfGuardsEntourage int64
		var packageName string
		var allottedInHrs int64
		var vehicleTypeEntourage *string
		if booking.Price.Entourage != nil {
			if booking.Price.Entourage.Package != nil {
				noOfGuardsEntourage = booking.Price.Entourage.Package.GuardsAssigned
				packageName = booking.Price.Entourage.Package.Name
				allottedInHrs = booking.Price.Entourage.Package.AllotedTimeInHrs
				vehicleTypeEntourage = booking.Price.Entourage.CompanyVehicle.VehicleName
			}
		}

		var dressNameNonPackage string
		var dressImageNonPackage string
		var noOfGuardsNonPackage int64
		var vehicleTypeNonPackage string
		var noOfVehiclesNonPackage *int64
		var noOfSUVsNonPackage *int64
		var noOfLuvsNonPackage *int64
		var allotedTimeNonPackage float64
		if booking.Price.Entourage != nil {
			if booking.Price.Entourage.NonPackage != nil {
				noOfGuardsNonPackage = booking.Price.Entourage.NonPackage.NoOfGuards
				vehicleTypeNonPackage = booking.Price.Entourage.NonPackage.VehiclesType
				noOfVehicles = booking.Price.Entourage.NonPackage.NoOfVehicles
				noOfSUVsNonPackage = booking.Price.Entourage.NonPackage.NoOfSUVs
				noOfLuvsNonPackage = booking.Price.Entourage.NonPackage.NoOfLuvs
				allotedTimeNonPackage = booking.Price.Entourage.NonPackage.AllotedTimeInHrs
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
				NoOfVehicles: noOfVehicles,
				NoOfGuards:   noOfGuards,
				NoOfSUVs:     noOfSuvs,
				NoOfLuvs:     noOfLuvs,
				VehicleType:  vehiclesType,
				BusinessInformation: bookings.BusinessInformation{
					Name:  businessName,
					Email: businessEmail,
					Business: bookings.BusinessBookingDto{
						Type: businessType,
						// Price: businessPrice,
					},
					ContactInformation: bookings.ContactInformation{
						FirstName: contactFirstName,
						LastName:  contactLastName,
						Email:     contactEmail,
						PhoneNumber: bookings.PhoneNumber{
							DialCode:    contactDialCode,
							Number:      contactNumber,
							CountryCode: contactCountryCode,
						},
					},
				},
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
				Package: bookings.Package{
					NoOfGuards:       noOfGuardsEntourage,
					Name:             packageName,
					AllotedTimeInHrs: allottedInHrs,
					VehicleType:      vehicleTypeEntourage,
				},
				NonPackage: &bookings.NonPackage{
					NoOfVehicles:     noOfVehiclesNonPackage,
					NoOfSUVs:         noOfSUVsNonPackage,
					NoOfLuvs:         noOfLuvsNonPackage,
					NoOfGuards:       noOfGuardsNonPackage,
					VehiclesType:     vehicleTypeNonPackage,
					AllotedTimeInHrs: allotedTimeNonPackage,
				},
				PolyLines:             entouragePolylines,
				IsMoreThanOneLocation: isMoreThanOneLocationEntourage,
				MoreLocations:         entourageMoreLocations,
				BusinessInformation: bookings.BusinessInformation{
					Name:  businessNameEntourage,
					Email: businessEmailEntourage,
					Business: bookings.BusinessBookingDto{
						Type: businessTypeEntourage,
					},
					ContactInformation: bookings.ContactInformation{
						FirstName: contactFirstNameEntourage,
						LastName:  contactLastNameEntourage,
						Email:     contactEmailEntourage,
						PhoneNumber: bookings.PhoneNumber{
							DialCode:    contactDialCodeEntourage,
							Number:      contactNumberEntourage,
							CountryCode: contactCountryCodeEntourage,
						},
					},
				},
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
