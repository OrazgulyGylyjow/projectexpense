package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func CreateToken(id int, role string, expiration time.Duration, secret_key string) string {
	unixTime := time.Now().Add(expiration).Unix()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"id":   id,
		"role": role,
		"exp":  unixTime,
	})

	tokenString, _ := token.SignedString([]byte(secret_key))

	return tokenString
}

func CreateRefreshAccessToken(id int, role string) (string, string) {
	accessToken := CreateToken(id, "user", ENV.ACCESS_TIME, ENV.ACCESS_KEY)
	refreshToken := CreateToken(id, "user", ENV.REFRESH_TIME, ENV.REFRESH_KEY)

	return accessToken, refreshToken
}

func HashPassword(password string) string {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(hashedPassword)
}
