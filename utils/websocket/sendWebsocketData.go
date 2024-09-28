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

func SendWebsocketBookingData(bookingId primitive.ObjectID, params ...bool) {

	isSendToAdmin := false
	isSendToGuard := false
	isSendToCustomer := false
	isAcceptRoute := false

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
	
	if bookingId.IsZero() || (!isSendToAdmin && !isSendToGuard && !isSendToCustomer) {
		return
	}

	var bookingDto interface{}

	switch {
	case isSendToAdmin:
		bookingDto = GetAdminBookingDto(bookingId, isAcceptRoute)
	case isSendToGuard:
		bookingDto = GetGuardBookingDto(bookingId, isAcceptRoute)
	case isSendToCustomer:
		bookingDto = GetCustomerBookingDto(bookingId, isAcceptRoute)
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

	filter := bson.M{}

	// Create a list of conditions to handle multiple roles and IDs dynamically
	orConditions := []bson.M{}
	
	// If isSendToAdmin is true, send to all admins
	if isSendToAdmin {
		orConditions = append(orConditions, bson.M{"role": "admin"})
	}
	
	// If isSendToGuard or isSendToCustomer is true, send to specific guards/customers
	if len(customerOrGuardIds) > 0 {
		orConditions = append(orConditions, bson.M{"roleId": bson.M{"$in": customerOrGuardIds}})
	}
	
	// Apply the filter only if there are any conditions to apply
	if len(orConditions) > 0 {
		filter = bson.M{"$or": orConditions}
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
