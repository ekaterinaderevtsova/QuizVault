package converter

import (
	"user/internal/domain"
	"user/internal/transport/http/dto"
)

func ToTelegramAuthDataFromHandler(authData *dto.TelegramAuthData) *domain.TelegramAuthData {
	return &domain.TelegramAuthData{
		TelegramID: authData.TelegramID,
		InitData:   authData.InitData,
		Name:       authData.Name,
	}
}

func ToAuthResponseFromService(domainAuth *domain.AuthResponse) *dto.AuthResponse {
	return &dto.AuthResponse{
		AccessToken: domainAuth.AccessToken,
	}
}
