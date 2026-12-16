package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo            *Repository
	jwtSecret       string
	jwtExpiresHours int
}

func NewService(repo *Repository, jwtSecret string, jwtExpiresHours int) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, jwtExpiresHours: jwtExpiresHours}
}

func (s *Service) Register(email, password, fullName string) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hash),
		FullName:     fullName,
		Role:         "creator",
	}
	if err := s.repo.CreateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) Login(email, password string) (string, *User, error) {
	u, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	claims := jwt.MapClaims{
		"user_id": u.ID.String(),
		"role":    u.Role,
		"exp":     time.Now().Add(time.Duration(s.jwtExpiresHours) * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}
	return signed, u, nil
}

func (s *Service) GetProfile(userID string) (*User, error) {
	return s.repo.FindUserByID(userID)
}

func (s *Service) UpdateProfile(userID, fullName, newPassword string) (*User, error) {
	var hash string
	if newPassword != "" {
		b, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		hash = string(b)
	}
	return s.repo.UpdateUser(userID, fullName, hash, "")
}

func (s *Service) UpdateAvatar(userID, avatarURL string) (*User, error) {
	return s.repo.UpdateUser(userID, "", "", avatarURL)
}
