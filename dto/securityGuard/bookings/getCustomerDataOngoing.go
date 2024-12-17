package guardBookings

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BookingGuardResDto struct {
	Status  bool                          `json:"status"`
	Message string                        `json:"message"`
	Data    GetCustomerDataByBookingIdRes `json:"data"`
}

type GetCustomerDataByBookingIdRes struct {
	Id                               primitive.ObjectID               `json:"id" bson:"_id"`
	CustomerId                       primitive.ObjectID               `json:"customerId" bson:"customerId"`
	Name                             string                           `json:"name" bson:"name"`
	Image                            string                           `json:"image" bson:"image"`
	Type                             string                           `json:"type" bson:"type"`
	PhoneNumber                      PhoneNumber                      `json:"phoneNumber" bson:"phoneNumber"`
	SecurityRideShareLocation        *SecurityRideShareLocation       `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation                   *OnSiteLocation                  `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	Entourage                        *Entourage                       `json:"entourage,omitempty" bson:"entourage,omitempty"`
	IsMainGuard                      bool                             `json:"IsMainGuard" bson:"IsMainGuard"`
	Polylines                        []Polylines                      `json:"polylines" bson:"polylines"`
	StreamChannelIds                 *StreamChannelIds                `json:"streamChannelIds,omitempty" bson:"streamChannelIds,omitempty"`
	GuardPhoneNumber                 PhoneNumber                      `json:"guardPhoneNumber" bson:"guardPhoneNumber"`
	AdminNumber                      PhoneNumber                      `json:"adminNumber" bson:"adminNumber"`
	GuardAdminChannelUnreadCounts    GuardAdminChannelUnreadCounts    `json:"guardAdminChannelUnreadCounts" bson:"guardAdminChannelUnreadCounts"`
	CustomerGuardChannelUnreadCounts CustomerGuardChannelUnreadCounts `json:"customerGuardChannelUnreadCounts" bson:"CustomerGuardChannelUnreadCounts"`
	CustomerAdminChannelUnreadCounts CustomerAdminChannelUnreadCounts `json:"customerAdminChannelUnreadCounts" bson:"customerAdminChannelUnreadCounts"`
	Assist                           *AssistData                      `json:"assist,omitempty" bson:"assist,omitempty"`
	Emergency                        *EmergencyData                   `json:"emergency,omitempty" bson:"emergency,omitempty"`
	BookingTimerMain                 *BookingTimerMain                `json:"bookingTimerMain,omitempty" bson:"bookingTimerMain,omitempty"`
}

type BookingTimerMain struct {
	IsCustomerGivePermissionToEndTrip bool      `json:"isCustomerGivePermissionToEndTrip" bson:"isCustomerGivePermissionToEndTrip"`
	StartTime                         time.Time `json:"startTime" bson:"startTime"`
	Status                            string    `json:"status" bson:"status"`
	// TotalAllotedHoursInHrs            int64       `json:"totalAllotedHoursInHrs" bson:"totalAllotedHoursInHrs"`
	ExtraTimer *ExtraTimer `json:"extraTimer,omitempty" bson:"extraTimer,omitempty"`
}

type ExtraTimer struct {
	ExtraTimeInMinutes       int64     `json:"extraTimeInMinutes" bson:"extraTimeInMinutes"`
	StartTime                time.Time `json:"startTime" bson:"startTime"`
	EndTime                  time.Time `json:"endTime" bson:"endTime"`
	Status                   string    `json:"status" bson:"status"`
	PaymemtStatus            string    `json:"paymemtStatus" bson:"paymemtStatus"`
	TotalPriceAfterExtraTime float64   `json:"totalPriceAfterExtraTime" bson:"totalPriceAfterExtraTime"`
}

type EmergencyData struct {
	Id              primitive.ObjectID `json:"id" bson:"id"`
	IsAlertActive   bool               `json:"isAlertActive" bson:"isAlertActive"`
	Status          string             `json:"status" bson:"status"`
	EmergencyName   string             `json:"emergencyName" bson:"emergencyName"`
	IsAdminClickOk  bool               `json:"isAdminClickOk" bson:"isAdminClickOk"`
	CurrentLocation CurrentLocation    `json:"currentLocation" bson:"currentLocation"`
}

type CurrentLocation struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	Address     string    `json:"address" vson:"siteAddress"`
}

type AssistData struct {
	Status             string `json:"status" bson:"status"`
	TotalMinutes       int64  `json:"totalMinutes" bson:"totalMinutes"`
	LastTimerStartTime string `json:"lastTimerStartTime" bson:"lastTimerStartTime"`
}

type GuardAdminChannelUnreadCounts struct {
	AdminUnreadCounts int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	GuardUnreadCounts int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
}

type CustomerGuardChannelUnreadCounts struct {
	GuardUnreadCounts    int64 `json:"guardUnreadCounts" bson:"guardUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type CustomerAdminChannelUnreadCounts struct {
	AdminUnreadCounts    int64 `json:"adminUnreadCounts" bson:"adminUnreadCounts"`
	CustomerUnreadCounts int64 `json:"customerUnreadCounts" bson:"customerUnreadCounts"`
}

type Polylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type PhoneNumber struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	CountryCode string `json:"countryCode" bson:"countryCode"`
	Number      string `json:"number" bson:"number"`
}
