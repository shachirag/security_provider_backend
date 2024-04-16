package websocket

import (
	"context"
	"encoding/json"
	"security_provider_backend/database"
	"security_provider_backend/entity"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigatewaymanagementapi"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func SendWebsocketBookingData(bookingId primitive.ObjectID, isSendToAdmin bool, isSendToGuard bool, isSendToCustomer bool) {
	if bookingId.IsZero() || (!isSendToAdmin && !isSendToGuard && !isSendToCustomer) {
		return
	}

	bookingDto := GetBookingDto(bookingId)
	if bookingDto == nil {
		return
	}
	dataMap := map[string]interface{}{
		"action":  "booking",
		"payload": bookingDto,
	}
	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return
	}
	customerOrGuardIds := []primitive.ObjectID{}
	if isSendToGuard && bookingDto.GuardInformation != nil && !bookingDto.GuardInformation.Id.IsZero() {
		customerOrGuardIds = append(customerOrGuardIds, bookingDto.GuardInformation.Id)
	}
	if isSendToCustomer && !bookingDto.Customer.Id.IsZero() {
		customerOrGuardIds = append(customerOrGuardIds, bookingDto.Customer.Id)
	}
	filter := bson.M{}
	if isSendToAdmin && len(customerOrGuardIds) > 0 {
		filter = bson.M{"$or": []bson.M{
			{"role": "admin"},
			{"roleId": bson.M{"$in": customerOrGuardIds}},
		}}
	} else if isSendToAdmin {
		filter = bson.M{"role": "admin"}
	} else if len(customerOrGuardIds) > 0 {
		filter = bson.M{"roleId": bson.M{"$in": customerOrGuardIds}}
	}

	cur, err := database.GetCollection("websocketConnection").Find(ctx, filter)

	if err == nil {
		defer cur.Close(ctx)
		websocketConnectionEntities := []entity.WebsocketConnectionEntity{}
		err = cur.All(ctx, &websocketConnectionEntities)
		if err == nil && len(websocketConnectionEntities) > 0 {
			for _, ws := range websocketConnectionEntities {
				sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes)
			}
		}
	}

}

func sendConnectionIDToAPIGateway(connectionID string, data *[]byte) {
	input := &apigatewaymanagementapi.PostToConnectionInput{
		ConnectionId: aws.String(connectionID),
		Data:         *data,
	}
	database.GetApiClient().PostToConnection(context.Background(), input)
}
