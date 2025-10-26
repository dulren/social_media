package profile

import (
	"go/socialMedia/internal/user"
	"go/socialMedia/pkg/di"
)

type ProfileService struct {
	users di.IUserRepository
}

func NewProfileService(users di.IUserRepository) *ProfileService {
	return &ProfileService{users: users}
}

type Profile struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Bio      string `json:"bio"`
}

type UpdateInput struct {
	Name *string
	Bio  *string
}

func (service *ProfileService) GetByEmail(email string) (*Profile, error) {
	found, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, ErrProfileNotFound
	}
	return mapUser(found), nil
}

func (service *ProfileService) GetByID(id uint) (*Profile, error) {
	found, err := service.users.FindByID(id)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, ErrProfileNotFound
	}
	return mapUser(found), nil
}

func (service *ProfileService) UpdateProfile(email string, input UpdateInput) (*Profile, error) {
	found, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, ErrProfileNotFound
	}
	if input.Name != nil {
		found.Name = *input.Name
	}
	if input.Bio != nil {
		found.Bio = *input.Bio
	}
	updated, err := service.users.UpdateProfile(found)
	if err != nil {
		return nil, err
	}
	return mapUser(updated), nil
}

func (service *ProfileService) Search(query string, limit int) ([]*Profile, error) {
	users, err := service.users.Search(query, limit)
	if err != nil {
		return nil, err
	}
	profiles := make([]*Profile, 0, len(users))
	for i := range users {
		profiles = append(profiles, mapUser(&users[i]))
	}
	return profiles, nil
}

func mapUser(u *user.User) *Profile {
	return &Profile{
		ID:       u.ID,
		Email:    u.Email,
		Username: u.Username,
		Name:     u.Name,
		Bio:      u.Bio,
	}
}
