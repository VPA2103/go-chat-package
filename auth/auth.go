package auth

import (
	"chat-real-time-golang-backend/utils"
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

//type Claims struct {
//	UserID uint `json:"user_id"`
//	jwt.RegisteredClaims
//}

//func getSecret() []byte {
//	s := os.Getenv("JWT_SECRET")
//	if s == "" {
//		s = "dev-secret"
//	}
//	return []byte(s)
//}

func VerifyToken(tokenStr string) (*utils.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &utils.JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		return utils.SecretKey(), nil // ← dùng đúng secret
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*utils.JWTClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}
