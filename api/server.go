package api

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/m1ll3r1337/SubscriptionService/config"
	db "github.com/m1ll3r1337/SubscriptionService/db/sqlc"
	"github.com/m1ll3r1337/SubscriptionService/service"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"log"
	"net/http"
	"os"
)

type Server struct {
	store  db.Store
	httpServer *http.Server
	config config.Config
}

func NewServer(config config.Config, store db.Store) *Server {
	server := &Server{store: store}

	r := gin.Default()
	if server.config.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	server.setupRouter(r)

	server.httpServer = &http.Server{
		Addr:    config.ServerAddress,
		Handler: r,
	}

	return server
}

func (s *Server) setupRouter(r *gin.Engine) {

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

	r.Use(ErrorHandler(logger))

	r.POST("/subscriptions", subHandler.Create)
	r.GET("/subscriptions/:id", subHandler.Get)
	r.PUT("/subscriptions/:id", subHandler.Update)
	r.DELETE("/subscriptions/:id", subHandler.Delete)
	r.GET("/subscriptions", subHandler.List)
	r.GET("/subscriptions/cost", subHandler.CalculateTotalCostForPeriod)

	r.StaticFile("/swagger.yaml", "./docs/swagger.yaml")
	r.LoadHTMLGlob("docs/*")

	r.GET("/swagger", func(ctx *gin.Context) {
		data, err := os.ReadFile("./docs/swagger_index.html")
		if err != nil {
			logger.Error("Failed to read swagger_index.html", zap.Error(err))
			ctx.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		ctx.Header("Content-Type", "text/html; charset=utf-8")
		ctx.String(http.StatusOK, string(data))
	})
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
	s.httpServer.Addr = addr
	log.Printf("Starting server on %s", addr)

	return s.httpServer.ListenAndServe()}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")
	return s.httpServer.Shutdown(ctx)
}

