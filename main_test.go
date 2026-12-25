package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"reflect"
	"testing"

	"webserver/users"
)

func TestHandleRoot(t *testing.T) {
	w := httptest.NewRecorder()
	handleRoot(w, nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %v, got %v", http.StatusOK, w.Code)
	}
	if got, want := w.Body.Bytes(), []byte("Welcome to home page\n"); !bytes.Equal(got, want) {
		t.Errorf("expected response body %q, got %q", want, got)
	}
}

func TestHandleGoodbye(t *testing.T) {
	w := httptest.NewRecorder()
	handleGoodbye(w, nil)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %v, got %v", http.StatusOK, w.Code)
	}
	if got, want := w.Body.Bytes(), []byte("Goodbye, World!\n"); !bytes.Equal(got, want) {
		t.Errorf("expected response body %q, got %q", want, got)
	}
}

func TestHandleHelloParametrized(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"/hello?user=testMan", "hello, testMan!\n"},
		{"/hello?users=testMan", "hello, testMan!\n"},
		{"/hello", "hello, User!\n"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, tt.url, nil)
		w := httptest.NewRecorder()
		handleHelloParametrized(w, req)
		if got := w.Body.String(); got != tt.want {
			t.Errorf("GET %s: expected body %q, got %q", tt.url, tt.want, got)
		}
	}
}

func TestHandleUserResponseHello(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/responses/Testman/hello/", nil)
	req.SetPathValue("user", "Testman")
	w := httptest.NewRecorder()
	handleUserResponsesHello(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %v, got %v", http.StatusOK, w.Code)
	}
	if got, want := w.Body.String(), "hello, Testman!\n"; got != want {
		t.Errorf("expected body %q, got %q", want, got)
	}
}

func TestHandleHelloHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/user/hello", nil)
	req.Header.Set("user", "Test Man")
	w := httptest.NewRecorder()
	handleHelloHeader(w, req)
	if got, want := w.Body.String(), "hello, Test Man!\n"; got != want {
		t.Errorf("expected body %q, got %q", want, got)
	}
}

func TestHandleHelloNoHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/user/hello", nil)
	req.Header.Set("usersFirst", "Test")
	req.Header.Set("userlast","man")

	w := httptest.NewRecorder()

	testManager := users.NewManager()
	err := testManager.AddUser("Test", "Man", "testman@example.com")
	if err != nil{
		t.Fatalf("error creating test user: %q", err)
}
	handleHelloHeader(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status code %v, got %v", http.StatusBadRequest, w.Code)
	}
}

