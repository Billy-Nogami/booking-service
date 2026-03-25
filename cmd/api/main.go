package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/config"
	conferenceplatform "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/conference"
	jwtplatform "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/jwt"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/migrations"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/postgres"
	postgresrepo "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/repository/postgres"
	httptransport "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http"
	httphandler "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/handler"
	authusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/auth"
	bookingusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/booking"
	roomusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/room"
	scheduleusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/schedule"
	slotusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/slot"
)

const shutdownTimeout = 10 * time.Second

func main() {
	cfg := config.Load()

	db, err := postgres.NewDB(cfg.Postgres)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer db.Close()

	if err := migrations.Up(db, "migrations"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	roomRepository := postgresrepo.NewRoomRepository(db)
	roomService := roomusecase.NewService(roomRepository)
	userRepository := postgresrepo.NewUserRepository(db)
	jwtService := jwtplatform.NewService(cfg.JWT.Secret, cfg.JWT.TTL)
	authService := authusecase.NewService(userRepository, jwtService)
	scheduleRepository := postgresrepo.NewScheduleRepository(db)
	scheduleService := scheduleusecase.NewService(roomRepository, scheduleRepository)
	slotRepository := postgresrepo.NewSlotRepository(db)
	slotService := slotusecase.NewService(roomRepository, scheduleRepository, slotRepository)
	bookingRepository := postgresrepo.NewBookingRepository(db)
	conferenceClient := conferenceplatform.NewClient(cfg.Conference.BaseURL, cfg.Conference.Timeout)
	bookingService := bookingusecase.NewService(bookingRepository, slotRepository, conferenceClient)
	apiHandler := httphandler.NewAPIHandler(authService, bookingService, roomService, scheduleService, slotService)

	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           httptransport.NewRouter(apiHandler, authService),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Printf("server is starting on %s", cfg.HTTP.Address)

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown server: %v", err)
	}
}
