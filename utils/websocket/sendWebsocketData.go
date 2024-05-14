package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"security_provider_backend/database"
	"security_provider_backend/dto/admin/bookings"
	"security_provider_backend/dto/customer/bookings/onsiteProtection"
	guardBookings "security_provider_backend/dto/securityGuard/bookings"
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

	var bookingDto interface{}

	switch {
	case isSendToAdmin:
		bookingDto = GetAdminBookingDto(bookingId)
	case isSendToGuard:
		bookingDto = GetGuardBookingDto(bookingId)
	case isSendToCustomer:
		bookingDto = GetCustomerBookingDto(bookingId)
	}

	if bookingDto == nil {
		return
	}

	dataMap := map[string]interface{}{
		"action":  "booking-event",
		"payload": bookingDto,
	}

	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		fmt.Println("Error marshaling data:", err)
		return
	}

	if dataBytes == nil {
		return
	}

	customerOrGuardIds := []primitive.ObjectID{}
	switch dto := bookingDto.(type) {
	case *bookings.GetBookingRes:

		if isSendToGuard && dto.GuardInformation != nil && !dto.GuardInformation.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, dto.GuardInformation.Id)
		}

		if isSendToCustomer && !dto.Customer.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, dto.Customer.Id)
		}

	case *guardBookings.GetSecurityGuardBookingRes:
		// if isSendToGuard && dto.GuardInformation != nil && !adminBooking.GuardInformation.Id.IsZero() {
		// 	customerOrGuardIds = append(customerOrGuardIds, adminBooking.GuardInformation.Id)
		// }

		if isSendToCustomer && !dto.Customer.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, dto.Customer.Id)
		}

	case *onsiteProtection.GetApprovedBookingsRes:

		if isSendToGuard && !dto.SecurityGuard.Id.IsZero() {
			customerOrGuardIds = append(customerOrGuardIds, dto.SecurityGuard.Id)
		}

		// if isSendToCustomer && !customerBooking.Customer.Id.IsZero() {
		// 	customerOrGuardIds = append(customerOrGuardIds, customerBooking.Customer.Id)
		// }

	}
	fmt.Println("customerOrGuardIds", customerOrGuardIds)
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
				if err != nil {
					fmt.Println("customer", err)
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
	fmt.Println("Sending data to connectionId:", connectionID)
	fmt.Println("Data being sent:", string(*data))
	_, err := database.GetApiClient().PostToConnection(ctx, input)
	if err != nil {
		fmt.Printf("Error sending data to connectionId %s: %v\n", connectionID, err)
		if strings.Contains(err.Error(), "StatusCode: 410") {
			filter := bson.M{"connectionId": connectionID}
			database.GetCollection("websocketConnection").DeleteOne(ctx, filter)
		}
		return err
	}
	fmt.Println("Data successfully sent to connectionId:", connectionID)
	return nil
}

// func sendConnectionIDToAPIGateway(connectionID string, data *[]byte) error {
// 	input := &apigatewaymanagementapi.PostToConnectionInput{
// 		ConnectionId: aws.String(connectionID),
// 		Data:         *data,
// 	}

// 	fmt.Println("Sending data to connectionId:", connectionID)
// 	fmt.Println("Data being sent:", string(*data))

// 	// Assuming database.GetApiClient() returns a configured ApiGatewayManagementApi client
// 	_, err := database.GetApiClient().PostToConnection(ctx, input)
// 	if err != nil {
// 		fmt.Println("Error sending data:", err)
// 		if strings.Contains(err.Error(), "StatusCode: 410") {
// 			filter := bson.M{"connectionId": connectionID}
// 			if _, delErr := database.GetCollection("websocketConnection").DeleteOne(ctx, filter); delErr != nil {
// 				fmt.Println("Error deleting connectionId:", connectionID, "error:", delErr)
// 			} else {
// 				fmt.Println("Deleted connectionId:", connectionID)
// 			}
// 		}
// 		return err
// 	}

// 	fmt.Println("Data successfully sent to connectionId:", connectionID)
// 	return nil
// }