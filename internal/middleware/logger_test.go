package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"hybrid-go-framework/pkg/logger"
)

// setupLogger initializes the logger for testing to avoid nil pointer dereference.
func setupLogger() *bytes.Buffer {
	var logOutput bytes.Buffer
	logrus.SetOutput(&logOutput)
	// Initialize the logger in pkg/logger (assuming it uses a global logrus.Logger)
	logger.SetLogger(logrus.StandardLogger())
	return &logOutput
}

// TestLogger tests the Logger middleware.
func TestLogger(t *testing.T) {
	// Set up logger with a buffer to capture output
	logOutput := setupLogger()
	defer logrus.SetOutput(logrus.StandardLogger().Out) // Restore original output

	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router and apply the Logger middleware
	router := gin.New()
	router.Use(Logger())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Create a test request
	req, _ := http.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("User-Agent", "Test-Agent")
	w := httptest.NewRecorder()

	// Serve the request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "OK", w.Body.String())

	// Check log output
	logOutputStr := logOutput.String()
	assert.Contains(t, logOutputStr, `"status_code":200`)
	assert.Contains(t, logOutputStr, `"client_ip":"127.0.0.1"`)
	assert.Contains(t, logOutputStr, `"method":"GET"`)
	assert.Contains(t, logOutputStr, `"path":"/test"`)
	assert.Contains(t, logOutputStr, `"user_agent":"Test-Agent"`)
	assert.Contains(t, logOutputStr, `"level":"info"`)
	assert.Contains(t, logOutputStr, `"msg":"Request processed"`)
}

// TestCORS_OPTIONSRequest tests the CORS middleware for OPTIONS requests.
func TestCORS_OPTIONSRequest(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router and apply the CORS middleware
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Create an OPTIONS request
	req, _ := http.NewRequest("OPTIONS", "/test", nil)
	w := httptest.NewRecorder()

	// Serve the request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusNoContent, w.Code) // 204 status for OPTIONS
	assert.Empty(t, w.Body.String())              // No body for OPTIONS

	// Assert CORS headers
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization", w.Header().Get("Access-Control-Allow-Headers"))
}

// TestCORS_NonOPTIONSRequest tests the CORS middleware for non-OPTIONS requests.
func TestCORS_NonOPTIONSRequest(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router and apply the CORS middleware
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Create a GET request
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Serve the request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "OK", w.Body.String())

	// Assert CORS headers
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization", w.Header().Get("Access-Control-Allow-Headers"))
}

// TestRequestTimeout_CompletesInTime tests the RequestTimeout middleware when the request completes in time.
func TestRequestTimeout_CompletesInTime(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router and apply the RequestTimeout middleware
	timeout := 100 * time.Millisecond
	router := gin.New()
	router.Use(RequestTimeout(timeout))
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Create a test request
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Serve the request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "OK", w.Body.String())
}

// TestRequestTimeout_TimesOut tests the RequestTimeout middleware when the request times out.
func TestRequestTimeout_TimesOut(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a test router and apply the RequestTimeout middleware
	timeout := 50 * time.Millisecond
	router := gin.New()
	router.Use(RequestTimeout(timeout))
	router.GET("/test", func(c *gin.Context) {
		// Simulate a long-running handler
		time.Sleep(100 * time.Millisecond)
		c.String(http.StatusOK, "OK")
	})

	// Create a test request
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// Serve the request
	router.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusRequestTimeout, w.Code) // 408 status
	assert.Contains(t, w.Body.String(), `"error":"Request timeout"`)
}
