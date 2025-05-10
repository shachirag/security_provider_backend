package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingEntity struct {
	Id                                     primitive.ObjectID                        `json:"id" bson:"_id"`
	CustomerId                             primitive.ObjectID                        `json:"customerId" bson:"customerId"`
	Type                                   string                                    `json:"type" bson:"type"`
	Status                                 string                                    `json:"status" bson:"status"`
	PaymentStatus                          string                                    `json:"paymentStatus" bson:"paymentStatus"`
	Reason                                 string                                    `json:"reason" bson:"reason"`
	BookingId                              string                                    `json:"bookingId" bson:"bookingId"`
	BookingGroupId                         *string                                   `json:"bookingGroupId,omitempty" bson:"bookingGroupId,omitempty"`
	Price                                  Price                                     `json:"price" bson:"price"`
	IsDeleted                              bool                                      `json:"isDeleted" bson:"isDeleted"`
	GuardType                              string                                    `json:"guardType" bson:"guardType"`
	GuardOverTimePrice                     float64                                   `json:"guardOverTimePrice" bson:"guardOverTimePrice"`
	DateTime                               *time.Time                                `json:"dateTime,omitempty" bson:"dateTime,omitempty"`
	Otp                                    string                                    `json:"otp" bson:"otp"`
	GuardVechileInformation                *GuardVechileInformation                  `json:"guardVechileInformation,omitempty" bson:"guardVechileInformation,omitempty"`
	SubType                                *string                                   `json:"subType,omitempty" bson:"subType,omitempty"`
	Location                               *Locations                                `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation                         *OnSiteLocation                           `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                              *Entourage                                `json:"entourage,omitempty" bson:"entourage,omitempty"`
	CancelBy                               *CancelBy                                 `json:"cancelBy,omitempty" bson:"cancelBy,omitempty"`
	OngoingStatus                          string                                    `json:"ongoingStatus" bson:"ongoingStatus"`
	CompletedBookingDateTime               *time.Time                                `json:"completedBookingDateTime,omitempty" bson:"completedBookingDateTime,omitempty"`
	CreatedAt                              time.Time                                 `json:"createdAt" bson:"createdAt"`
	UpdatedAt                              time.Time                                 `json:"updatedAt" bson:"updatedAt"`
	GuardLocationToPickupLocationPolylines *[]GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines,omitempty" bson:"guardLocationToPickupLocationPolylines,omitempty"`
	GuardCurrentLocation                   *[]GuardCurrentLocation                   `json:"guardCurrentLocation,omitempty" bson:"guardCurrentLocation,omitempty"`
	StreamChannelIds                       *StreamChannelIds                         `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardNearByNotificationSent            bool                                      `json:"guardNearByNotificationSent" bson:"guardNearByNotificationSent"`
	GuardNearDestinationNotificationSent   bool                                      `json:"guardNearDestinationNotificationSent" bson:"guardNearDestinationNotificationSent"`
	Assist                                 *Assist                                   `json:"assist,omitempty" bson:"assist,omitempty"`
	Emergency                              *[]Emergency                              `json:"emergency,omitempty" bson:"emergency,omitempty"`
	BookingTimerMain                       *BookingTimerMain                         `json:"bookingTimerMain,omitempty" bson:"bookingTimerMain,omitempty"`
	Payments                               *Payments                                 `json:"payments,omitempty" bson:"payments,omitempty"`
}

type Payments struct {
	PaymentIntentId       string    `json:"paymentIntentId" bson:"paymentIntentId"`
	GuardAmount           float64   `json:"guardAmount" bson:"guardAmount"`
	TotalAmount           float64   `json:"totalAmount" bson:"totalAmount"`
	GuardAmountTransferId string    `json:"guardAmountTransferId" bson:"guardAmountTransferId"`
	TransferCreatedAt     time.Time `json:"transferCreatedAt" bson:"transferCreatedAt"`
}

type BookingTimerMain struct {
	IsCustomerGivePermissionToEndTrip bool      `json:"isCustomerGivePermissionToEndTrip" bson:"isCustomerGivePermissionToEndTrip"`
	StartTime                         time.Time `json:"startTime" bson:"startTime"`
	EndTime                           time.Time `json:"endTime" bson:"endTime"`
	Status                            string    `json:"status" bson:"status"`
	// TotalAllotedHoursInHrs            int64       `json:"totalAllotedHoursInHrs" bson:"totalAllotedHoursInHrs"`
	ExtraTimer *ExtraTimer `json:"extraTimer,omitempty" bson:"extraTimer,omitempty"`
}

type ExtraTimer struct {
	StartTime                time.Time `json:"startTime" bson:"startTime"`
	EndTime                  time.Time `json:"endTime" bson:"endTime"`
	ExtraTimeInMinutes       int64     `json:"extraTimeInMinutes" bson:"extraTimeInMinutes"`
	Status                   string    `json:"status" bson:"status"`
	PaymemtStatus            string    `json:"paymentStatus" bson:"paymentStatus"`
	TotalPriceAfterExtraTime float64   `json:"totalPriceAfterExtraTime" bson:"totalPriceAfterExtraTime"`
}

type DressCode struct {
	Name  string `json:"name" bson:"name"`
	Image string `json:"image" bson:"image"`
}

type BusinessInformation struct {
	Name               string                `json:"name" bson:"name"`
	Email              string                `json:"email" bson:"email"`
	Business           BusinessBookingEntity `json:"business" bson:"business"`
	ContactInformation ContactInformation    `json:"contactInformation" bson:"contactInformation"`
}

type ContactInformation struct {
	FirstName   string      `json:"firstName" bson:"firstName"`
	LastName    string      `json:"lastName" bson:"lastName"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
}

