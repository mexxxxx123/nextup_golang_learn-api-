package jwt_test

import (
	"go/advanced01/pkg/jwt"
	"testing"
)

func TestJWTCreate(t *testing.T) {
	const email = "drug@gmail.com"
	jwtService := jwt.NewJWT("0fkxcco0i3AAcgvkM1kAkF8dWs47IrwiPCMWlBwPRec")
	token, err := jwtService.Create(jwt.JWTData{
		Email: email,
	})
	if err != nil {
		t.Fatal(err)
	}
	isValid, data := jwtService.Parse(token)
	if !isValid {
		t.Fatal("Token is invalid")
	}
	if data.Email != email {
		t.Fatalf("Email %s is not equal %s", data.Email, email)
	}
}
