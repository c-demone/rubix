package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/credentials"
)

const (
	defaultPort = 9147 // rubix on phone keypad
	version     = "0.1.0-poc"
)

func main() {
	// -- Flags ---------------------------------------------------------------
	port := flag.Int("port", defaultPort, "port to listen on")
	logLevel := flag.String("log", "info", "log level: debug | info | error")
	flag.Parse()

	logger := newLogger(*logLevel)
	logger.Printf("Rubix backend v%s starting on port %d", version, port)

	// -- Credentials ---------------------------------------------------------
	// Load on startup so we can log any issues early.
	// The API also reloads on each /compile so changes take effect
	// without restart.
	credStore, err := credentials.NewStore()
	if err != nil {
		logger.Printf("WARNING: could not load credentials: %v", err)
		logger.Printf("Run the app and configure credentials via the UI before deploying.")
	} else {
		logger.Printf("Credentials loaded from: %s", credStore.Path)
	}

	// -- Router --------------------------------------------------------------
	router := api.NewRouter(api.Config{
		Logger:    logger,
		CredStore: credStore,
		Version:   version,
	})

	// -- Server --------------------------------------------------------------
	addr := fmt.Sprintf("127.0.0.1:%d", *port)

	// Bind on loopback only - this server is never exposed to the network.
	// Electron spawns us a child process and communicates over localhost.
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("FATAL: cannot bind to %s: %v", addr, err)
	}

	srv := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// -- Startup signal to Electron -----------------------------------------
	// Electron waits for this exact line on stdout before opening the window,
	// Do NOT change this string without updating electron/main.ts
	fmt.Printf("RUBIX_READY:%d\n", *port)

	// -- Graceful shutdown --------------------------------------------------
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("FATAL: server error: %v", err)
		}

	}()

	logger.Printf("Listening on %s", addr)
	<-quit

	logger.Printf("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("FATAL: forced shutdown: %v", err)
	}
	logger.Printf("Done.")
}

// newLogger returns a standard logger prefixed by level.
// In production we'll swap this for zerolog or slog, but for the PoC
// stdlib is fine and keeps the binary lean.
func newLogger(level string) *log.Logger {

}
