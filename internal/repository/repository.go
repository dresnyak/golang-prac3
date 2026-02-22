package repository

import (
	_postgres "kbtu-prac3/internal/repository/_postgres"
	"kbtu-prac3/internal/repository/_postgres/users"
	"kbtu-prac3/pkg/modules"
)

type UserRepository interface {
	GetUsers() ([]modules.User, error)
	GetUserByID(id int) (*modules.User, error)
	CreateUser(name, email string, age int) (int, error)
	UpdateUser(id int, name, email string, age int) error
	DeleteUser(id int) error
}

type Repositories struct {
	UserRepository
}

func NewRepositories(db *_postgres.Dialect) *Repositories {
	return &Repositories{
		UserRepository: users.NewUserRepository(db),
	}
}
