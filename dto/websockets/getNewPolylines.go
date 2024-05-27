package websockets

type NewPolylinesServerToClientDto struct {
	GuardLocationToPickupLocationPolylines []GuardLocationToPickupLocationPolylines `json:"guardLocationToPickupLocationPolylines" bson:"guardLocationToPickupLocationPolylines"`
}

type GuardLocationToPickupLocationPolylines struct {
	Lat float64 `json:"lat" bson:"lat"`
	Lng float64 `json:"lng" bson:"lng"`
}
