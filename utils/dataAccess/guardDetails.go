package dataAccess

import (
	"context"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func FetchGuardDetails(ctx context.Context, guardIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.SecurityGuardEntity, error) {
	guardDetails := make(map[primitive.ObjectID]entity.SecurityGuardEntity)
	if len(guardIDs) > 0 {
		guardFilter := bson.M{"_id": bson.M{"$in": guardIDs}}
		guardCur, err := database.GetCollection("securityGuard").Find(ctx, guardFilter)
		if err != nil {
			return nil, err
		}
		defer guardCur.Close(ctx)

		for guardCur.Next(ctx) {
			var guard entity.SecurityGuardEntity
			err := guardCur.Decode(&guard)
			if err != nil {
				return nil, err
			}
			guardDetails[guard.Id] = guard
		}
	}

	return guardDetails, nil
}
