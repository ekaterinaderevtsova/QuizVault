package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("invalid token")
var ErrTokenExpired = errors.New("expired token")

func GenerateToken(userUUID uuid.UUID, jwtSecretKey string, expiration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"userId": userUUID.String(),
		"exp":    time.Now().Add(expiration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(jwtSecretKey)) // Convert to []byte here
	if err != nil {
		return "", err
	}
	return ss, nil
}

func ValidateToken(tokenString, jwtSecretKey string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	if exp, ok := claims["exp"].(float64); ok {
		if time.Unix(int64(exp), 0).Before(time.Now()) {
			return nil, ErrTokenExpired
		}
	}

	return claims, nil
}

// func ResfreshAccessToken(refreshToken, jwtSecretKey string, accessTokenExp time.Duration) (string, error) {
// 	claims, err := ValidateToken(refreshToken, jwtSecretKey)

// 	if err != nil {
// 		return "", err
// 	}

// 	userID, ok := claims["userId"].(string)
// 	if !ok {
// 		return "", err
// 	}

// 	userUUID, _ := uuid.Parse(userID)

// 	// userID, err := uuid.FromString(claims["userId"].(string))
// 	// if err != nil {
// 	// 	return "", err
// 	// }

// 	token, err := GenerateToken(userUUID, jwtSecretKey, accessTokenExp)
// 	if err != nil {
// 		return "", err
// 	}
// 	return token, nil
// }
