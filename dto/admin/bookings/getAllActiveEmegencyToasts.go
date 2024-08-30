package bookings

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetAllActiveEmergencyToastsResDto struct {
	Status  bool                          `json:"status"`
	Message string                        `json:"message"`
	Data    []AllActiveEmergencyToastsRes `json:"data"`
}

type AllActiveEmergencyToastsRes struct {
	Id               primitive.ObjectID `json:"id"`
	BookingId        primitive.ObjectID `json:"bookingId"`
	Status           string             `json:"status"`
	EmergencyName    string             `json:"emergencyName"`
	IsAdminClickOk   bool               `json:"isAdminClickOk"`
	IsAlertActive    bool               `json:"isAlertActive"`
	CurrentLocation  CurrentLocation    `json:"currentLocation"`
	GuardInformation GuardInformation   `json:"guardInformation"`
}

type CurrentLocation struct {
	Coordinates []float64 `json:"coordinates"`
	Type        string    `json:"type"`
	Address     string    `json:"address"`
}

type GetUpdateEmergencyToastResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
