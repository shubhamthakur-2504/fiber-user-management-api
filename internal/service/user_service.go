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
	s.logger.Infow("creating user", "name", name, "dob", dob.Format("2006-01-02"))
	user, err := s.repo.Create(ctx, name, dob)
	if err != nil {
		s.logger.Errorw("failed to create user", "error", err, "name", name)
		return nil, err
	}
	s.logger.Infow("user created successfully", "id", user.ID)
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*repository.User, int, error) {
	s.logger.Infow("fetching user by id", "id", id)
	u, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, models.ErrNotFound) {
		s.logger.Warnw("user not found", "id", id)
		return nil, 0, nil
	}
	if err != nil {
		s.logger.Errorw("failed to fetch user", "error", err, "id", id)
		return nil, 0, err
	}
	age := calculateAge(u.DOB)
	return u, age, nil
}

func (s *UserService) Update(ctx context.Context, id int64, name string, dob time.Time) (*repository.User, error) {
	if name == "" {
		return nil, models.ErrInvalidInput
	}
	s.logger.Infow("updating user", "id", id, "name", name, "dob", dob.Format("2006-01-02"))
	user, err := s.repo.Update(ctx, id, name, dob)
	if err != nil {
		s.logger.Errorw("failed to update user", "error", err, "id", id)
		return nil, err
	}
	s.logger.Infow("user updated successfully", "id", id)
	return user, nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	s.logger.Infow("deleting user", "id", id)
	err := s.repo.Delete(ctx, id)
	if err != nil {
		s.logger.Errorw("failed to delete user", "error", err, "id", id)
		return err
	}
	s.logger.Infow("user deleted successfully", "id", id)
	return nil
}

func (s *UserService) List(ctx context.Context) ([]*repository.User, error) {
    // backward compatible default: return first 100
    users, _, err := s.repo.List(ctx, 100, 0)
    return users, err
}

type ListResult struct {
    Users      []*repository.User
    Total      int
    Page       int
    Size       int
    TotalPages int
}

func (s *UserService) ListPaged(ctx context.Context, page, size int) (*ListResult, error) {
    if page < 1 {
        page = 1
    }
    if size <= 0 {
        size = 10
    }
    if size > 100 {
        size = 100
    }
    offset := (page - 1) * size
    users, total, err := s.repo.List(ctx, size, offset)
    if err != nil {
        return nil, err
    }
    totalPages := 0
    if total > 0 {
        totalPages = (total + size - 1) / size
    }
    return &ListResult{
        Users:      users,
        Total:      total,
        Page:       page,
        Size:       size,
        TotalPages: totalPages,
    }, nil
}

func calculateAge(dob time.Time) int {
    return calculateAgeAt(dob, time.Now())
}

// CalculateAge returns the age for a given date of birth.
func CalculateAge(dob time.Time) int { return calculateAge(dob) }

// calculateAgeAt computes age given a specific "now" time. Unexported helper
// used to make age computation testable.
func calculateAgeAt(dob, now time.Time) int {
    age := now.Year() - dob.Year()
    if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        age--
    }
    return age
}

// service uses standardized errors from internal/models
