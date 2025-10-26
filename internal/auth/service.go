package auth

import (
	"errors"
	"go/socialMedia/internal/user"
	"go/socialMedia/pkg/di"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepository di.IUserRepository
}

func NewAuthService(userRepository di.IUserRepository) *AuthService {
	return &AuthService{UserRepository: userRepository}
}

func (service *AuthService) Login(email, password string) (*user.User, error) {
	existedUser, _ := service.UserRepository.FindByEmail(email)
	if existedUser == nil {
		return nil, errors.New(ErrWrongCredetials)
	}
	err := bcrypt.CompareHashAndPassword([]byte(existedUser.Password), []byte(password))
	if err != nil {
		return nil, errors.New(ErrWrongCredetials)
	}
	return existedUser, nil
}

const (
	minUsernameLength = 3
	maxUsernameLength = 30
)

var usernameRegexp = regexp.MustCompile(`^[a-z0-9][a-z0-9._]{1,28}[a-z0-9]$`)

func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func IsValidUsername(username string) bool {
	if len(username) < minUsernameLength || len(username) > maxUsernameLength {
		return false
	}
	return usernameRegexp.MatchString(username)
}

func (service *AuthService) Register(email, username, password, name string) (*user.User, error) {
	existedUser, _ := service.UserRepository.FindByEmail(email)
	if existedUser != nil {
		return nil, errors.New(ErrUserExists)
	}
	username = NormalizeUsername(username)
	if username == "" {
		return nil, errors.New(ErrUsernameRequired)
	}
	if !IsValidUsername(username) {
		return nil, errors.New(ErrInvalidUsername)
	}
	existedUsername, _ := service.UserRepository.FindByUsername(username)
	if existedUsername != nil {
		return nil, errors.New(ErrUsernameExists)
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &user.User{
		Email:    email,
		Username: username,
		Password: string(hashedPassword),
		Name:     name,
	}
	_, err = service.UserRepository.Create(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}
