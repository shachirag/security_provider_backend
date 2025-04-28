package websocket

import (
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/entity"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetAdminBookingDto(bookingId primitive.ObjectID, isAcceptRoute bool) *bookings.GetBookingRes {

	var booking entity.BookingEntity

	filter := bson.M{
		"_id": bookingId,
	}
	err := database.GetCollection("booking").FindOne(ctx, filter).Decode(&booking)
	if err != nil {
		return nil
	}

	var customer entity.CustomerEntity

	customerFilter := bson.M{
		"_id": booking.CustomerId,
	}

	err = database.GetCollection("customer").FindOne(ctx, customerFilter).Decode(&customer)
	if err != nil {
		return nil
	}

	var cancelby string
	if booking.CancelBy != nil {
		cancelby = booking.CancelBy.Type
	}

	var dressName string
	var dressImage string
	var noOfGuards int64
	var noOfLuvs *int64
	var noOfSuvs *int64
	var noOfVehicles *int64
	var vehiclesType string
	var guardsRoleAndResponsiblities *string
	var willNeedPatrolServices bool
	var neededHours int64
	var isMulitpleDaysStatus bool

	var isMoreThanOneLocationEntourage bool
	var entourageMoreLocations []bookings.MoreLocations
	var entouragePolylines []bookings.PolyLines
	var securityRidePickupAddress string
	var securityRideShareDressCode string
	var securityRideShareDressImage string
	var securityRideShareVehicleType string
	var securityRidePickupCoordinates []float64
	var securityRideDropAddress string
	var securityRideDropCoordinates []float64
	var onsiteSiteAddress string
	var arrivalTime *time.Time
	var arrivalTimeForEachDay *time.Time
	var endTimeForEachDay *time.Time
	var onsiteSiteCoordinates []float64
	var onsiteSiteWillGuardLeavePropertyStatus bool
	var onsiteSiteWillGuardOtherLocation []bookings.OtherLocationsRes
	if booking.OnSiteLocation != nil && booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations != nil {
		onsiteSiteWillGuardOtherLocation = ConvertEntityOtherLocationsToOnsiteProtectionOtherLocations(*booking.OnSiteLocation.WillGuardLeaveProperty.OtherLocations)
	}
	var onsiteLocationLocations []bookings.OtherLocationsRes
	var onsitePolylines []bookings.PolyLines
	var securityRidePolylines []bookings.PolyLines

	var arrivalTimeEntourage *time.Time
	var arrivalTimeForEachDayEntourage *time.Time
	var endTimeForEachDayEntourage *time.Time
	var isMulitpleDaysStatusEntourage bool

	var businessAddressEntourage *bookings.BusinessInformation
	var customerAddressEntourage *bookings.CustomerInformation
	var isGateCodeEntourage *string
	var bookingNewTypeEntourage string
	var notesOnsite *string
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
		return nil
	}

	var adminLocationUnreadCounts int32
	if booking.StreamChannelIds != nil && booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts != nil {
		adminLocationUnreadCounts = *booking.StreamChannelIds.GuardAdminChannel.AdminTotalUnreadLocationCounts
	}

	customerAdminChannelId := ""
	guardAdminChannelId := ""
	customerGuardChannelId := ""
	var adminUnreadCountsInGuardAdminChannel int64
	var adminUnreadCountsInCustomerAdminChannel int64
	var adminLocationUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerAdminChannel int64
	var customerUnreadCountsInCustomerGuardChannel int64
	var guardUnreadCountsInGuardAdminChannel int64
	var guardUnreadCountsInCustomerGuardChannel int64
	if booking.StreamChannelIds != nil {
		customerAdminChannelId = booking.StreamChannelIds.CustomerAdminChannel.CustomerAdminChannelId
		guardAdminChannelId = booking.StreamChannelIds.GuardAdminChannel.GuardAdminChannelId
		customerGuardChannelId = booking.StreamChannelIds.CustomerGuardChannel.CustomerGuardChannelId
		adminLocationUnreadCountsInCustomerAdminChannel = int64(adminLocationUnreadCounts)
		adminUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.AdminUnreadCounts
		adminUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.AdminUnreadCounts
		customerUnreadCountsInCustomerAdminChannel = booking.StreamChannelIds.CustomerAdminChannel.CustomerUnreadCounts
		customerUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.CustomerUnreadCounts
		guardUnreadCountsInGuardAdminChannel = booking.StreamChannelIds.GuardAdminChannel.GuardUnreadCounts
		guardUnreadCountsInCustomerGuardChannel = booking.StreamChannelIds.CustomerGuardChannel.GuardUnreadCounts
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

	var dressNameNonPackage string
	var dressImageNonPackage string

	if booking.Entourage != nil {
		dressNameNonPackage = booking.Entourage.DressCode.Name
		dressImageNonPackage = booking.Entourage.DressCode.Image
	}

	var vehicleInfo []bookings.AllVehicles
	var guardInfo []bookings.AllGuards
	if booking.GuardVechileInformation != nil {
		for _, guard := range booking.GuardVechileInformation.Guards {
			guardInfo = append(guardInfo, bookings.AllGuards{
				Id:        guard.Id,
				Image:     guard.Image,
				FirstName: guard.FirstName,
				LastName:  guard.LastName,
				Role:      guard.Role,
			})
		}

		for _, vehicle := range booking.GuardVechileInformation.Vehicles {
			vehicleInfo = append(vehicleInfo, bookings.AllVehicles{
				Id:          vehicle.Id,
				AssetNumber: vehicle.AssetNumber,
				Role:        vehicle.Role,
				Image:       vehicle.Image,
				Name:        vehicle.Name,
			})
		}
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

	bookinObj := bookings.GetBookingRes{
		Id:                  booking.Id,
		BookingId:           booking.BookingId,
		BookingGroupId:      booking.BookingGroupId,
		Type:                booking.Type,
		IsNeedMultipleGuard: isNeedMultipleGuard,
		GuardType:           booking.GuardType,
		IsAcceptRoute:       isAcceptRoute,
		Customer: bookings.Customer{
			Id:   customer.Id,
			Name: customer.Name,
		},
		AllGuards:       &guardInfo,
		AllVehicles:     &vehicleInfo,
		Status:          booking.Status,
		TotalAmount:     &booking.Price.TotalAmount,
		BookingDateTime: booking.DateTime,
		SubType:         booking.SubType,
		OngoingStatus:   &booking.OngoingStatus,
		BookedOn:        booking.CreatedAt,
		CompletedOn:     booking.CompletedBookingDateTime,
		CancelBy:        &cancelby,
		StreamChannelIds: &bookings.StreamChannelIds{
			CustomerAdminChannelId: customerAdminChannelId,
			GuardAdminChannelId:    guardAdminChannelId,
			CustomerGuardChannelId: customerGuardChannelId,
		},
		GuardAdminChannelUnreadCounts: bookings.GuardAdminChannelUnreadCounts{
			AdminUnreadCounts:         adminUnreadCountsInGuardAdminChannel,
			GuardUnreadCounts:         guardUnreadCountsInGuardAdminChannel,
			AdminLocationUnreadCounts: adminLocationUnreadCountsInCustomerAdminChannel,
		},
		CustomerAdminChannelUnreadCounts: bookings.CustomerAdminChannelUnreadCounts{
			AdminUnreadCounts:    adminUnreadCountsInCustomerAdminChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerAdminChannel,
		},
		CustomerGuardChannelUnreadCounts: bookings.CustomerGuardChannelUnreadCounts{
			GuardUnreadCounts:    guardUnreadCountsInCustomerGuardChannel,
			CustomerUnreadCounts: customerUnreadCountsInCustomerGuardChannel,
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
			NonPackage:            entourageNonPackage,
			Package:               entouragePackage,
			PolyLines:             entouragePolylines,
			IsMoreThanOneLocation: isMoreThanOneLocationEntourage,
			MoreLocations:         entourageMoreLocations,
			BusinessInformation:   businessAddressEntourage,
			CustomerInformation:   customerAddressEntourage,
			BookingNewType:        bookingNewTypeEntourage,
			IsGateCode:            isGateCodeEntourage,
		},
		OnSiteLocation: &bookings.OnSiteLocation{
			DressCode: bookings.DressCode{
				Name:  dressName,
				Image: dressImage,
			},
			NoOfVehicles:                 noOfVehicles,
			NoOfSUVs:                     noOfSuvs,
			NoOfLuvs:                     noOfLuvs,
			NoOfGuards:                   noOfGuards,
			VehicleType:                  vehiclesType,
			BusinessInformation:          businessAddressOnsite,
			CustomerInformation:          customerAddressOnsite,
			IsGateCode:                   isGateCodeOnsite,
			Notes:                        notesOnsite,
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
		AllActiveEmergencyToastsRes:            []bookings.AllActiveEmergencyToastsRes{},
		GuardCurrentLocation:                   &leaderGuardCurrentLocation,
		GuardLocationToPickupLocationPolylines: ConvertEntityPolylinesToOnsiteProtectionPolylines(booking.GuardLocationToPickupLocationPolylines),
	}

	var leaderGuard *entity.Guards
	if booking.GuardVechileInformation != nil {

		for _, guard := range booking.GuardVechileInformation.Guards {
			if guard.Role == "leader" {
				leaderGuard = &guard
				break
			}
		}

		var mainVehicle *entity.Vehicles
		for _, vehicle := range booking.GuardVechileInformation.Vehicles {
			if vehicle.Role == "main" {
				mainVehicle = &vehicle
				break
			}
		}

		bookinObj.GuardInformation = &bookings.GuardInformation{
			Id:        leaderGuard.Id,
			FirstName: leaderGuard.FirstName,
			LastName:  leaderGuard.LastName,
			Image:     leaderGuard.Image,
			Role:      leaderGuard.Role,
			PhoneNumber: bookings.PhoneNumber{
				DialCode:    leaderGuard.PhoneNumber.DialCode,
				CountryCode: leaderGuard.PhoneNumber.CountryCode,
				Number:      leaderGuard.PhoneNumber.Number,
			},
		}
		bookinObj.VehicleInformation = &bookings.VehicleInformation{
			Id:          mainVehicle.Id,
			AssetNumber: mainVehicle.AssetNumber,
			Image:       mainVehicle.Image,
			Name:        mainVehicle.Name,
			Role:        mainVehicle.Role,
		}
	}

	if booking.Emergency != nil && len(*booking.Emergency) > 0 {
		for _, emergency := range *booking.Emergency {
			if !emergency.IsAdminClickOk {
				bookinObj.AllActiveEmergencyToastsRes = append(bookinObj.AllActiveEmergencyToastsRes, bookings.AllActiveEmergencyToastsRes{
					Id:             emergency.Id,
					BookingId:      booking.Id,
					Status:         emergency.Status,
					EmergencyName:  emergency.EmergencyName,
					IsAdminClickOk: emergency.IsAdminClickOk,
					IsAlertActive:  emergency.IsAlertActive,
					CurrentLocation: bookings.CurrentLocation{
						Coordinates: emergency.CurrentLocation.Coordinates,
						Type:        emergency.CurrentLocation.Type,
						Address:     emergency.CurrentLocation.Address,
					},
					GuardInformation: bookings.GuardInformation{
						Id:        leaderGuard.Id,
						FirstName: leaderGuard.FirstName,
						LastName:  leaderGuard.LastName,
						Image:     leaderGuard.Image,
						Role:      leaderGuard.Role,
					},
				})
			}
		}
	}

	return &bookinObj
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
