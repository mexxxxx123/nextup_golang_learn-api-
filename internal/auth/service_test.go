package auth_test

import (
	"go/advanced01/internal/auth"
	"go/advanced01/internal/user"
	"testing"
)

type MockUserRepository struct{}

func (repo *MockUserRepository) Create(*user.User) (*user.User, error) {
	return &user.User{
		Email: "",
	}, nil
}

func (repo *MockUserRepository) FindByEmail(email string) (*user.User, error) {
	return nil, nil
}

func TestRegisterSuccess(t *testing.T) {
	const initialEmail = "drug@gmail.com"
	authService := auth.NewAuthService(&MockUserRepository{})

	email, err := authService.Register(initialEmail, "123", "Илья")
	if err != nil {
		t.Fatal(err)
	}

	if email != initialEmail {
		t.Fatalf("Email %s do not match %s ", email, initialEmail)
	}

}
