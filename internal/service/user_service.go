package service

import (
    "context"
    "errors"
    "time"

    "github.com/go-playground/validator/v10"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/models"
    "github.com/shubhamthakur-2504/fiber-user-management-api/internal/repository"
    "go.uber.org/zap"
)

type UserService struct {
    repo     *repository.UserRepository
    validate *validator.Validate
    logger   *zap.SugaredLogger
}

func NewUserService(r *repository.UserRepository, l *zap.SugaredLogger) *UserService {
    return &UserService{
        repo:     r,
        validate: validator.New(),
        logger:   l,
    }
}

func (s *UserService) Create(ctx context.Context, name string, dob time.Time) (*repository.User, error) {
    // basic validation
    if name == "" {
        return nil, models.ErrInvalidInput
    }
    return s.repo.Create(ctx, name, dob)
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*repository.User, int, error) {
    u, err := s.repo.GetByID(ctx, id)
    if errors.Is(err, models.ErrNotFound) {
        return nil, 0, nil
    }
    if err != nil {
        return nil, 0, err
    }
    age := calculateAge(u.DOB)
    return u, age, nil
}

func (s *UserService) Update(ctx context.Context, id int64, name string, dob time.Time) (*repository.User, error) {
    if name == "" {
        return nil, models.ErrInvalidInput
    }
    return s.repo.Update(ctx, id, name, dob)
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
    return s.repo.Delete(ctx, id)
}

func (s *UserService) List(ctx context.Context) ([]*repository.User, error) {
    return s.repo.List(ctx)
}

func calculateAge(dob time.Time) int {
    now := time.Now()
    age := now.Year() - dob.Year()
    // adjust if birthday hasn't occurred yet
    if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        age--
    }
    return age
}

// CalculateAge returns the age for a given date of birth.
func CalculateAge(dob time.Time) int { return calculateAge(dob) }

// service uses standardized errors from internal/models
