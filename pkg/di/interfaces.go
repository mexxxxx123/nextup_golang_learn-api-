package di

import "go/advanced01/internal/user"

type IStatsRepository interface {
	AddClick(linkId uint)
}

type IUserRepository interface {
	FindByEmail(email string) (*user.User, error)
	Create(*user.User) (*user.User, error)
}
