package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/shopping-cart/pkg/logger"
	"github.com/gin-gonic/gin"
)

func TestLoggerMiddlewareRecordsUnauthorizedRequests(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "http.log")
	outputFile, err := os.Create(outputPath)
	if err != nil {
		t.Fatalf("create logger output: %v", err)
	}
	originalStdout := os.Stdout
	os.Stdout = outputFile
	defer func() {
		os.Stdout = originalStdout
		_ = outputFile.Close()
	}()

	httpLogger := logger.NewLogger(logger.LoggerConfig{
		Level: "debug",
		IsDev: "development",
	})
	router := gin.New()
	router.Use(LoggerMiddleware(httpLogger))
	router.POST("/users", func(ctx *gin.Context) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "Missing authorization header or invalid",
		})
	})

	request := httptest.NewRequest(http.MethodPost, "/users", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	os.Stdout = originalStdout
	if err := outputFile.Close(); err != nil {
		t.Fatalf("close logger output: %v", err)
	}

	logContent, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read HTTP log: %v", err)
	}
	if !strings.Contains(string(logContent), `"status_code": 401`) {
		t.Fatalf("expected unauthorized request to be logged; got %q", logContent)
	}
}
