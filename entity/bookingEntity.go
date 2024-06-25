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
	Price                                  Price                                     `json:"price" bson:"price"`
	GuardType                              string                                    `json:"guardType" bson:"guardType"`
	DateTime                               time.Time                                 `json:"dateTime" bson:"dateTime"`
	Otp                                    string                                    `json:"otp" bson:"otp"`
	GuardVechileInformation                *GuardVechileInformation                  `json:"guardVechileInformation,omitempty" bson:"guardVechileInformation,omitempty"`
	SubType                                *string                                   `json:"subType,omitempty" bson:"subType,omitempty"`
	Location                               *Locations                                `json:"location,omitempty" bson:"location,omitempty"`
	OnSiteLocation                         *OnSiteLocation                           `json:"onSiteLocation,omitempty" bson:"onSiteLocation,omitempty"`
	CancelBy                               *CancelBy                                 `json:"cancelBy,omitempty" bson:"cancelBy,omitempty"`
	OngoingStatus                          string                                    `json:"ongoingStatus" bson:"ongoingStatus"`
	CompletedBookingDateTime               *time.Time                                `json:"completedBookingDateTime,omitempty" bson:"completedBookingDateTime,omitempty"`
	CreatedAt                              time.Time                                 `json:"createdAt" bson:"createdAt"`
	UpdatedAt                              time.Time                                 `json:"updatedAt" bson:"updatedAt"`
	Chat                                   Chat                                      `json:"chat" bson:"chat"`
	GuardLocationToPickupLocationPolylines *[]GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines,omitempty" bson:"guardLocationToPickupLocationPolylines,omitempty"`
	RemainingDistanceInKm                  *float64                                  `json:"remainingDistanceInKm,omitempty" bson:"remainingDistanceInKm,omitempty"`
	Heading                                *float64                                  `json:"heading,omitempty" bson:"heading,omitempty"`
	GuardCurrentLocation                   *GuardCurrentLocation                     `json:"guardCurrentLocation,omitempty" bson:"guardCurrentLocation,omitempty"`
}

type CancelBy struct {
	Id       primitive.ObjectID `json:"id" bson:"id"`
	Type     string             `json:"type" bson:"type"`
	Reason   string             `json:"reason" bson:"reason"`
	CancelOn time.Time          `json:"cancelOn" bson:"cancelOn"`
}

type GuardLocationToPickupLocationPolylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}

type GuardCurrentLocation struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
}

type Chat struct {
	CustomerGuardChatRoom *CustomerGuardChatRoom `json:"customerGuardChatRoom,omitempty" bson:"customerGuardChatRoom,omitempty"`
	CustomerAdminChatRoom *CustomerAdminChatRoom `json:"customerAdminChatRoom,omitempty" bson:"customerAdminChatRoom,omitempty"`
	GuardAdminChatRoom    *GuardAdminChatRoom    `json:"guardAdminChatRoom,omitempty" bson:"guardAdminChatRoom,omitempty"`
}

type GuardAdminChatRoom struct {
	Messages                   []GuardAdminChatRoomMessages `json:"messages" bson:"messages"`
	GuardTotalUnreadMessaegs   int32                        `json:"guardTotalUnreadMessages" bson:"guardTotalUnreadMessages"`
	AdminTotalUnreadMessaegs   int32                        `json:"adminTotalUnreadMessages" bson:"adminTotalUnreadMessages"`
	GuardPendingMessaegs       int32                        `json:"guardPendingMessaegs" bson:"guardPendingMessaegs"`
	AdminPendingMessaegs       int32                        `json:"adminPendingMessaegs" bson:"adminPendingMessaegs"`
	AdminTotalPendingLocations int32                        `json:"adminTotalPendingLocations" bson:"adminTotalPendingLocations"`
	AdminTotalUnreadLocations  int32                        `json:"adminTotalUnreadLocations" bson:"adminTotalUnreadLocations"`
	GuardTotalUnreadLocations  int32                        `json:"guardTotalUnreadLocations" bson:"guardTotalUnreadLocations"`
	GuardTotalPendingLocations int32                        `json:"guardTotalPendingLocations" bson:"guardTotalPendingLocations"`
}

