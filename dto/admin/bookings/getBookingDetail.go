package bookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingDetailResDto struct {
	Status   bool                   `json:"status"`
	Message  string                 `json:"message"`
	Customer GetBookingDetailResDto `json:"data"`
}

type GetBookingDetailResDto struct {
	Id                        primitive.ObjectID         `json:"id" bson:"_id"`
	Type                      string                     `json:"type" bson:"type"`
	IsNeedMultipleGuard       bool                       `json:"isNeedMultipleGuard" bson:"isNeedMultipleGuard"`
	BookingId                 string                     `json:"bookingId" bson:"bookingId"`
	GuardType                 string                     `json:"guardType" bson:"guardType"`
	SubType                   *string                    `json:"subType,omitempty" bson:"subType,omitempty"`
	TotalAmount               float64                    `json:"totalAmount" bson:"totalAmount"`
	Purpose                   string                     `json:"purpose" bson:"purpose"`
	BookingDateTime           *time.Time                 `json:"bookingDateTime,omitempty" bson:"bookingDateTime,omitempty"`
	Customer                  CustomerInfo               `json:"customer" bson:"customer"`
	SecurityRideShareLocation *SecurityRideShareLocation `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation            *OnSiteLocation            `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                 *Entourage                 `json:"entourage,omitempty" bson:"entourage,omitempty"`
	SecurityGuard             *[]SecurityGuardDetails    `json:"securityGuard,omitempty" bson:"securityGuard,omitempty"`
	VehicleInformation        *[]VehicleInfo             `json:"vehicleInformation,omitempty" bson:"vehicleInformation,omitempty"`
	CustomerFeedback          *Feedback                  `json:"customerFeedback,omitempty" bson:"customerFeedback,omitempty"`
	GuardFeedback             *Feedback                  `json:"guardFeedback,omitempty" bson:"guardFeedback,omitempty"`
	CancelReason              *string                    `json:"cancelReason,omitempty" bson:"cancelReason,omitempty"`
	CancelBy                  *string                    `json:"cancelBy,omitempty" bson:"cancelBy,omitempty"`
	CancelOn                  *time.Time                 `json:"cancelOn,omitempty" bson:"cancelOn,omitempty"`
	RequiredHour              *int64                     `json:"requiredHour,omitempty" bson:"requiredHour,omitempty"`
	GuardCurrentLocation      *[]GuardCurrentLocation    `json:"guardCurrentLocation,omitempty" bson:"guardCurrentLocation,omitempty"`
	// RemainingDistanceInKm                  *float64                                  `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	// Heading                                *float64                                  `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardLocationToPickupLocationPolylines *[]GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines,omitempty" bson:"guardLocationToPickupLocationPolylines,omitempty"`
	StreamChannelIds                       *StreamChannelIds                         `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	// GuardLastLocationUpdatedTime           *time.Time                                `json:"guardLastLocationUpdatedTime,omitempty" bson:"guardLastLocationUpdatedTime,omitempty"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"customerGuardChannelUnreadCounts"`
	OngoingStatus                    string                           `json:"ongoingStatus" bson:"ongoingStatus"`
	Status                           string                           `json:"status" bson:"status"`
}

type Entourage struct {
	DressCode             DressCode            `json:"dressCode" bson:"dressCode"`
	Package               *Package             `json:"package,omitempty" bson:"package,omitempty"`
	NonPackage            *NonPackage          `json:"nonPackage,omitempty"  bson:"package,omitempty"`
	IsMoreThanOneLocation bool                 `json:"isMoreThanOneLocation" bson:"isMoreThanOneLocation"`
	PolyLines             []PolyLines          `json:"polyLines" bson:"polyLines"`
	MoreLocations         []MoreLocations      `json:"moreLocations" bson:"moreLocations"`
	BookingNewType        string               `json:"bookingNewType" bson:"bookingNewType"`
	Notes                 *string              `json:"notes,omitempty" bson:"notes,omitempty"`
	IsGateCode            *string              `json:"isGateCode,omitempty" bson:"isGateCode,omitempty"`
	IsMulitpleDays        *IsMulitpleDays      `json:"isMulitpleDays,omitempty" bson:"isMulitpleDays,omitempty"`
	BusinessInformation   *BusinessInformation `json:"businessInformation,omitempty" bson:"businessInformation,omitempty"`
	CustomerInformation   *CustomerInformation `json:"customerInformation,omitempty" bson:"busincustomerInformationessInformation,omitempty"`
}

type NonPackage struct {
	NoOfVehicles     *int64  `json:"noOfVehicles,omitempty" bson:"noOfVehicles,omitempty"`
	NoOfSUVs         *int64  `json:"noOfSUVs,omitempty" bson:"noOfSUVs,omitempty"`
	NoOfLuvs         *int64  `json:"noOfLuvs,omitempty" bson:"noOfLuvs,omitempty"`
	NoOfGuards       int64   `json:"noOfGuards" bson:"noOfGuards"`
	VehiclesType     string  `json:"vehicleType" bson:"vehicleType"`
	AllotedTimeInHrs float64 `json:"allotedTimeInHrs" bson:"allotedTimeInHrs"`
}

type Package struct {
	NoOfGuards       int64   `json:"noOfGuards" bson:"noOfGuards"`
	AllotedTimeInHrs int64   `json:"allotedTimeInHrs" bson:"allotedTimeInHrs"`
	VehicleType      *string `json:"vehicleType" bson:"vehicleType"`
	Name             string  `json:"name" bson:"name"`
}

type MoreLocations struct {
	Coordinates       []float64 `json:"coordinates" bson:"coordinates"`
	Type              string    `json:"type" bson:"type"`
	Address           string    `json:"address" bson:"siteAddress"`
	StayTimeInMinutes int64     `json:"stayTimeInMinutes" bson:"stayTimeInMinutes"`
}

type GuardAdminChannelUnreadCounts struct {
	AdminUnreadCounts         int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	GuardUnreadCounts         int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	AdminLocationUnreadCounts int64 `json:"adminLocationUnreadCounts" bson:"adminLocationUnreadCounts"`
}

type CustomerGuardChannelUnreadCounts struct {
	GuardUnreadCounts    int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type CustomerAdminChannelUnreadCounts struct {
	AdminUnreadCounts    int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type StreamChannelIds struct {
	CustomerAdminChannelId string `json:"customerAdminChannelId" bson:"customerAdminChannelId"`
	GuardAdminChannelId    string `json:"guardAdminChannelId" bson:"guardAdminChannelId"`
	CustomerGuardChannelId string `json:"customerGuardChannelId" bson:"customerGuardChannelId"`
}

type GuardLocationToPickupLocationPolylines struct {
	GuardId   primitive.ObjectID `json:"guardId" bson:"guardId"`
	GuardRole string             `json:"guardRole" bson:"guardRole"`
	Polylines []Polylines        `json:"polylines" bson:"polylines"`
}

type Polylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type GuardCurrentLocation struct {
	GuardId                      primitive.ObjectID `json:"guardId" bson:"guardId"`
	GuardRole                    string             `json:"guardRole" bson:"guardId"`
	Coordinates                  []float64          `json:"coordinates" bson:"coordinates"`
	Type                         string             `json:"type" bson:"type"`
	RemainingDistanceInKm        *float64           `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	Heading                      *float64           `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardLastLocationUpdatedTime *time.Time         `json:"guardLastLocationUpdatedTime,omitempty" bson:"guardLastLocationUpdatedTime,omitempty"`
}

type SecurityRideShareLocation struct {
	VehiclesType string      `json:"vehiclesType" bson:"vehiclesType"`
	DressCode    DressCode   `json:"dressCode" bson:"dressCode"`
	PickUp       PickUp      `json:"pickUp"`
	Drop         Drop        `json:"drop"`
	Polylines    []PolyLines `json:"polylines"`
}

type PickUp struct {
	Coordinates   []float64 `json:"coordinates" bson:"coordinates"`
	Type          string    `json:"type" vson:"type"`
	PickupAddress string    `json:"pickupAddress" vson:"pickupAddress"`
}

type Drop struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	DropAddress string    `json:"dropAddress"`
}

type CustomerInfo struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Name        string             `json:"name"`
	Email       string             `json:"email"`
	Image       string             `json:"image"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type VehicleInfo struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	AssetNumber string             `json:"assetNumber" bson:"assetNumber"`
	Image       string             `json:"image" bson:"image"`
	Name        string             `json:"name" bson:"name"`
	Role        string             `json:"role" bson:"role"`
}

