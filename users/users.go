package users

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

var ErrResultsNotFound = errors.New("no results found")
var ErrUserAlreadyExists = errors.New("user already exists")

type User struct {
	FirstName string
	LastName  string
	Email     mail.Address
}

type Manager struct {
	users []User
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) AddUser(firstName, lastName, email string) error {
	if strings.TrimSpace(firstName) == "" {
		return fmt.Errorf("invalid first name: %q", firstName)
	}
	if strings.TrimSpace(lastName) == "" {
		return fmt.Errorf("invalid last name: %q", lastName)
	}

	parsedAddress, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email: %s", email)
	}

	normalizedFirstName := strings.ToLower(strings.TrimSpace(firstName))
	normalizedLastName := strings.ToLower(strings.TrimSpace(lastName))
	for i := range m.users {
		existingFirstName := strings.ToLower(strings.TrimSpace(m.users[i].FirstName))
		existingLastName := strings.ToLower(strings.TrimSpace(m.users[i].LastName))
		if existingFirstName == normalizedFirstName && existingLastName == normalizedLastName {
			return fmt.Errorf("%w: %s %s", ErrUserAlreadyExists, firstName, lastName)
		}
	}

	m.users = append(m.users, User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     *parsedAddress,
	})
	return nil
}

func (m *Manager) GetUserByName(first, last string) (*User, error) {
	for i := range m.users {
		if m.users[i].FirstName == first && m.users[i].LastName == last {
			return &m.users[i], nil
		}
	}
	return nil, ErrResultsNotFound
}
