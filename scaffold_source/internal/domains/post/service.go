package post

import (
	"context"

	"github.com/PROJECT_NAME/internal/domains/interfaces"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/google/uuid"
)

var _ interfaces.PostService = new(svc)

type svc struct {
	repo    Repository
	userSvc interfaces.UserService
}

func NewService(repo Repository, userSvc interfaces.UserService) interfaces.PostService {
	return &svc{repo: repo, userSvc: userSvc}
}

func (s *svc) CreatePost(ctx context.Context, dto *model.CreatePostDTO) error {
	user := &model.User{}
	if err := s.userSvc.GetUserByID(ctx, string(dto.AuthorID), user); err != nil {
		return err
	}

	if err := s.repo.createPost(ctx, &model.Post{
		Title:    dto.Title,
		Content:  dto.Content,
		AuthorID: user.ID,
	}); err != nil {
		return err
	}

	return nil
}

func (s *svc) GetPostByID(ctx context.Context, id uuid.UUID, post *model.Post) error {
	if err := s.repo.getPostByID(ctx, id, post); err != nil {
		return err
	}

	return nil
}

func (s *svc) GetPostsByUserID(ctx context.Context, userID uuid.UUID, posts *[]model.Post) error {
	return s.repo.getPostsByUserID(ctx, userID, posts)
}

func (s *svc) DeletePostsByUserID(ctx context.Context, userID uuid.UUID) error {
	return s.repo.deletePostsByUserID(ctx, userID)
}
