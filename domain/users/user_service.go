package user_service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	user_repository "github.com/jonasaraldi/go-auth/domain/repositories"
	"github.com/jonasaraldi/go-auth/dtos"
)

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type JwtResult struct {
	Token      string    `json:"token"`
	Expiration time.Time `json:"expiration"`
}

func Auth(login dtos.LoginDto) (*JwtResult, error) {
	user := user_repository.Find(login.Email, login.Password)

	secretKey := []byte("siodja9878bdh")
	expiration := time.Now().Add(time.Minute)

	claims := jwt.MapClaims{
		"user_id": user.Email,
		"exp":     expiration.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return nil, errors.New("error on generate token")
	}

	return &JwtResult{
		Token:      tokenString,
		Expiration: expiration,
	}, nil
}
