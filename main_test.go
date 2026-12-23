package main
import(
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testHandleHello(t *testing.T) {
	w := httptest.NewRecorder()

	handleHello(w, nil)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Expected status code %v got %v", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, World!\n")
	if !bytes.Equal(w.Body.Bytes(), expectedMessage) {
		t.Errorf("Expected response body %q, got %q", expectedMessage, w.Body.Bytes())
	}
}

func TestHandleGoodbye(t *testing.T) {
	w := httptest.NewRecorder()

	handleGoodbye(w, nil)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Expected status code %v got %v", desiredCode, w.Code)
	}

	expectedMessage := []byte("Goodbye, World!\n")
	if !bytes.Equal(w.Body.Bytes(), expectedMessage) {
		t.Errorf("Expected response body %q, got %q", expectedMessage, w.Body.Bytes())
	}
}