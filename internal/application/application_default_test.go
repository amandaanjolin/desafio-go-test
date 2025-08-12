package application

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewApplicationDefault(t *testing.T) {
	t.Run("should create ApplicationDefault with nil config", func(t *testing.T) {
		// Act
		app := NewApplicationDefault(nil)

		// Assert
		assert.NotNil(t, app)
		assert.NotNil(t, app.rt)
		assert.Equal(t, ":8080", app.addr)
	})

	t.Run("should create ApplicationDefault with empty config", func(t *testing.T) {
		// Arrange
		cfg := &ConfigApplicationDefault{}

		// Act
		app := NewApplicationDefault(cfg)

		// Assert
		assert.NotNil(t, app)
		assert.NotNil(t, app.rt)
		assert.Equal(t, ":8080", app.addr) // should use default
	})

	t.Run("should create ApplicationDefault with custom address", func(t *testing.T) {
		// Arrange
		customAddr := "127.0.0.1:9090"
		cfg := &ConfigApplicationDefault{
			Addr: customAddr,
		}

		// Act
		app := NewApplicationDefault(cfg)

		// Assert
		assert.NotNil(t, app)
		assert.NotNil(t, app.rt)
		assert.Equal(t, customAddr, app.addr)
	})

	t.Run("should create ApplicationDefault with empty address string", func(t *testing.T) {
		// Arrange
		cfg := &ConfigApplicationDefault{
			Addr: "",
		}

		// Act
		app := NewApplicationDefault(cfg)

		// Assert
		assert.NotNil(t, app)
		assert.NotNil(t, app.rt)
		assert.Equal(t, ":8080", app.addr) // should use default when empty
	})

	t.Run("should create different instances", func(t *testing.T) {
		// Act
		app1 := NewApplicationDefault(nil)
		app2 := NewApplicationDefault(nil)

		// Assert
		assert.NotNil(t, app1)
		assert.NotNil(t, app2)
		assert.NotSame(t, app1, app2)
		assert.NotSame(t, app1.rt, app2.rt)
	})
}

func TestApplicationDefault_TearDown(t *testing.T) {
	t.Run("should execute teardown without errors", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act
		err := app.TearDown()

		// Assert
		assert.NoError(t, err)
	})

	t.Run("should be callable multiple times", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act & Assert
		err1 := app.TearDown()
		assert.NoError(t, err1)

		err2 := app.TearDown()
		assert.NoError(t, err2)
	})
}

func TestApplicationDefault_SetUp(t *testing.T) {
	t.Run("should setup application without errors", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act
		err := app.SetUp()

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, app.rt)
	})

	t.Run("should setup middleware and routes correctly", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act
		err := app.SetUp()
		assert.NoError(t, err)

		// Test if routes are properly configured by making a test request
		req := httptest.NewRequest("GET", "/product", nil)
		rr := httptest.NewRecorder()

		// Act
		app.rt.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		// Verify response contains expected structure
		body := rr.Body.String()
		assert.Contains(t, body, "message")
		assert.Contains(t, body, "data")
		assert.Contains(t, body, "success")
	})

	t.Run("should setup route with query parameter", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act
		err := app.SetUp()
		assert.NoError(t, err)

		// Test route with query parameter
		req := httptest.NewRequest("GET", "/product?id=1", nil)
		rr := httptest.NewRecorder()

		// Act
		app.rt.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))
	})

	t.Run("should handle invalid route", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act
		err := app.SetUp()
		assert.NoError(t, err)

		// Test invalid route
		req := httptest.NewRequest("GET", "/invalid", nil)
		rr := httptest.NewRecorder()

		// Act
		app.rt.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("should handle POST method (not allowed)", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)

		// Act
		err := app.SetUp()
		assert.NoError(t, err)

		// Test POST method (should not be allowed)
		req := httptest.NewRequest("POST", "/product", strings.NewReader("{}"))
		rr := httptest.NewRecorder()

		// Act
		app.rt.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusMethodNotAllowed, rr.Code)
	})

	t.Run("should setup correctly on fresh instances", func(t *testing.T) {
		// Arrange - Test that multiple fresh instances can be set up
		app1 := NewApplicationDefault(nil)
		app2 := NewApplicationDefault(nil)

		// Act & Assert - Setup first instance
		err1 := app1.SetUp()
		assert.NoError(t, err1)

		// Act & Assert - Setup second instance
		err2 := app2.SetUp()
		assert.NoError(t, err2)

		// Both should work
		req1 := httptest.NewRequest("GET", "/product", nil)
		rr1 := httptest.NewRecorder()
		app1.rt.ServeHTTP(rr1, req1)
		assert.Equal(t, http.StatusOK, rr1.Code)

		req2 := httptest.NewRequest("GET", "/product", nil)
		rr2 := httptest.NewRecorder()
		app2.rt.ServeHTTP(rr2, req2)
		assert.Equal(t, http.StatusOK, rr2.Code)
	})

	t.Run("should setup with custom configuration", func(t *testing.T) {
		// Arrange
		cfg := &ConfigApplicationDefault{
			Addr: "localhost:3000",
		}
		app := NewApplicationDefault(cfg)

		// Act
		err := app.SetUp()

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, "localhost:3000", app.addr)

		// Verify routes still work
		req := httptest.NewRequest("GET", "/product", nil)
		rr := httptest.NewRecorder()
		app.rt.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

// Note: TestApplicationDefault_Run is intentionally omitted because
// http.ListenAndServe blocks execution and is difficult to test without
// complex server mocking. The Run() method is simple and just calls
// http.ListenAndServe(a.addr, a.rt), so testing other methods provides
// sufficient coverage for the application layer.

func TestApplicationDefault_Integration(t *testing.T) {
	t.Run("should complete full application lifecycle", func(t *testing.T) {
		// Arrange
		cfg := &ConfigApplicationDefault{
			Addr: "127.0.0.1:0", // Use port 0 to let OS choose
		}
		app := NewApplicationDefault(cfg)

		// Act & Assert - Setup
		err := app.SetUp()
		assert.NoError(t, err)

		// Act & Assert - Test routes work
		req := httptest.NewRequest("GET", "/product", nil)
		rr := httptest.NewRecorder()
		app.rt.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code)

		// Act & Assert - Teardown
		err = app.TearDown()
		assert.NoError(t, err)

		// Routes should still work after teardown (since teardown is empty)
		req2 := httptest.NewRequest("GET", "/product?id=123", nil)
		rr2 := httptest.NewRecorder()
		app.rt.ServeHTTP(rr2, req2)
		assert.Equal(t, http.StatusOK, rr2.Code)
	})

	t.Run("should handle invalid query parameters correctly", func(t *testing.T) {
		// Arrange
		app := NewApplicationDefault(nil)
		err := app.SetUp()
		assert.NoError(t, err)

		// Act - Test with invalid ID parameter
		req := httptest.NewRequest("GET", "/product?id=invalid", nil)
		rr := httptest.NewRecorder()
		app.rt.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusBadRequest, rr.Code)

		body := rr.Body.String()
		assert.Contains(t, body, "invalid id")
		assert.Contains(t, body, "Bad Request")
	})
}
