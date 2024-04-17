package dataAccess

import (
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func FetchVehicleDetails(vehicleIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.VehicleEntity, error) {
	vehicleDetails := make(map[primitive.ObjectID]entity.VehicleEntity)

	if len(vehicleIDs) > 0 {
		vehicleFilter := bson.M{"_id": bson.M{"$in": vehicleIDs}}
		vehicleCur, err := database.GetCollection("vehicle").Find(ctx, vehicleFilter)
		if err != nil {
			return nil, err
		}
		defer vehicleCur.Close(ctx)

		for vehicleCur.Next(ctx) {
			var vehicle entity.VehicleEntity
			err := vehicleCur.Decode(&vehicle)
			if err != nil {
				return nil, err
			}
			vehicleDetails[vehicle.Id] = vehicle
		}
	}

	return vehicleDetails, nil
}