type BusinessBookingEntity struct {
	Name string `json:"name" bson:"name"`
	// Price float64 `json:"price" bson:"price"`
}

type Emergency struct {
	Id              primitive.ObjectID `json:"id" bson:"id"`
	IsAlertActive   bool               `json:"isAlertActive" bson:"isAlertActive"`
	Status          string             `json:"status" bson:"status"`
	EmergencyName   string             `json:"emergencyName" bson:"emergencyName"`
	IsAdminClickOk  bool               `json:"isAdminClickOk" bson:"isAdminClickOk"`
	CurrentLocation CurrentLocation    `json:"currentLocation" bson:"currentLocation"`
}

type CurrentLocation struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Address     string    `json:"address" bson:"address"`
}

type Assist struct {
	TimerOtp      string  `json:"timerOtp" bson:"timerOtp"`
	Status        string  `json:"status" bson:"status"`
	PaymentStatus string  `json:"paymentStatus" bson:"paymentStatus"`
	TotalMinutes  int64   `json:"totalMinutes" bson:"totalMinutes"`
	TotalCost     float64 `json:"totalCost" bson:"totalCost"`
	Timer         []Timer `json:"timer" bson:"timer"`
}

type Timer struct {
	StartTime time.Time  `json:"startTime" bson:"startTime"`
	EndTime   *time.Time `json:"endTime,omitempty" bson:"endTime,omitempty"`
	Minutes   int64      `json:"minutes" bson:"minutes"`
}

type StreamChannelIds struct {
	CustomerAdminChannel CustomerAdminChannel `json:"customerAdminChannel" bson:"customerAdminChannel"`
	GuardAdminChannel    GuardAdminChannel    `json:"guardAdminChannel" bson:"guardAdminChannel"`
	CustomerGuardChannel CustomerGuardChannel `json:"customerGuardChannel" bson:"customerGuardChannel"`
}

type CustomerAdminChannel struct {
	CustomerAdminChannelId string `json:"customerAdminChannelId" bson:"customerAdminChannelId"`
	CustomerUnreadCounts   int64  `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
	AdminUnreadCounts      int64  `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
}

