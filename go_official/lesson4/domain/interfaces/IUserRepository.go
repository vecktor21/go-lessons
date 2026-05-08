package interfaces

import (
	"lesson4/domain/entities"
)

type IUserRepository interface {
	GetUserById(id int64) *entities.User
	GetAllUsers() []entities.User
	CreateUser(user *entities.User)
	UpdateUser(user *entities.User)
	DeleteUser(id int64)
}
