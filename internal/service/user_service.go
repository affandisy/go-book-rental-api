package service

import (
	"errors"
	"graded-challenge-p2w2/internal/domain"
	"graded-challenge-p2w2/internal/repository"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(user *domain.User) error
	GetByID(id string) (user *domain.User, err error)
	Login(email string, password string) (accessToken string, err error)
	GetUserByHistory(id string) (*domain.User, []domain.Loan, error)
}

type userService struct {
	userRepo repository.UserRepository
	loanRepo repository.LoanRepository
	logger   *slog.Logger
	jwtSign  string
}

type JwtClaims struct {
	UserID   string `json:"id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewUserService(logger *slog.Logger, userRepo repository.UserRepository, loanRepo repository.LoanRepository, jwtSign string) UserService {
	return &userService{
		logger:   logger,
		userRepo: userRepo,
		loanRepo: loanRepo,
		jwtSign:  jwtSign,
	}
}

func (s *userService) Register(user *domain.User) error {
	PasswordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("failed to hash password", slog.Any("error", err))
		return errors.New("failed to process password")
	}

	user.Password = string(PasswordHash)

	err = s.userRepo.Create(user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique constraint") {
			return errors.New("email already exists")
		}
		s.logger.Error("failed to create user", slog.Any("error", err))
		return errors.New("failed to register user")
	}

	return nil
}

func (s *userService) Login(email string, password string) (accessToken string, err error) {
	getUser, err := s.userRepo.GetByEmail(email)
	if err != nil {
		s.logger.Error("user not found", slog.Any("error", err))
		return "", errors.New("wrong email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(getUser.Password), []byte(password)); err != nil {
		s.logger.Error("invalid password", slog.Any("err", err))
		return "", errors.New("wrong email or password")
	}

	token, err := s.generateToken(getUser.ID, getUser.Username)
	if err != nil {
		s.logger.Error("failed generate token error", slog.Any("err", err.Error()))
		err = errors.New("generate token error")
		return "", err
	}

	return token, nil
}

func (s *userService) GetByID(id string) (*domain.User, error) {
	userID, err := strconv.ParseInt(id, 10, 32)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	user, err := s.userRepo.GetByID(uint(userID))
	if err != nil {
		s.logger.Error("user not found", slog.Any("error", err))
		return nil, errors.New("user not found")
	}

	return user, nil
}

func (s *userService) GetUserByHistory(id string) (*domain.User, []domain.Loan, error) {
	userID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, nil, errors.New("invalid user ID")
	}

	user, err := s.userRepo.GetByID(uint(userID))
	if err != nil {
		s.logger.Error("user not found", slog.Any("error", err))
		return nil, nil, errors.New("user not found")
	}

	loans, err := s.loanRepo.GetByUserID(uint(userID))
	if err != nil {
		s.logger.Error("failed to get loan history", slog.Any("error", err))
		return user, []domain.Loan{}, nil
	}

	return user, loans, nil

}

func (s *userService) generateToken(userID uint, username string) (signedToken string, err error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return "", errors.New("missing jwt secret env")
	}

	claims := &JwtClaims{
		UserID:   strconv.FormatUint(uint64(userID), 10),
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err = token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
