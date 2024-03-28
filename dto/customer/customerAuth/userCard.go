package customerAuth

import (
	"time"

	"security_provider_backend/entity"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserDto struct {
	CustomerId     string             `json:"customerId"`
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	Name           string             `json:"name"`
	Email          string             `json:"email"`
	PhoneNumber    UserPhoneNumberDto `json:"phoneNumber"`
	IsBlocked      bool               `json:"isBlocked"`
	CreatedAt      time.Time          `json:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
	ProfileImage   string             `json:"profileImage"`
	DefaultCard    *DefaultCard       `json:"defaultCard" bson:"defaultCard"`
	GoogleSocialId string             `json:"googleSocialId"`
	AppleSocialId  string             `json:"appleSocialId"`
	IsDeleted      bool               `json:"isDeleted"`
}

type DefaultCard struct {
	Id          string `json:"id"`
	ExpiryMonth int32  `json:"expiryMonth"`
	ExpiryYear  int32  `json:"expiryYear"`
}

type UserPhoneNumberDto struct {
	DialCode string `json:"dialCode"`
	Number   string `json:"number"`
}

type UserDefaultCard struct {
	Id          string `json:"id"`
	ExpiryMonth int32  `json:"expiryMonth"`
	ExpiryYear  int32  `json:"expiryYear"`
}

func ConvertUserEntityIntoUserDto(userEntity entity.CustomerEntity) UserDto {

	userDto := UserDto{
		CustomerId:   userEntity.CustomerId,
		Id:           userEntity.Id,
		Name:         userEntity.Name,
		Email:        userEntity.Email,
		ProfileImage: userEntity.Image,
		PhoneNumber: UserPhoneNumberDto{
			DialCode: userEntity.PhoneNumber.DialCode,
			Number:   userEntity.PhoneNumber.Number,
		},
		CreatedAt:      userEntity.CreatedAt,
		UpdatedAt:      userEntity.UpdatedAt,
		GoogleSocialId: userEntity.GoogleId,
		AppleSocialId:  userEntity.AppleId,
		IsDeleted:      userEntity.IsDeleted,
	}

	if userEntity.DefaultCard != nil {
		userDto.DefaultCard = &DefaultCard{
			Id:          userEntity.DefaultCard.Id,
			ExpiryMonth: userEntity.DefaultCard.ExpiryMonth,
			ExpiryYear:  userEntity.DefaultCard.ExpiryYear,
		}
	}
	return userDto
}
