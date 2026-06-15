package repository

import (
	"context"
	"database/sql"
	"time"

	sqlc "github.com/shubhamthakur-2504/fiber-user-management-api/db/sqlc"
	"github.com/shubhamthakur-2504/fiber-user-management-api/internal/models"
)

type User struct {
	ID   int64     `db:"id" json:"id"`
	Name string    `db:"name" json:"name"`
	DOB  time.Time `db:"dob" json:"dob"`
}

type UserRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *UserRepository) Create(ctx context.Context, name string, dob time.Time) (*User, error) {
	dbUser, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}
	return &User{
		ID:   int64(dbUser.ID),
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	dbUser, err := r.queries.GetUserByID(ctx, int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &User{
		ID:   int64(dbUser.ID),
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (r *UserRepository) Update(ctx context.Context, id int64, name string, dob time.Time) (*User, error) {
	dbUser, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   int32(id),
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &User{
		ID:   int64(dbUser.ID),
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	return r.queries.DeleteUser(ctx, int32(id))
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]*User, int, error) {
	total, err := r.queries.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}

	dbUsers, err := r.queries.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	users := make([]*User, len(dbUsers))
	for i, dbUser := range dbUsers {
		users[i] = &User{
			ID:   int64(dbUser.ID),
			Name: dbUser.Name,
			DOB:  dbUser.Dob,
		}
	}
	return users, int(total), nil
}
