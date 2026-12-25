package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"webserver/users"
)

type UserData struct {
	FirstName string
	LastName  string
	Email     string
}

type server struct {
	userManager *users.Manager
}

func main() {
	manager := users.NewManager()
	s := server{
		userManager: manager,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", handleRoot)
	mux.HandleFunc("/goodbye", handleGoodbye)
	mux.HandleFunc("/hello", handleHelloParametrized)
	mux.HandleFunc("/responses/{user}/hello/", handleUserResponsesHello)
	mux.HandleFunc("/user/hello/", handleHelloHeader)
	mux.HandleFunc("POST /json", handleJSON)
	mux.HandleFunc("POST /add-user", s.adduser)
	mux.HandleFunc("POST/get-user", s.getuser)
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Welcome to home page\n"))
	if err != nil {
		slog.Error("error writing response", "err", err)
	}
}

func handleGoodbye(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Goodbye, World!\n"))
	if err != nil {
		slog.Error("error writing response", "err", err)
	}
}

func handleHelloParametrized(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("user")
	if username == "" {
		username = r.URL.Query().Get("users")
	}
	if username == "" {
		username = "User"
	}
	handleHello(w, username)
}

func handleUserResponsesHello(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("user")
	if username == "" {
		http.Error(w, "invalid username provided", http.StatusBadRequest)
		return
	}
	handleHello(w, username)
}

func handleHelloHeader(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("user")
	if username == "" {
		http.Error(w, "invalid username provided", http.StatusBadRequest)
		return
	}
	handleHello(w, username)
}

func handleJSON(w http.ResponseWriter, r *http.Request) {
	byteData, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("error reading request body", "err", err)
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}
	if len(byteData) == 0 {
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}

	var reqData UserData
	if err := json.Unmarshal(byteData, &reqData); err != nil {
		slog.Error("error unmarshalling request body", "err", err)
		http.Error(w, "error parsing request JSON", http.StatusBadRequest)
		return
	}
	if reqData.FirstName == "" {
		http.Error(w, "invalid username provided", http.StatusBadRequest)
		return
	}
	handleHello(w, reqData.FirstName)
}

func handleHello(w http.ResponseWriter, username string) {
	_, err := w.Write([]byte("hello, " + username + "!\n"))
	if err != nil {
		slog.Error("error writing response body", "err", err)
	}
}

func (s *server) adduser(w http.ResponseWriter, r *http.Request) {

	contentType := r.Header.Get("Content-type")
	if contentType != "application/json" {
		http.Error(w, fmt.Sprintf("unsupported Content-type header: %q", contentType), http.StatusUnsupportedMediaType)
		return
	}
	requestBody := http.MaxBytesReader(w, r.Body, 1048576)
	decoder := json.NewDecoder(requestBody)
	decoder.DisallowUnknownFields()

	var u UserData

	err := decoder.Decode(&u)
	if err != nil {
		slog.Error("error decoding addusers request body", "err", err)
		http.Error(w, "bad request body", http.StatusAccepted)
		return
	}
	err = s.userManager.AddUser(u.FirstName, u.LastName, u.Email)
	if err != nil {
		http.Error(w, fmt.Sprintf("error adding user: %v\n", err), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func convertUserToUserData(u *users.User) *UserData {
	converted := &UserData{
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email.Address,
	}

	return converted
}
func (s *server) getuser(w http.ResponseWriter, r *http.Request) {

	contentType := r.Header.Get("Content-type")
	if contentType != "application/json" {
		http.Error(w, fmt.Sprintf("unsupported Content-type header: %q", contentType), http.StatusUnsupportedMediaType)
		return
	}
	requestBody := http.MaxBytesReader(w, r.Body, 1048576)
	decoder := json.NewDecoder(requestBody)
	decoder.DisallowUnknownFields()

	var u UserData

	err := decoder.Decode(&u)
	if err != nil {
		slog.Error("error decoding getusers request body", "err", err)
		http.Error(w, "bad request body", http.StatusAccepted)
		return
	}

	user, err := s.userManager.GetUserByName(u.FirstName, u.LastName)
	if err != nil {
		if errors.Is(err, users.ErrResultsNotFound) {
			http.Error(w, "no users found", http.StatusNotFound)
		} else {
			slog.Error("error retriving user", "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}
	converted := convertUserToUserData(user)

	marshalled, err := json.Marshal(converted)
	if err != nil {
		slog.Error("error retriving user", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(marshalled)
	if err != nil {
		slog.Error("error writing GetUser response body", "err", err)
	}
}