type OnSiteLocation struct {
	DressCode                    DressCode                 `json:"dressCode" bson:"dressCode"`
	NoOfGuards                   int64                     `json:"noOfGuards" bson:"noOfGuards"`
	NoOfVehicles                 *int64                    `json:"noOfVehicles,omitempty" bson:"noOfVehicles,omitempty"`
	NoOfSUVs                     *int64                    `json:"noOfSUVs,omitempty" bson:"noOfSUVs,omitempty"`
	NoOfLuvs                     *int64                    `json:"noOfLUVs,omitempty" bson:"noOfLUVs,omitempty"`
	VehicleType                  string                    `json:"vehicleType" bson:"vehicleType"`
	BusinessInformation          *BusinessInformation      `json:"businessInformation,omitempty" bson:"businessInformation,omitempty"`
	CustomerInformation          *CustomerInformation      `json:"customerInformation,omitempty" bson:"customerInformation,omitempty"`
	BookingNewType               string                    `json:"bookingNewType" bson:"bookingNewType"`
	IsGateCode                   *string                   `json:"isGateCode,omitempty" bson:"isGateCode,omitempty"`
	Notes                        *string                   `json:"notes,omitempty" bson:"notes,omitempty"`
	GuardsRoleAndResponsiblities *string                   `json:"guardsRoleAndResponsiblities,omitempty" bson:"guardsRoleAndResponsiblities,omitempty"`
	NeededHours                  int64                     `json:"neededHours" bson:"neededHours"`
	IsMulitpleDays               IsMulitpleDays            `json:"isMulitpleDays" bson:"isMulitpleDays"`
	WillNeedPatrolServices       bool                      `json:"willNeedPatrolServices" bson:"willNeedPatrolServices"`
	Site                         SiteAddress               `json:"site" bson:"site"`
	WillGuardLeaveProperty       WillGuardLeavePropertyRes `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
	Polylines                    []PolyLines               `json:"polyLines" bson:"polyLines"`
}

type CustomerInformation struct {
	FirstName            string      `json:"firstName" bson:"firstName"`
	LastName             string      `json:"lastName" bson:"lastName"`
	Email                string      `json:"email" bson:"email"`
	StreetAddress        string      `json:"streetAddress" bson:"streetAddress"`
	PhoneNumber          PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	SecondaryPhoneNumber PhoneNumber `json:"secondaryPhoneNumber" bson:"secondaryPhoneNumber"`
}

type DressCode struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type BusinessInformation struct {
	Name               string             `json:"name" bson:"name"`
	Email              string             `json:"email" bson:"email"`
	ContactInformation ContactInformation `json:"contactInformation" bson:"contactInformation"`
	Business           BusinessBookingDto `json:"business" bson:"business"`
}

type ContactInformation struct {
	FirstName   string      `json:"firstName" bson:"firstName"`
	LastName    string      `json:"lastName" bson:"lastName"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
}

