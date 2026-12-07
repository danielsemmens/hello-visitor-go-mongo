// Command server runs the Hello, Visitor API.
//
// Configuration comes from environment variables only (SPEC.md section 6). Required: PORT.
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/danielsemmens/hello-visitor-go-mongo/internal/httpapi"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	port, err := portFromEnv()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(port),
		Handler:           httpapi.New(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// portFromEnv reads PORT, which is required and must be a TCP port number.
func portFromEnv() (int, error) {
	v, ok := os.LookupEnv("PORT")
	if !ok || v == "" {
		return 0, errors.New("PORT is required but not set")
	}
	port, err := strconv.Atoi(v)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("PORT must be a number from 1 to 65535, got %q", v)
	}
	return port, nil
}
