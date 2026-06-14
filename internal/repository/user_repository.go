package repository

import (
    "context"
    "database/sql"
    "time"

    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/models"
)

type User struct {
    ID   int64     `db:"id" json:"id"`
    Name string    `db:"name" json:"name"`
    DOB  time.Time `db:"dob" json:"dob"`
}

type UserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, name string, dob time.Time) (*User, error) {
    var u User
    query := `INSERT INTO users (name, dob) VALUES ($1, $2) RETURNING id, name, dob`
    row := r.db.QueryRowContext(ctx, query, name, dob)
    if err := row.Scan(&u.ID, &u.Name, &u.DOB); err != nil {
        return nil, err
    }
    return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
    var u User
    query := `SELECT id, name, dob FROM users WHERE id = $1 LIMIT 1`
    row := r.db.QueryRowContext(ctx, query, id)
    if err := row.Scan(&u.ID, &u.Name, &u.DOB); err != nil {
        if err == sql.ErrNoRows {
            return nil, models.ErrNotFound
        }
        return nil, err
    }
    return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, id int64, name string, dob time.Time) (*User, error) {
    var u User
    query := `UPDATE users SET name = $2, dob = $3 WHERE id = $1 RETURNING id, name, dob`
    row := r.db.QueryRowContext(ctx, query, id, name, dob)
    if err := row.Scan(&u.ID, &u.Name, &u.DOB); err != nil {
        if err == sql.ErrNoRows {
            return nil, models.ErrNotFound
        }
        return nil, err
    }
    return &u, nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
    query := `DELETE FROM users WHERE id = $1`
    _, err := r.db.ExecContext(ctx, query, id)
    return err
}

func (r *UserRepository) List(ctx context.Context) ([]*User, error) {
    query := `SELECT id, name, dob FROM users ORDER BY id`
    rows, err := r.db.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var users []*User
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name, &u.DOB); err != nil {
            return nil, err
        }
        users = append(users, &u)
    }
    return users, nil
}