func TestHandleJSON(t *testing.T) {
	body, err := json.Marshal(UserData{FirstName: "Test Man"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/json", bytes.NewReader(body))
	w := httptest.NewRecorder()
	handleJSON(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status code %v, got %v", http.StatusOK, w.Code)
	}
	if got, want := w.Body.String(), "hello, Test Man!\n"; got != want {
		t.Errorf("expected body %q, got %q", want, got)
	}
}

func TestHandleJSONEmptyBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/json", nil)
	w := httptest.NewRecorder()
	handleJSON(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status code %v, got %v", http.StatusBadRequest, w.Code)
	}
}

func TestHandleJSONEmptyNameField(t *testing.T) {
	body, err := json.Marshal(UserData{})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/json", bytes.NewReader(body))
	w := httptest.NewRecorder()
	handleJSON(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status code %v, got %v", http.StatusBadRequest, w.Code)
	}
}

func TestAddUser(t *testing.T) {
	testUser := &UserData{
		FirstName: "Test",
		LastName:  "Man",
		Email:     "TestMan@example.com",
	}

	marshaledRequestBody, err := json.Marshal(testUser)
	if err != nil {
		t.Fatalf("error marshalling test data: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/add-user", bytes.NewReader(marshaledRequestBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testManager := users.NewManager()
	testServer := server{userManager: testManager}

	testServer.adduser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("bad response code, expected %v but got %v\nbody: %s", http.StatusOK, w.Code, w.Body.String())
	}
	resultUser, err := testManager.GetUserByName(testUser.FirstName, testUser.LastName)
	if err != nil {
		t.Fatalf("error getting test user back out of manager: %v", err)
	}
	if got := convertUserToUserData(resultUser); !reflect.DeepEqual(testUser, got) {
		t.Fatalf("bad retrieved user\nwanted: %+v\ngot: %+v", testUser, got)
	}
}

func TestConvertUserToUserData(t *testing.T) {
	testEmail, err := mail.ParseAddress("testuser@example.com")
	if err != nil {
		t.Fatalf("error parsing test email: %v", err)
	}
	testUser := &users.User{
		FirstName: "Test",
		LastName:  "User",
		Email:     *testEmail,
	}

	got := convertUserToUserData(testUser)
	want := &UserData{
		FirstName: "Test",
		LastName:  "User",
		Email:     testEmail.Address,
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("bad conversion\nwant: %+v\ngot: %+v", want, got)
	}
}

func TestAdduUserBadHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/add-user", nil)

	w := httptest.NewRecorder()
	testManager := users.NewManager()
	testServer := server{
		userManager: testManager,
	}
	testServer.adduser(w, req)

	desiredCode := http.StatusUnsupportedMediaType
	if w.Code != desiredCode {
		t.Errorf("bad response code , expected %v but got %v\nbody: %s\n",
			desiredCode, w.Code, w.Body.String())
	}
	expectedBody := []byte("unsupported Content-type header: \"\"\n")
	if !bytes.Equal(expectedBody, w.Body.Bytes()) {
		t.Errorf("bad response body, should be %q, but got %q", expectedBody, w.Body.String())
	}
}

func TestGetUser(t *testing.T) {
	testFirstName := "test"
	testLastName := "Man"
	testEmail := "TestMan@example.com"

	testManager := users.NewManager()
	testServer := server{
		userManager: testManager,
	}
	err := testManager.AddUser(testFirstName, testLastName, testEmail)
	if err != nil {
		t.Fatalf("error inserting test user: %v", err)
	}

	testQuery := UserData{
		FirstName: testFirstName,
		LastName:  testLastName,
	}

	marshalledRequestBody, err := json.Marshal(testQuery)
	if err != nil {
		t.Fatalf("error marshalling test data : %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/add-user", bytes.NewBuffer(marshalledRequestBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	testServer.getuser(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("bad response code expected : %v but got %v\nbody %s\n", desiredCode, w.Code, w.Body.String())
	}

	decoder := json.NewDecoder(w.Body)
	decoder.DisallowUnknownFields()

	var decodedResult UserData
	err = decoder.Decode(&decodedResult)
	if err != nil {
		t.Fatalf("error decoding response body  %v", err)
	}
	expectedData := UserData{
		FirstName: testFirstName,
		LastName:  testLastName,
		Email:     testEmail,
	}
	if !reflect.DeepEqual(decodedResult, expectedData) {
		t.Errorf("bad result\ngot: %+v\nwanted : %+v\n", decodedResult, expectedData)
	}
}

func TestGetUserBadHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/get-user", nil)

	w := httptest.NewRecorder()
	testManager := users.NewManager()
	testServer := server{
		userManager: testManager,
	}
	testServer.getuser(w, req)

	desiredCode := http.StatusUnsupportedMediaType
	if w.Code != desiredCode {
		t.Errorf("bad response code , expected %v but got %v\nbody: %s\n",
			desiredCode, w.Code, w.Body.String())
	}
	expectedBody := []byte("unsupported Content-type header: \"\"\n")
	if !bytes.Equal(expectedBody, w.Body.Bytes()) {
		t.Errorf("bad response body, should be %q, but got %q", expectedBody, w.Body.String())
	}
}

func TestGetUserNoUser(t *testing.T) {
	testFirstName := "test"
	testLastName := "Man"
	testEmail := "TestMan@example.com"

	testManager := users.NewManager()
	testServer := server{
		userManager: testManager,
	}
	err := testManager.AddUser(testFirstName, testLastName, testEmail)
	if err != nil {
		t.Fatalf("error inserting test user: %v", err)
	}

	testQuery := UserData{
		FirstName: "foo",
		LastName:  "bar",
	}

	marshalledRequestBody, err := json.Marshal(testQuery)
	if err != nil {
		t.Fatalf("error marshalling test data : %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/add-user", bytes.NewBuffer(marshalledRequestBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	testServer.getuser(w, req)

	desiredCode := http.StatusNotFound
	if w.Code != desiredCode {
		t.Errorf("bad response code expected : %v but got %v\nbody %s\n", desiredCode, w.Code, w.Body.String())
	}

	expectedBody := []byte("no users found\n")
	if !bytes.Equal(expectedBody, w.Body.Bytes()) {
		t.Errorf("bad result\ngot: %+v\nwanted : %+v\n", expectedBody, w.Body.String())
	}
}
