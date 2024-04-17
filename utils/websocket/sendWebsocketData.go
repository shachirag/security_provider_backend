package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/entity"
	"strings"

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

	if dataBytes == nil {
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
				err := sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes)
				fmt.Println("73", err)
			}
		}
	}
}

func sendConnectionIDToAPIGateway(connectionID string, data *[]byte) error {
	input := &apigatewaymanagementapi.PostToConnectionInput{
		ConnectionId: aws.String(connectionID),
		Data:         *data,
	}
	_, err := database.GetApiClient().PostToConnection(ctx, input)
	// fmt.Println("92", err)
	if err != nil && strings.Contains(err.Error(), "StatusCode: 410") {
		filter := bson.M{"connectionId": connectionID}
		database.GetCollection("websocketConnection").DeleteOne(ctx, filter)

	}
	// fmt.Println("99", err)
	return err
}

// package websocket

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"security_provider_backend/database"
// 	"security_provider_backend/entity"
// 	"strings"

// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/service/apigatewaymanagementapi"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// var ctx = context.Background()

// func SendWebsocketBookingData(bookingId primitive.ObjectID, isSendToAdmin bool, isSendToGuard bool, isSendToCustomer bool) {
// 	fmt.Println("20")
// 	if bookingId.IsZero() || (!isSendToAdmin && !isSendToGuard && !isSendToCustomer) {
// 		return
// 	}

// 	bookingDto := GetBookingDto(bookingId)
// 	if bookingDto == nil {
// 		return
// 	}

// 	dataMap := map[string]interface{}{
// 		"action":  "booking",
// 		"payload": bookingDto,
// 	}

// 	dataBytes, err := json.Marshal(dataMap)
// 	if err != nil {
// 		log.Printf("Error marshaling data to JSON: %v", err)
// 		return
// 	}

// 	if dataBytes == nil {
// 		log.Println("Marshalled data is nil")
// 		return
// 	}

// 	customerOrGuardIds := []primitive.ObjectID{}
// 	if isSendToGuard && bookingDto.GuardInformation != nil && !bookingDto.GuardInformation.Id.IsZero() {
// 		customerOrGuardIds = append(customerOrGuardIds, bookingDto.GuardInformation.Id)
// 	}

// 	if isSendToCustomer && !bookingDto.Customer.Id.IsZero() {
// 		customerOrGuardIds = append(customerOrGuardIds, bookingDto.Customer.Id)
// 	}

// 	filter := bson.M{}
// 	if isSendToAdmin && len(customerOrGuardIds) > 0 {
// 		filter = bson.M{"$or": []bson.M{
// 			{"role": "admin"},
// 			{"roleId": bson.M{"$in": customerOrGuardIds}},
// 		}}
// 	} else if isSendToAdmin {
// 		filter = bson.M{"role": "admin"}
// 	} else if len(customerOrGuardIds) > 0 {
// 		filter = bson.M{"roleId": bson.M{"$in": customerOrGuardIds}}
// 	}

// 	cur, err := database.GetCollection("websocketConnection").Find(ctx, filter)
// 	if err != nil {
// 		log.Printf("Error finding websocket connections: %v", err)
// 		return
// 	}
// 	defer cur.Close(ctx)

// 	websocketConnectionEntities := []entity.WebsocketConnectionEntity{}
// 	if err := cur.All(ctx, &websocketConnectionEntities); err != nil {
// 		log.Printf("Error iterating over websocket connections: %v", err)
// 		return
// 	}

// 	for _, ws := range websocketConnectionEntities {
// 		if err := sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes); err != nil {
// 			log.Printf("Error sending data to connection %s: %v", ws.ConnectionId, err)
// 		}
// 	}
// }

// func sendConnectionIDToAPIGateway(connectionID string, data *[]byte) error {
// 	input := &apigatewaymanagementapi.PostToConnectionInput{
// 		ConnectionId: aws.String(connectionID),
// 		Data:         *data,
// 	}
// 	_, err := database.GetApiClient().PostToConnection(ctx, input)
// 	if err != nil && strings.Contains(err.Error(), "StatusCode: 410") {
// 		filter := bson.M{"connectionId": connectionID}
// 		if _, delErr := database.GetCollection("websocketConnection").DeleteOne(ctx, filter); delErr != nil {
// 			log.Printf("Error deleting websocket connection: %v", delErr)
// 		}
// 	}
// 	return err
// }
