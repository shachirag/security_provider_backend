package customerAuth

type SocialLoginCustomerReqDto struct {
	SocialId   string     `json:"socialId"`
	Type       string     `json:"type"`
	Email      *string    `json:"email"`
	Name       string     `json:"name"`
	DeviceInfo DeviceInfo `json:"deviceInfo" bson:"deviceInfo"`
}

type SocialSignupLoginResDto struct {
	Status   bool            `json:"status"`
	Message  string          `json:"message"`
	Customer *CustomerResDto `json:"customer,omitempty"`
	Token    string          `json:"token,omitempty"`
}

// type CustomerResDto struct {
// 	Id           string     `json:"id"`
// 	Name         string     `json:"name"`
// 	Email        string     `json:"email"`
// 	Image        string     `json:"image"`
// 	GoogleId     string     `json:"googleId"`
// 	AppleId      string     `json:"appleId"`
// 	PhoneNumber  PhoneNumber `json:"phoneNumber"`
// 	CustomerId   string     `json:"customerId"`
// 	CreatedAt    time.Time  `json:"createdAt"`
// 	UpdatedAt    time.Time  `json:"updatedAt"`
// 	HasPassword  bool       `json:"hasPassword"`
// }

// type PhoneNumber struct {
// 	DialCode    string `json:"dialCode"`
// 	CountryCode string `json:"countryCode"`
// 	Number      string `json:"number"`
// }
