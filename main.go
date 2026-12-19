package main
import {
	"log/slog"
	"net/http"
	"fmt"
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleHello)
	
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	wc, err := w.Write([]byte("Hello, World!\n"))
	if err != nil {
		slog.Error("error writing response", "err", err)
		return
	}

	fmt.Printf("%d bytes written", wc)
}
