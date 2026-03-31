package user

import (
	"context"

	"github.com/PROJECT_NAME/internal/db"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/nayla-finance/go-nayla/logger"
)

var _ Repository = new(repo)

type (
	Repository interface {
		createUser(ctx context.Context, user *model.User) error
		getUsers(ctx context.Context, users *[]model.User) error
		getUserByID(ctx context.Context, id string, user *model.User) error
		updateUser(ctx context.Context, user *model.User) error
		deleteUser(ctx context.Context, user *model.User) error
	}

	RepositoryProvider interface {
		UserRepository() Repository
	}

	repo struct {
		database db.Database
		log      logger.Logger
	}
)

func NewRepository(database db.Database, log logger.Logger) Repository {
	return &repo{database: database, log: log}
}

func (r *repo) createUser(ctx context.Context, user *model.User) error {
	if _, err := r.database.GetConn().NamedExecContext(ctx, "INSERT INTO users (id, first_name, last_name, email, phone, created_at, updated_at) VALUES (:id, :first_name, :last_name, :email, :phone, :created_at, :updated_at)", user); err != nil {
		return err
	}

	return nil
}

func (r *repo) getUsers(ctx context.Context, users *[]model.User) error {
	if err := r.database.GetConn().SelectContext(ctx, users, "SELECT * FROM users"); err != nil {
		return err
	}

	return nil
}

func (r *repo) getUserByID(ctx context.Context, id string, user *model.User) error {
	if err := r.database.GetConn().GetContext(ctx, user, "SELECT * FROM users WHERE id = :id", id); err != nil {
		return err
	}

	return nil
}

func (r *repo) updateUser(ctx context.Context, user *model.User) error {
	if _, err := r.database.GetConn().NamedExecContext(ctx, "UPDATE users SET first_name = :first_name, last_name = :last_name, phone = :phone, updated_at = :updated_at WHERE id = :id", user); err != nil {
		return err
	}

	return nil
}

func (r *repo) deleteUser(ctx context.Context, user *model.User) error {
	if _, err := r.database.GetConn().NamedExecContext(ctx, "DELETE FROM users WHERE id = :id", user); err != nil {
		return err
	}

	return nil
}
