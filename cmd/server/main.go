package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // встроенная база tz: пояс Владельца грузится и без системного zoneinfo

	"github.com/sharkmi/ai-for-developers-project-386/internal/api"
	"github.com/sharkmi/ai-for-developers-project-386/internal/storage"
	"github.com/sharkmi/ai-for-developers-project-386/web"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес для прослушивания")
	dbPath := flag.String("db", "bookings.db", `путь к базе SQLite; ":memory:" — база в памяти`)
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	store, err := storage.Open(*dbPath)
	if err != nil {
		logger.Error("не удалось открыть базу", "error", err)
		os.Exit(1)
	}
	defer func() { _ = store.Close() }()

	server, err := api.NewServer(store)
	if err != nil {
		logger.Error("не удалось создать сервер", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)
	mux.Handle("/", web.NewStaticHandler(web.Dist()))

	srv := &http.Server{
		Addr:              *addr,
		Handler:           logRequests(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("сервер запущен", "addr", *addr, "db", *dbPath)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("сервер завершился с ошибкой", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("остановка сервера")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("некорректная остановка", "error", err)
	}
}

// logRequests логирует каждый запрос с длительностью обработки.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
