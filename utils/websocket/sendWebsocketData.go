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

func SendWebsocketBookingData(bookingId primitive.ObjectID, params ...bool) {

	isSendToAdmin := false
	isSendToGuard := false
	isSendToCustomer := false
	isAcceptRoute := false
	isOverTime := false
	// isNormalGuardSocketKey := false

	if len(params) > 0 {
		isSendToAdmin = params[0]
	}
	if len(params) > 1 {
		isSendToGuard = params[1]
	}
	if len(params) > 2 {
		isSendToCustomer = params[2]
	}
	if len(params) > 3 {
		isAcceptRoute = params[3]
	}

	if len(params) > 4 {
		isOverTime = params[4]
	}

	// if len(params) > 5 {
	// 	isNormalGuardSocketKey = params[5]
	// }

	if bookingId.IsZero() || (!isSendToAdmin && !isSendToGuard && !isSendToCustomer) {
		return
	}

	// var bookingDto interface{}
	adminByteArray := []byte{}
	guardByteArray := []byte{}
	customerByteArray := []byte{}
	customerOrGuardIds := []primitive.ObjectID{}
	if isSendToAdmin {
		bookingDto := GetAdminBookingDto(bookingId, isAcceptRoute)
		if bookingDto == nil {
			return

		}
		dataMap := map[string]interface{}{
			"action":  "booking-event",
			"payload": bookingDto,
		}
		adminByteArray1, err := json.Marshal(dataMap)
		if err != nil {
			return
		}

		if adminByteArray1 == nil {
			return
		}

		adminByteArray = adminByteArray1

		if isSendToGuard && bookingDto.GuardInformation != nil && !bookingDto.GuardInformation.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, bookingDto.GuardInformation.Id)
		}

		if isSendToCustomer && !bookingDto.Customer.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, bookingDto.Customer.Id)
		}

	}
	if isSendToGuard {
		bookingDto := GetGuardBookingDto(bookingId, isAcceptRoute, isOverTime)
		if bookingDto == nil {
			return
		}
		dataMap := map[string]interface{}{
			"action":  "booking-event",
			"payload": bookingDto,
		}
		guardByteArray1, err := json.Marshal(dataMap)
		if err != nil {
			return
		}

		if guardByteArray1 == nil {
			return
		}

		guardByteArray = guardByteArray1

		// need to check
		// if isSendToGuard && !bookingDto.GuardInformation.Id.IsZero() {
		// 	customerOrGuardIds = append(customerOrGuardIds, bookingDto.GuardInformation.Id)
		// }

		if isSendToCustomer && !bookingDto.Customer.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, bookingDto.Customer.Id)
		}

		// if bookingDto.SecurityGuardDetails != nil {
		// 	for _, guard := range *bookingDto.SecurityGuardDetails {
		// 		if guard.Role == "leader" {
		// 			continue
		// 		}
		// 		fmt.Println("128 guard Id", guard.Id)
		// 		fmt.Println("128 guard first name", guard.FirstName)
		// 		fmt.Println("129 guard first name", guard.Role)
		// 		customerOrGuardIds = append(customerOrGuardIds, guard.Id)
		// 	}
		// }

	}
	if isSendToCustomer {
		bookingDto := GetCustomerBookingDto(bookingId, isAcceptRoute)
		if bookingDto == nil {
			return
		}
		dataMap := map[string]interface{}{
			"action":  "booking-event",
			"payload": bookingDto,
		}
		customerByteArray1, err := json.Marshal(dataMap)
		if err != nil {
			return
		}

		if customerByteArray1 == nil {
			return
		}

		if isSendToGuard && !bookingDto.SecurityGuard.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, bookingDto.SecurityGuard.Id)
		}

		// if isSendToCustomer && !bookingDto.Customer.Id.IsZero() {
		// 	customerOrGuardIds = append(customerOrGuardIds, bookingDto.Customer.Id)
		// }
	}

	filter := bson.M{}
	if isSendToAdmin && len(customerOrGuardIds) > 0 {
		filter = bson.M{"$or": []bson.M{
			{"role": "admin"},
			{"roleId": bson.M{"$in": customerOrGuardIds}},
		}}
		// fmt.Println("customerOrGuardIds", customerOrGuardIds)
	} else if isSendToAdmin {
		filter = bson.M{"role": "admin"}
	} else if len(customerOrGuardIds) > 0 {
		filter = bson.M{"roleId": bson.M{"$in": customerOrGuardIds}}
	}

	// abc, _ := json.Marshal(filter)
	// fmt.Println("filter", string(abc))

	cur, err := database.GetCollection("websocketConnection").Find(ctx, filter)
	if err == nil {
		defer cur.Close(ctx)
		websocketConnectionEntities := []entity.WebsocketConnectionEntity{}
		err = cur.All(ctx, &websocketConnectionEntities)
		if err == nil && len(websocketConnectionEntities) > 0 {
			for _, ws := range websocketConnectionEntities {
				dataBytes := []byte{}
				if ws.Role == "admin" {
					dataBytes = adminByteArray
				} else if ws.Role == "customer" {
					dataBytes = customerByteArray
				} else if ws.Role == "guard" {
					dataBytes = guardByteArray
				}
				// fmt.Println("guardByteArray", string(guardByteArray))
				// fmt.Println("customerByteArray", string(customerByteArray))
				// fmt.Println("adminByteArray", string(adminByteArray))

				err := sendConnectionIDToAPIGateway(ws.ConnectionId, &dataBytes)
				if err != nil {
					fmt.Println(err)
				}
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
	if err != nil {
		if strings.Contains(err.Error(), "StatusCode: 410") {
			filter := bson.M{"connectionId": connectionID}
			database.GetCollection("websocketConnection").DeleteOne(ctx, filter)
		}
		return err
	}
	return nil
}
