package api

import (
	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/SubscriptionService/errors"
	"go.uber.org/zap"
	"net/http"
)

func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		if len(ctx.Errors) > 0 {
			lastErr := ctx.Errors.Last().Err
			for _, ginErr := range ctx.Errors {
				logger.Error("HTTP error",
					zap.Error(ginErr.Err),
					zap.String("path", ctx.Request.URL.Path),
					zap.String("method", ctx.Request.Method),
					zap.Int("status", ctx.Writer.Status()),
					zap.String("ip", ctx.ClientIP()),
					zap.String("user_agent", ctx.Request.UserAgent()),
				)
			}
			var e *errors.HTTPError
			switch {
			case errors.As(lastErr, &e):
				logger.Warn("HTTP error",
					zap.Int("status", e.Code),
					zap.String("message", e.Message),
					zap.String("path", ctx.Request.URL.Path),
				)

				ctx.JSON(e.Code, gin.H{"message": e.Message})
			default:
				logger.Error("Unhandled server error",
					zap.Error(lastErr),
					zap.String("path", ctx.Request.URL.Path),
				)
				ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
			}
		}
	}
}