type GuardAdminChannel struct {
	GuardAdminChannelId            string `json:"guardAdminChannelId" bson:"guardAdminChannelId"`
	AdminUnreadCounts              int64  `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	GuardUnreadCounts              int64  `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	AdminTotalUnreadLocationCounts *int32 `json:"adminLocationUnreadCounts,omitempty" bson:"adminLocationUnreadCounts,omitempty"`
}

type CustomerGuardChannel struct {
	CustomerGuardChannelId string `json:"customerGuardChannelId" bson:"customerGuardChannelId"`
	CustomerUnreadCounts   int64  `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
	GuardUnreadCounts      int64  `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
}

type CancelBy struct {
	Id       primitive.ObjectID `json:"id" bson:"id"`
	Type     string             `json:"type" bson:"type"`
	Reason   string             `json:"reason" bson:"reason"`
	CancelOn time.Time          `json:"cancelOn" bson:"cancelOn"`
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
	GuardRole                    string             `json:"guardRole" bson:"guardRole"`
	Coordinates                  []float64          `json:"coordinates" bson:"coordinates"`
	Type                         string             `json:"type" bson:"type"`
	RemainingDistanceInKm        *float64           `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	Heading                      *float64           `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardLastLocationUpdatedTime *time.Time         `json:"guardLastLocationUpdatedTime,omitempty" bson:"guardLastLocationUpdatedTime,omitempty"`
}

