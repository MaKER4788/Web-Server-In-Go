package main
import(
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testHandleRoot(t *testing.T) {
	w := httptest.NewRecorder()

	handleRoot(w, nil)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Expected status code %v got %v", desiredCode, w.Code)
	}

	expectedMessage := []byte("Welcome to home page\n")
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

func TestHandleHelloParametrized(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet,"/hello?users=testMan", nil)
	w := httptest.NewRecorder()
	handleHelloParametrized(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode{
		t.Errorf("bad response code. xpected: %v but got: %v\nbody : %s\n, desiredCode, w.Code,w.Body.String()")
	}
		expectedMessage := []byte("hello, Testman!\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()){
	t.Errorf("bad return got: %q, expected %q, w.Body.string(), expectedMessage")
	}
}

func TestHandleHelloParametrizedNoParem(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet,"/hello/", nil)
	w := httptest.NewRecorder()
	handleHelloParametrized(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode{
		t.Errorf("bad response code. xpected: %v but got: %v\nbody : %s\n, desiredCode, w.Code,w.Body.String()")
	}
		expectedMessage := []byte("hello, User!\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()){
	t.Errorf("bad return got: %q, expected %q, w.Body.string(), expectedMessage")
	}
}

func TestHandleHelloParametrizedWrongParem(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet,"/hello?foo=bar", nil)
	w := httptest.NewRecorder()
	handleHelloParametrized(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode{
		t.Errorf("bad response code. xpected: %v but got: %v\nbody : %s\n, desiredCode, w.Code,w.Body.String()")
	}
		expectedMessage := []byte("hello, Testman!\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()){
	t.Errorf("bad return got: %q, expected %q, w.Body.string(), expectedMessage")
	}
}
	
func TestHandleUserResponseHello(t *testing.T){
	req := httptest.NewRequest(http.MethodGet, "/responses/Testman", nil)
	req.SetPathValue("user","Test Man")

	w := httptest.NewRecorder

	handleUserResponsesHello(w, req)
	desiredCode := http.StatusOK
	if w.Code != desiredCode{
		t.Errorf("bad response code, expected %v but got: %v\nbody: %s\n",desiredCode, w.Code, w.Body.String())
	}
	expectedMessage := []byte("Hello, Testman!\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()){
		t.Errorf("bad return, got:%q expected %q", w.Body.Bytes(), expectedMessage )
	}
}

func TestHandleHelloHeader(t *testing.T){
	req := httptest.NewRequest(http.MethodGet, "/user/hello", nil)
	req.Header.Set("user","Test Man")
	w := httptest.NewRecorder()

	handleHelloHeader(w, req)
	
	desiredCode := http.StatusOK
	if w.Code != desiredCode{
		t.Errorf("bad response code. xpected: %v but got: %v\nbody : %s\n, desiredCode, w.Code,w.Body.String()")
	}
		expectedMessage := []byte("hello, Testman!\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()){
	t.Errorf("bad return got: %q, expected: %q, w.Body.string(), expectedMessage")
	}
}
func TestHandleHelloNoHeader(t *testing.T){
	req := httptest.NewRequest(http.MethodGet, "/user/hello", nil)
	req.Header.Set("user","Test Man")
	w := httptest.NewRecorder()

	handleHelloHeader(w, req)
	
	desiredCode := http.StatusBadRequest
	if w.Code != desiredCode{
		t.Errorf("bad response code, expected: %v but got: %v\nbody : %s\n, desiredCode, w.Code,w.Body.String()")
	}
		expectedMessage := []byte("invalid username provided\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()){
	t.Errorf("bad return got: %q, expected: %q, w.Body.string(), expectedMessage")
	}
}
