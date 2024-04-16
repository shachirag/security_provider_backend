package customerAuth

// type SocialLoginCustomerReqDto struct {
// 	Email    string `json:"email" bson:"email"`
// 	SocialId string `json:"socialId" bson:"socialId"`
// 	Type     string `json:"type" bson:"type"`
// }

type SocialLoginCustomerResDto struct {
	Status   bool            `json:"status"`
	Message  string          `json:"message"`
	Customer *CustomerResDto `json:"data"`
	Token    string          `json:"token"`
}

type (
	SocialCustomerReqDto struct {
		Email    string `json:"email" bson:"email"`
		Name     string `json:"name" bson:"name"`
		SocialId string `json:"socialId" bson:"socialId"`
		Type     string `json:"type" bson:"type"`
	}
	SocialCustomerResponseDto struct {
		Status   bool           `json:"status"`
		Message  string         `json:"message"`
		Customer CustomerResDto `json:"data"`
		Token    string         `json:"token"`
	}
)
