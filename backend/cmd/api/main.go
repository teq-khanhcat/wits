package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/teq-khanhcat/wits/backend/internal/ai"
	"github.com/teq-khanhcat/wits/backend/internal/app"
	"github.com/teq-khanhcat/wits/backend/internal/game"
	"github.com/teq-khanhcat/wits/backend/internal/httpapi"
	"github.com/teq-khanhcat/wits/backend/internal/session"
	"github.com/teq-khanhcat/wits/backend/internal/store/postgres"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	bot, err := ai.NewBotFromEnv()
	if err != nil {
		return err
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required to start the backend")
	}
	address := strings.TrimSpace(os.Getenv("API_ADDR"))
	if address == "" {
		address = "127.0.0.1:8080"
	}
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return errors.New("API_ADDR must be a host:port address")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("API_ADDR must use a port between 1 and 65535")
	}
	webOrigin := strings.TrimSpace(os.Getenv("WEB_ORIGIN"))
	if webOrigin == "" {
		webOrigin = "http://localhost:3000"
	}
	webOrigin, err = validateWebOrigin(webOrigin)
	if err != nil {
		return err
	}
	secureCookie := true
	if value := strings.TrimSpace(os.Getenv("SESSION_COOKIE_SECURE")); value != "" {
		secureCookie, err = strconv.ParseBool(value)
		if err != nil {
			return errors.New("SESSION_COOKIE_SECURE must be true or false")
		}
	}

	wordPairs := game.EmbeddedWordPairSource{}
	if _, err := wordPairs.Load(); err != nil {
		return errors.New("could not load the embedded word-pair dataset")
	}
	startupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(startupCtx, databaseURL)
	if err != nil {
		return errors.New("could not configure PostgreSQL; check DATABASE_URL")
	}
	defer pool.Close()
	if err := pool.Ping(startupCtx); err != nil {
		return errors.New("could not connect to PostgreSQL; check DATABASE_URL and database availability")
	}
	store, err := postgres.New(pool)
	if err != nil {
		return err
	}
	if err := store.Migrate(startupCtx); err != nil {
		return errors.New("could not apply PostgreSQL migrations; check database permissions")
	}
	service, err := app.NewBackgroundGameSession(ctx, store, wordPairs, app.SecureRandom{}, bot)
	if err != nil {
		return err
	}
	defer service.Close()
	handler, err := newHTTPHandler(service, store, secureCookie, webOrigin)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return errors.New("could not listen on API_ADDR; check address availability")
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("backend listening on %s", listener.Addr())
	return serve(ctx, server, listener)
}

func newHTTPHandler(
	service httpapi.GameService,
	registry session.Registry,
	secureCookie bool,
	webOrigin string,
) (http.Handler, error) {
	gameHandler, err := httpapi.NewHandler(service)
	if err != nil {
		return nil, err
	}
	manager, err := session.NewManager(registry, secureCookie)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Cache-Control", "no-store")
		writer.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/api/", corsMiddleware(webOrigin, manager.Wrap(gameHandler)))
	return mux, nil
}

func validateWebOrigin(value string) (string, error) {
	parsed, err := url.Parse(value)
	if err != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Host == "" ||
		parsed.User != nil ||
		parsed.Path != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", errors.New("WEB_ORIGIN must be an HTTP or HTTPS origin without a path")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

func corsMiddleware(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		origin := request.Header.Get("Origin")
		if origin != "" && origin != allowedOrigin {
			http.Error(writer, "Origin is not allowed.", http.StatusForbidden)
			return
		}
		if origin == allowedOrigin {
			writer.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			writer.Header().Set("Access-Control-Allow-Credentials", "true")
			writer.Header().Add("Vary", "Origin")
		}
		if request.Method == http.MethodOptions {
			if origin != allowedOrigin {
				http.Error(writer, "Origin is not allowed.", http.StatusForbidden)
				return
			}
			writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func serve(ctx context.Context, server *http.Server, listener net.Listener) error {
	defer listener.Close()
	result := make(chan error, 1)
	go func() {
		result <- server.Serve(listener)
	}()
	select {
	case err := <-result:
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("backend HTTP server failed")
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			if closeErr := server.Close(); closeErr != nil {
				return errors.New("backend shutdown and forced connection cleanup failed")
			}
			return errors.New("backend graceful shutdown failed; connections were closed")
		}
		if err := <-result; !errors.Is(err, http.ErrServerClosed) {
			return errors.New("backend HTTP server failed during shutdown")
		}
		return nil
	}
}