type CustomerAdminChatRoom struct {
	Messages                    []CustomerAdminChatRoomMessages `json:"messages" bson:"messages"`
	CustomerTotalUnreadMessaegs int32                           `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
	CustomerPendingMessaegs     int32                           `json:"customerPendingMessaegs" bson:"customerPendingMessaegs"`
	AdminPendingMessaegs        int32                           `json:"adminPendingMessaegs" bson:"adminPendingMessaegs"`
	AdminTotalUnreadMessaegs    int32                           `json:"adminTotalUnreadMessages" bson:"adminTotalUnreadMessages"`
}

type GuardAdminChatRoomMessages struct {
	Id        primitive.ObjectID `json:"id"`
	Type      string             `json:"type" bson:"type"`
	Message   string             `json:"message" bson:"message"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	SendBy    SendBy             `json:"sendBy" bson:"sendBy"`
	SendTo    SendTo             `json:"sendTo" bson:"sendTo"`
}

type CustomerAdminChatRoomMessages struct {
	Id        primitive.ObjectID `json:"id"`
	Type      string             `json:"type" bson:"type"`
	Message   string             `json:"message" bson:"message"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	SendBy    SendBy             `json:"sendBy" bson:"sendBy"`
	SendTo    SendTo             `json:"sendTo" bson:"sendTo"`
}

type CustomerGuardChatRoom struct {
	Messages                    []CustomerGuardChatRoomMessages `json:"messages" bson:"messages"`
	CustomerTotalUnreadMessaegs int32                           `json:"customerTotalUnreadMessages" bson:"customerTotalUnreadMessages"`
	CustomerPendingMessaegs     int32                           `json:"customerPendingMessaegs" bson:"customerPendingMessaegs"`
	GuardTotalUnreadMessaegs    int32                           `json:"guardTotalUnreadMessages" bson:"guardTotalUnreadMessages"`
	GuardPendingMessaegs        int32                           `json:"guardPendingMessaegs" bson:"guardPendingMessaegs"`
}

type CustomerGuardChatRoomMessages struct {
	Id        primitive.ObjectID `json:"id"`
	Type      string             `json:"type" bson:"type"`
	Message   string             `json:"message" bson:"message"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	SendBy    SendBy             `json:"sendBy" bson:"sendBy"`
	SendTo    SendTo             `json:"sendTo" bson:"sendTo"`
}

type SendBy struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Role string             `json:"role" bson:"role"`
}

type SendTo struct {
	Id     primitive.ObjectID `json:"id" bson:"id"`
	Role   string             `json:"role" bson:"role"`
	Status string             `json:"status" bson:"status"`
}

type OnSiteLocation struct {
	Site                   Site                   `json:"site" bson:"site"`
	WillGuardLeaveProperty WillGuardLeaveProperty `json:"willGuardLeaveProperty" bson:"willGuardLeaveProperty"`
	DistanceInKm           float64                `json:"distanceInKm" bson:"distanceInKm"`
	DurationInMint         float64                `json:"durationInMint" bson:"durationInMint"`
	PolyLine               []PolyLine             `json:"polyLine" bson:"polyLine"`
}

type WillGuardLeaveProperty struct {
	Status         bool              `json:"status" bson:"status"`
	OtherLocations *[]OtherLocations `json:"otherLocations,omitempty" bson:"otherLocations,omitempty"`
}

type OtherLocations struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	Address     string    `json:"address" vson:"siteAddress"`
}

type Site struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" vson:"type"`
	SiteAddress string    `json:"siteAddress" vson:"siteAddress"`
}

type Locations struct {
	PickUp         PickUp     `json:"pickUp"`
	Drop           Drop       `json:"drop"`
	DistanceInKm   float64    `json:"distanceInKm"`
	DurationInMint int64      `json:"durationInMint"`
	PolyLine       []PolyLine `json:"polyLine"`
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

type LocationPoint struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Type        string    `json:"type" bson:"type"`
	Add         string    `json:"add" bson:"add"`
}

type GuardVechileInformation struct {
	GuardId   primitive.ObjectID `json:"guardId" bson:"guardId"`
	VehicleId primitive.ObjectID `json:"vehicleId" bson:"vehicleId"`
}

type Price struct {
	DurationPrice *DurationPrice `json:"durationPrice,omitempty" bson:"durationPrice,omitempty"`
	DistancePrice *DistancePrice `json:"distancePrice,omitempty" bson:"distancePrice,omitempty"`
	TotalAmount   float64        `json:"totalAmount" bson:"totalAmount"`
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
