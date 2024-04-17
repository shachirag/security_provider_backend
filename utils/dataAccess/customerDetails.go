package dataAccess

import (
	"context"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func FetchCustomerDetails(customerIDs []primitive.ObjectID) (map[primitive.ObjectID]entity.CustomerEntity, error) {
	customerDetails := make(map[primitive.ObjectID]entity.CustomerEntity)

	if len(customerIDs) > 0 {
		customerFilter := bson.M{"_id": bson.M{"$in": customerIDs}}
		customerCur, err := database.GetCollection("customer").Find(ctx, customerFilter)
		if err != nil {
			return nil, err
		}
		defer customerCur.Close(ctx)

		for customerCur.Next(ctx) {
			var customer entity.CustomerEntity
			err := customerCur.Decode(&customer)
			if err != nil {
				return nil, err
			}
			customerDetails[customer.Id] = customer
		}
	}

	return customerDetails, nil
}