type BusinessBookingDto struct {
	Type string `json:"type" bson:"type"`
	// Price float64 `json:"price" bson:"price"`
}

type IsMulitpleDays struct {
	Status                bool       `json:"status" bson:"status"`
	ArrivalTime           *time.Time `json:"arrivalTime,omitempty" bson:"arrivalTime,omitempty"`
	ArrivalTimeForEachDay *time.Time `json:"arrivalTimeForEachDay,omitempty"  bson:"arrivalTimeForEachDay,omitempty"`
	EndTimeForEachDay     *time.Time `json:"endTimeForEachDay,omitempty"  bson:"endTimeForEachDay,omitempty"`
	FromDate              *time.Time `json:"fromDate,omitempty" bson:"fromDate,omitempty"`
	ToDate                *time.Time `json:"toDate,omitempty" bson:"toDate,omitempty"`
	DateTime              *time.Time `json:"dateTime,omitempty" bson:"dateTime,omitempty"`
}

type SiteAddress struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	SiteAddress string    `json:"siteAddress" vson:"siteAddress"`
}

type PolyLines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type WillGuardLeavePropertyRes struct {
	Status         bool                 `json:"status"`
	OtherLocations *[]OtherLocationsRes `json:"otherLocations,omitempty"`
}

type OtherLocationsRes struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	Address     string    `json:"address" vson:"siteAddress"`
}

type SecurityGuardDetails struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	Email       string             `json:"email" bson:"email"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Role        string             `json:"role" bson:"role"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	Number      string `json:"number" bson:"number"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
}

type AddnewRouteReqDto struct {
	ChannelId string      `json:"channelId" bson:"channelId"`
	PolyLines []PolyLines `json:"polyLines" bson:"polyLines"`
}

type AddnewRouteResDto struct {
	Status  bool               `json:"status"`
	Message string             `json:"message"`
	Id      primitive.ObjectID `json:"id"`
}
