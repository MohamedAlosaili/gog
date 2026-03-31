package user

import (
	"context"
	"time"

	"github.com/PROJECT_NAME/internal/domains/interfaces"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/google/uuid"
)

var _ interfaces.UserService = new(svc)

type svc struct {
	repo Repository
}

func NewService(repo Repository) interfaces.UserService {
	return &svc{repo: repo}
}

func (s *svc) CreateUser(ctx context.Context, dto *model.CreateUserDTO) error {
	u := &model.User{
		ID:        uuid.Must(uuid.NewV7()),
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		Email:     dto.Email,
		Phone:     &dto.Phone,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	return s.repo.createUser(ctx, u)
}

func (s *svc) GetUsers(ctx context.Context) ([]model.User, error) {
	users := []model.User{}

	if err := s.repo.getUsers(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *svc) GetUserByID(ctx context.Context, id string, user *model.User) error {
	return s.repo.getUserByID(ctx, id, user)
}

func (s *svc) UpdateUser(ctx context.Context, id string, dto *model.UpdateUserDTO) error {
	u := &model.User{}

	if err := s.repo.getUserByID(ctx, id, u); err != nil {
		return err
	}

	if dto.FirstName != nil {
		u.FirstName = *dto.FirstName
	}

	if dto.LastName != nil {
		u.LastName = *dto.LastName
	}

	if dto.Phone != nil {
		u.Phone = dto.Phone
	}

	u.UpdatedAt = time.Now().UTC()

	return s.repo.updateUser(ctx, u)
}

func (s *svc) DeleteUser(ctx context.Context, id string) error {
	return s.repo.deleteUser(ctx, &model.User{ID: uuid.Must(uuid.Parse(id))})
}
