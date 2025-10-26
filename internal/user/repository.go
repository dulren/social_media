package user

import (
	"errors"
	"go/socialMedia/pkg/db"
	"strings"

	"gorm.io/gorm"
)

type UserRepository struct {
	database *db.Db
}

func NewUserRepository(database *db.Db) *UserRepository {
	return &UserRepository{database: database}
}

func (repo *UserRepository) FindByID(id uint) (*User, error) {
	var user User
	result := repo.database.First(&user, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (repo *UserRepository) Create(user *User) (*User, error) {
	result := repo.database.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

func (repo *UserRepository) FindByEmail(email string) (*User, error) {
	var user User
	result := repo.database.Where("email = ?", email).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (repo *UserRepository) FindByUsername(username string) (*User, error) {
	var user User
	result := repo.database.Where("username = ?", username).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (repo *UserRepository) UpdateProfile(user *User) (*User, error) {
	result := repo.database.Model(&User{}).Where("id = ?", user.ID).Updates(map[string]any{
		"name": user.Name,
		"bio":  user.Bio,
	})
	if result.Error != nil {
		return nil, result.Error
	}
	return repo.FindByID(user.ID)
}

func (repo *UserRepository) Search(query string, limit int) ([]User, error) {
	pattern := "%" + strings.ToLower(query) + "%"
	var users []User
	result := repo.database.
		Where("LOWER(username) LIKE ? OR LOWER(name) LIKE ?", pattern, pattern).
		Order("LOWER(username) ASC").
		Find(&users)
	return users, result.Error
}