type OnSiteLocation struct {
	BookingNewType               string                 `json:"bookingNewType" bson:"bookingNewType"`
	IsGateCode                   *string                `json:"isGateCode,omitempty" bson:"isGateCode,omitempty"`
	Notes                        *string                `json:"notes,omitempty" bson:"notes,omitempty"`
	DressCode                    DressCode              `json:"dressCode" bson:"dressCode"`
	NoOfVehicles                 *int64                 `json:"noOfVehicles,omitempty" bson:"noOfVehicles,omitempty"`
	NoOfSUVs                     *int64                 `json:"noOfSUVs,omitempty" bson:"noOfSUVs,omitempty"`
	NoOfLuvs                     *int64                 `json:"noOfLuvs,omitempty" bson:"noOfLuvs,omitempty"`
	NoOfGuards                   int64                  `json:"noOfGuards" bson:"noOfGuards"`
	VehiclesType                 string                 `json:"vehiclesType" bson:"vehiclesType"`
	BusinessInformation          *BusinessInformation   `json:"businessInformation,omitempty" bson:"businessInformation,omitempty"`
	CustomerInformation          *CustomerInformation   `json:"customerInformation,omitempty" bson:"customerInformation,omitempty"`
	GuardsRoleAndResponsiblities *string                `json:"guardsRoleAndResponsiblities,omitempty" bson:"guardsRoleAndResponsiblities,omitempty"`
	NeededHours                  int64                  `json:"neededHours" bson:"neededHours"`
	IsMulitpleDays               IsMulitpleDays         `json:"isMulitpleDays" bson:"isMulitpleDays"`
	WillNeedPatrolServices       bool                   `json:"willNeedPatrolServices" bson:"willNeedPatrolServices"`
	Site                         Site                   `json:"site" bson:"site"`
	WillGuardLeaveProperty       WillGuardLeaveProperty `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
	PolyLines                    []PolyLines            `json:"polyLines" bson:"polyLines"`
	DistanceInKm                 float64                `json:"distanceInKm" bson:"distanceInKm"`
	DurationInMint               float64                `json:"durationInMint" bson:"durationInMint"`
}

type CustomerInformation struct {
	FirstName            string      `json:"firstName" bson:"firstName"`
	LastName             string      `json:"lastName" bson:"lastName"`
	Email                string      `json:"email" bson:"email"`
	StreetAddress        string      `json:"streetAddress" bson:"streetAddress"`
	PhoneNumber          PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	SecondaryPhoneNumber PhoneNumber `json:"secondaryPhoneNumber" bson:"secondaryPhoneNumber"`
}

type Entourage struct {
	DressCode             DressCode                     `json:"dressCode" bson:"dressCode"`
	CustomerInformation   *CustomerInformation          `json:"customerInformation,omitempty" bson:"customerInformation,omitempty"`
	BusinessInformation   *BusinessInformationEntourage `json:"businessInformation,omitempty" bson:"businessInformation,omitempty"`
	BookingNewType        string                        `json:"bookingNewType" bson:"bookingNewType"`
	IsGateCode            *string                       `json:"isGateCode,omitempty" bson:"isGateCode,omitempty"`
	Notes                 *string                       `json:"notes,omitempty" bson:"notes,omitempty"`
	IsMoreThanOneLocation bool                          `json:"isMoreThanOneLocation" bson:"isMoreThanOneLocation"`
	PolyLines             []PolyLines                   `json:"polyLines" bson:"polyLines"`
	MoreLocations         []MoreLocations               `json:"moreLocations" bson:"moreLocations"`
	IsMulitpleDays        *IsMulitpleDays               `json:"isMulitpleDays,omitempty" bson:"isMulitpleDays,omitempty"`
}

type BusinessInformationEntourage struct {
	Name               string                `json:"name" bson:"name"`
	Email              string                `json:"email" bson:"email"`
	Business           BusinessBookingEntity `json:"business" bson:"business"`
	ContactInformation ContactInformation    `json:"contactInformation" bson:"contactInformation"`
}

type EntouragePrice struct {
	Package        *Package       `json:"package,omitempty" bson:"package"`
	NonPackage     *NonPackage    `json:"nonPackage,omitempty"  bson:"nonPackage,omitempty"`
	CompanyVehicle CompanyVehicle `json:"companyVehicle" bson:"companyVehicle"`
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
	Id               primitive.ObjectID `json:"id" bson:"id"`
	Name             string             `json:"name" bson:"name"`
	AllotedTimeInHrs int64              `json:"allotedTimeInHrs" bson:"allotedTimeInHrs"`
	GuardsAssigned   int64              `json:"guardsAssigned" bson:"guardsAssigned"`
	PackageCharge    float64            `json:"packageCharge" bson:"packageCharge"`
	// OvertimeChargesPerHour *float64 `json:"overtimeChargesPerHour,omitempty" bson:"overtimeChargesPerHour,omitempty"`
}

type CompanyVehicle struct {
	NeedCompanyVehicle bool     `json:"needCompanyVehicle" bson:"needCompanyVehicle"`
	VehicleName        *string  `json:"vehicleName,omitempty" bson:"vehicleName,omitempty"`
	AddionalCharges    *float64 `json:"addionalCharges,omitempty" bson:"addionalCharges,omitempty"`
}

type MoreLocations struct {
	Coordinates       []float64 `json:"coordinates" bson:"coordinates"`
	Type              string    `json:"type" bson:"type"`
	Address           string    `json:"address" bson:"siteAddress"`
	StayTimeInMinutes int64     `json:"stayTimeInMinutes" bson:"stayTimeInMinutes"`
}

type IsMulitpleDays struct {
	Status                bool       `json:"status" bson:"status"`
	ArrivalTime           *time.Time `json:"arrivalTime,omitempty" bson:"arrivalTime,omitempty"`
	ArrivalTimeForEachDay *time.Time `json:"arrivalTimeForEachDay,omitempty"  bson:"arrivalTimeForEachDay,omitempty"`
	EndTimeForEachDay     *time.Time `json:"endTimeForEachDay,omitempty"  bson:"endTimeForEachDay,omitempty"`
	FromDate              *time.Time `json:"fromDate,omitempty" bson:"fromDate,omitempty"`
	ToDate                *time.Time `json:"toDate,omitempty" bson:"toDate,omitempty"`
}

type WillGuardLeaveProperty struct {
	Status         bool              `json:"status" bson:"status"`
	OtherLocations *[]OtherLocations `json:"otherLocations,omitempty" bson:"otherLocations,omitempty"`
}

type OtherLocations struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Address     string    `json:"address" bson:"siteAddress"`
}

type Site struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	SiteAddress string    `json:"siteAddress" bson:"siteAddress"`
}

type Locations struct {
	VehiclesType   string      `json:"vehicleType" bson:"vehicleType"`
	DressCode      DressCode   `json:"dressCode" bson:"dressCode"`
	PickUp         PickUp      `json:"pickUp" bson:"pickUp"`
	Drop           Drop        `json:"drop" bson:"drop"`
	DistanceInKm   float64     `json:"distanceInKm" bson:"distanceInKm"`
	DurationInMint int64       `json:"durationInMint" bson:"durationInMint"`
	PolyLines      []PolyLines `json:"polyLines" bson:"polyLines"`
}

type PolyLines struct {
	Id       primitive.ObjectID `json:"id" bson:"id"`
	Status   bool               `json:"status" bson:"status"`
	PolyLine []PolyLine         `json:"polyLine" bson:"polyLine"`
}

type PickUp struct {
	Coordinates   []float64 `json:"coordinates" bson:"coordinates"`
	Type          string    `json:"type" bson:"type"`
	PickupAddress string    `json:"pickupAddress" bson:"pickupAddress"`
}

type Drop struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	DropAddress string    `json:"dropAddress"`
}

type LocationPoint struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Add         string    `json:"add" bson:"add"`
}

type GuardVechileInformation struct {
	Guards   []Guards   `json:"guards" bson:"guards"`
	Vehicles []Vehicles `json:"vehicles" bson:"vehicles"`
}

type Guards struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Role        string             `json:"role" bson:"role"`
	FirstName   string             `json:"firstName" bson:"firstName"`
	LastName    string             `json:"lastName" bson:"lastName"`
	Image       string             `json:"image" bson:"image"`
	Email       string             `json:"email" bson:"email"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type Vehicles struct {
	Id          primitive.ObjectID `json:"id" bson:"id"`
	Image       string             `json:"image" bson:"image"`
	AssetNumber string             `json:"assetNumber" bson:"assetNumber"`
	Role        string             `json:"role" bson:"role"`
	Name        string             `json:"name" bson:"name"`
}

type Price struct {
	DurationPrice      *DurationPrice  `json:"durationPrice,omitempty" bson:"durationPrice,omitempty"`
	DistancePrice      *DistancePrice  `json:"distancePrice,omitempty" bson:"distancePrice,omitempty"`
	PatrolServicePrice *float64        `json:"patrolServicePrice,omitempty" bson:"patrolServicePrice,omitempty"`
	SubTotal           float64         `json:"subTotal" bson:"subTotal"`
	MichTax            float64         `json:"michTax" bson:"michTax"`
	FedTax             float64         `json:"fedTax" bson:"fedTax"`
	TotalTaxes         float64         `json:"totalTaxes" bson:"totalTaxes"`
	TotalAmount        float64         `json:"totalAmount" bson:"totalAmount"`
	Entourage          *EntouragePrice `json:"entouragePrice,omitempty" bson:"entouragePrice,omitempty"`
}

type DurationPrice struct {
	DurationInHour int64   `json:"durationInHour" bson:"durationInHour"`
	Price          float64 `json:"price" bson:"price"`
}
type DistancePrice struct {
	DistanceInKm float64 `json:"distanceInKm" bson:"distanceInKm"`
	Price        float64 `json:"price" bson:"price"`
}

type HowMuchTime struct {
	Hour  int64   `json:"hour" bson:"hour"`
	Price float64 `json:"price" bson:"price"`
}

type PolyLine struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}
