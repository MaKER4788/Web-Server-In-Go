package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
	w := httptest.NewRecorder()
	handleHelloHeader(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status code %v, got %v", http.StatusBadRequest, w.Code)
	}
}

func TestHandleJSON(t *testing.T) {
	body, err := json.Marshal(UserData{Name: "Test Man"})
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
