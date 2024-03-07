package utils

import (
	"errors"
	"security_provider_backend/dto/customer/customerAuth"
)

func ValidateSocialId(data *customerAuth.SocialLoginCustomerReqDto) error {

	if StringIsEmpty(data.SocialId) {
		return errors.New("socialId cannot be empty")
	}

	return nil
}
