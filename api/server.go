package api

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/m1ll3r1337/SubscriptionService/config"
	db "github.com/m1ll3r1337/SubscriptionService/db/sqlc"
	"github.com/m1ll3r1337/SubscriptionService/service"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"log"
)

type Server struct {
	store  db.Store
	router *gin.Engine
	config config.Config
}

func NewServer(store db.Store) *Server {
	server := &Server{store: store}
	server.setupRouter()

	return server
}

func (s *Server) setupRouter() {
	router := gin.Default()

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}

	subService := service.NewSubscriptionService(s.store, logger)
	subHandler := NewSubscriptionHandler(subService)

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		err := v.RegisterValidation("monthyear", ValidateMonthYear)
		if err != nil {
			log.Fatal("register monthyear validator failed ", err)
			return
		}
	}

	router.Use(ErrorHandler(logger))

	router.POST("/subscriptions", subHandler.Create)
	router.GET("/subscriptions/:id", subHandler.Get)
	router.PUT("/subscriptions/:id", subHandler.Update)
	router.DELETE("/subscriptions/:id", subHandler.Delete)
	router.GET("/subscriptions", subHandler.List)
	router.GET("/subscriptions/cost", subHandler.CalculateTotalCostForPeriod)

	s.router = router
}

func (s *Server) setupLogger() *zap.Logger {
	level := zapcore.InfoLevel
	if s.config.LogLevel != "" {
		if err := level.UnmarshalText([]byte(s.config.LogLevel)); err != nil {
			log.Printf("Invalid LOG_LEVEL '%s', using 'info' instead", s.config.LogLevel)
		}
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(level)

	logger, err := cfg.Build()
	if err != nil {
		log.Fatalf("Can't initialize zap logger: %v", err)
	}

	return logger
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}
