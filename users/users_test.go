package users

import (
	"errors"
	"net/mail"
	"reflect"
	"testing"
)

func TestAddUser(t *testing.T) {
	manager := NewManager()
	if err := manager.AddUser("Test", "Userman", "foo@bar.com"); err != nil {
		t.Fatalf("error creating user: %v", err)
	}
	if len(manager.users) != 1 {
		t.Fatalf("bad user count: wanted 1, got %d", len(manager.users))
	}

	email, err := mail.ParseAddress("foo@bar.com")
	if err != nil {
		t.Fatal(err)
	}
	want := User{FirstName: "Test", LastName: "Userman", Email: *email}
	if !reflect.DeepEqual(want, manager.users[0]) {
		t.Errorf("added user data is not correct\nwanted: %+v\ngot: %+v", want, manager.users[0])
	}
}

func TestAddUserInvalidEmail(t *testing.T) {
	manager := NewManager()
	err := manager.AddUser("Test", "Userman", "foobar")
	if err == nil {
		t.Fatal("no error returned for invalid email")
	}
	if got, want := err.Error(), "invalid email: foobar"; got != want {
		t.Errorf("bad error text: wanted %q, got %q", want, got)
	}
	if len(manager.users) != 0 {
		t.Errorf("user count wanted 0, got %d", len(manager.users))
	}
}

func TestAddUserEmptyNames(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		want      string
	}{
		{"empty first name", "", "Userman", `invalid first name: ""`},
		{"empty last name", "Test", "", `invalid last name: ""`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewManager()
			err := manager.AddUser(tt.firstName, tt.lastName, "foo@bar.com")
			if err == nil {
				t.Fatal("no error returned")
			}
			if err.Error() != tt.want {
				t.Errorf("bad error text: wanted %q, got %q", tt.want, err.Error())
			}
			if len(manager.users) != 0 {
				t.Errorf("user count wanted 0, got %d", len(manager.users))
			}
		})
	}
}

func TestAddUserDuplicateName(t *testing.T) {
	manager := NewManager()
	if err := manager.AddUser("Test", "Userman", "foo@bar.com"); err != nil {
		t.Fatal(err)
	}
	err := manager.AddUser(" test ", "USERMAN ", "other@bar.com")
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
	if err == nil {
		t.Fatal("no error returned for duplicate name")
	}
	if len(manager.users) != 1 {
		t.Errorf("user count wanted 1, got %d", len(manager.users))
	}
}

func TestGetUserByName(t *testing.T) {
	manager := NewManager()
	for _, user := range []struct {
		first, last, email string
	}{
		{"foo", "bar", "f.bar@example.com"},
		{"bar", "baz", "b.baz@example.com"},
		{"foo", "baz", "f.baz@example.com"},
	} {
		if err := manager.AddUser(user.first, user.last, user.email); err != nil {
			t.Fatalf("error adding test user: %v", err)
		}
	}

	tests := []struct {
		name      string
		first     string
		last      string
		wantIndex int
		wantErr   error
	}{
		{"simple lookup", "foo", "bar", 0, nil},
		{"last element lookup", "foo", "baz", 2, nil},
		{"no match lookup", "bdb", "dskb", -1, ErrResultsNotFound},
		{"partial match lookup", "foo", "foo", -1, ErrResultsNotFound},
		{"empty first name", "", "foo", -1, ErrResultsNotFound},
		{"empty last name", "foo", "", -1, ErrResultsNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := manager.GetUserByName(tt.first, tt.last)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("invalid error result: got %v, wanted %v", err, tt.wantErr)
			}
			if tt.wantIndex == -1 {
				if got != nil {
					t.Errorf("invalid result: got %+v, wanted nil", got)
				}
				return
			}
			if got == nil || !reflect.DeepEqual(got, &manager.users[tt.wantIndex]) {
				t.Errorf("invalid result: got %+v, wanted %+v", got, &manager.users[tt.wantIndex])
			}
		})
	}
}
