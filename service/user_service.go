package service

import (
	"RESTful/internal/db"
	"context"
	"log"
)

type UserService interface {
	GetAll() ([]db.User, error)
	Register(user db.CreateUserParams) (db.User, error)
	GetUserDetail(id int32) (db.User, error)
	UpdateUser(updated db.UpdateUserParams, id int32) error
	DeleteUser(id int32) error
}

type userService struct {
	queries *db.Queries
}

func NewUserService(queries *db.Queries) UserService {
	return &userService{queries: queries}
}

func (s *userService) GetAll() ([]db.User, error) {
	users, err := s.queries.ListUsers(context.Background())
	log.Println(users, err, s.queries)
	return users, err
}

func (s *userService) Register(newUser db.CreateUserParams) (db.User, error) {
	user, err := s.queries.CreateUser(context.Background(), newUser)
	return user, err
}

func (s *userService) GetUserDetail(id int32) (db.User, error) {
	user, err := s.queries.GetUser(context.Background(), id)
	return user, err
}

func (s *userService) UpdateUser(updated db.UpdateUserParams, id int32) error {
	updated.ID = id
	err := s.queries.UpdateUser(context.Background(), updated)
	return err
}

func (s *userService) DeleteUser(id int32) error {
	err := s.queries.DeleteUser(context.Background(), id)
	return err
}
