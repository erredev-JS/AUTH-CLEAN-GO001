package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)


type JWTClaims struct {
	ID string `json:"id"`
	Email string `json:"email"`
	ActiveMembership bool `json:"active_membership"`
	jwt.RegisteredClaims
	
}

func GenerateToken(id string, email string, activeMembership bool) (string, error){
	claims := JWTClaims{
		ID: id,
		Email: email,
		ActiveMembership: activeMembership,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "go-api",
			Subject: id,
			Audience: []string{"go-api"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte("secret"))
}

func ValidateToken(tokenString string) (*JWTClaims, error){
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte("secret"), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}