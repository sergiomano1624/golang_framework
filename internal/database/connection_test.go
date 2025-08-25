package database

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//func TestLoadEnv(t *testing.T) {
//	// Create a temporary .env file for testing
//	envContent := "DB_HOST=testhost\nDB_PORT=5433\nDB_USER=testuser\nDB_PASSWORD=testpass\nDB_NAME=testdb\n"
//	err := os.WriteFile(".env", []byte(envContent), 0644)
//	require.NoError(t, err)
//	defer os.Remove(".env")
//
//	err = LoadEnv()
//	assert.NoError(t, err, "LoadEnv should load the .env file without error")
//
//	// Verify environment variables are loaded
//	assert.Equal(t, "testhost", os.Getenv("DB_HOST"), "DB_HOST should be loaded from .env")
//	assert.Equal(t, "5433", os.Getenv("DB_PORT"), "DB_PORT should be loaded from .env")
//	assert.Equal(t, "testuser", os.Getenv("DB_USER"), "DB_USER should be loaded from .env")
//	assert.Equal(t, "testpass", os.Getenv("DB_PASSWORD"), "DB_PASSWORD should be loaded from .env")
//	assert.Equal(t, "testdb", os.Getenv("DB_NAME"), "DB_NAME should be loaded from .env")
//}

func TestLoadEnv_FileNotFound(t *testing.T) {
	// Ensure no .env file exists
	os.Remove(".env")

	err := LoadEnv()
	assert.Error(t, err, "LoadEnv should return an error when .env file is not found")
}

func TestGetEnv(t *testing.T) {
	// Set an environment variable
	err := os.Setenv("TEST_KEY", "testvalue")
	require.NoError(t, err)
	defer os.Unsetenv("TEST_KEY")

	// Test with existing environment variable
	result := GetEnv("TEST_KEY", "default")
	assert.Equal(t, "testvalue", result, "GetEnv should return the environment variable value")

	// Test with non-existing environment variable
	result = GetEnv("NON_EXISTENT_KEY", "default")
	assert.Equal(t, "default", result, "GetEnv should return the default value for non-existent key")
}

func TestNewConnection_Success(t *testing.T) {
	// Set environment variables for a test PostgreSQL database
	// Note: This assumes a running PostgreSQL instance for testing
	// In a real test, you might use a test container (e.g., Testcontainers) or mock the connection
	err := os.Setenv("DB_HOST", "localhost")
	require.NoError(t, err)
	err = os.Setenv("DB_PORT", "5432")
	require.NoError(t, err)
	err = os.Setenv("DB_USER", "postgres")
	require.NoError(t, err)
	err = os.Setenv("DB_PASSWORD", "postgres")
	require.NoError(t, err)
	err = os.Setenv("DB_NAME", "postgres")
	require.NoError(t, err)
	defer func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_USER")
		os.Unsetenv("DB_PASSWORD")
		os.Unsetenv("DB_NAME")
	}()

	db, err := NewConnection()
	if err != nil {
		t.Skipf("Skipping TestNewConnection_Success: no test database available: %v", err)
	}
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	assert.NoError(t, err, "NewConnection should connect to the database without error")
	assert.NotNil(t, db, "NewConnection should return a non-nil GORM DB instance")

	// Verify the connection is usable
	var result int
	err = db.Raw("SELECT 1").Scan(&result).Error
	assert.NoError(t, err, "Database query should execute successfully")
	assert.Equal(t, 1, result, "Database query should return expected result")
}

//func TestNewConnection_InvalidDSN(t *testing.T) {
//	// Set invalid environment variables
//	err := os.Setenv("DB_HOST", "invalidhost")
//	require.NoError(t, err)
//	err = os.Setenv("DB_PORT", "99999")
//	require.NoError(t, err)
//	err = os.Setenv("DB_USER", "invaliduser")
//	require.NoError(t, err)
//	err = os.Setenv("DB_PASSWORD", "invalidpass")
//	require.NoError(t, err)
//	err = os.Setenv("DB_NAME", "invaliddb")
//	require.NoError(t, err)
//	defer func() {
//		os.Unsetenv("DB_HOST")
//		os.Unsetenv("DB_PORT")
//		os.Unsetenv("DB_USER")
//		os.Unsetenv("DB_PASSWORD")
//		os.Unsetenv("DB_NAME")
//	}()
//
//	db, err := NewConnection()
//	assert.Error(t, err, "NewConnection should return an error for invalid DSN")
//	assert.Nil(t, db, "NewConnection should return nil DB instance on error")
//}
