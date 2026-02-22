package usecase

import (
	"kbtu-prac3/internal/repository"
	"kbtu-prac3/pkg/modules"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repos *repository.Repositories) *UserUsecase {
	return &UserUsecase{repo: repos.UserRepository}
}

func (u *UserUsecase) GetUsers() ([]modules.User, error) {
	return u.repo.GetUsers()
}

func (u *UserUsecase) GetUserByID(id int) (*modules.User, error) {
	return u.repo.GetUserByID(id)
}

func (u *UserUsecase) CreateUser(name, email string, age int) (int, error) {
	return u.repo.CreateUser(name, email, age)
}

func (u *UserUsecase) UpdateUser(id int, name, email string, age int) error {
	return u.repo.UpdateUser(id, name, email, age)
}

func (u *UserUsecase) DeleteUser(id int) error {
	return u.repo.DeleteUser(id)
}
