package main

import (
	"fmt"
	"net/http"
)

func handleUser(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "create user")
}

func main() {
	mux := http.NewServeMux()
	s := &http.Server{
		Addr:    ":3000",
		Handler: mux,
	}
	mux.HandleFunc("/user", Auth(handleUser))

	if err := s.ListenAndServe(); err != nil {
		panic(err)
	}

}
