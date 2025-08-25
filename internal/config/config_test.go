package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_SuccessWithEnvVars(t *testing.T) {
	// Setup: Set environment variables
	envVars := map[string]string{
		"ENVIRONMENT":    "production",
		"PORT":           "9000",
		"DB_HOST":        "db.example.com",
		"DB_PORT":        "5433",
		"DB_USER":        "testuser",
		"DB_PASSWORD":    "secret",
		"DB_NAME":        "testdb",
		"DB_SSL_MODE":    "require",
		"DB_DRIVER":      "postgres",
		"REDIS_HOST":     "redis.example.com",
		"REDIS_PORT":     "6380",
		"REDIS_PASSWORD": "redis-secret",
		"REDIS_DB":       "1",
	}

	for key, value := range envVars {
		err := os.Setenv(key, value)
		require.NoError(t, err, "Failed to set environment variable %s", key)
	}

	// Teardown: Clear environment variables
	defer func() {
		for key := range envVars {
			os.Unsetenv(key)
		}
	}()

	// Test
	config, err := Load()
	require.NoError(t, err, "Load should succeed")

	// Assertions
	assert.Equal(t, "production", config.Environment, "Environment should match")
	assert.Equal(t, "9000", config.Port, "Port should match")
	assert.Equal(t, "db.example.com", config.Database.Host, "Database.Host should match")
	assert.Equal(t, "5433", config.Database.Port, "Database.Port should match")
	assert.Equal(t, "testuser", config.Database.User, "Database.User should match")
	assert.Equal(t, "secret", config.Database.Password, "Database.Password should match")
	assert.Equal(t, "testdb", config.Database.Name, "Database.Name should match")
	assert.Equal(t, "require", config.Database.SSLMode, "Database.SSLMode should match")
	assert.Equal(t, "postgres", config.Database.Driver, "Database.Driver should match")
	assert.Equal(t, "redis.example.com", config.Redis.Host, "Redis.Host should match")
	assert.Equal(t, "6380", config.Redis.Port, "Redis.Port should match")
	assert.Equal(t, "redis-secret", config.Redis.Password, "Redis.Password should match")
	assert.Equal(t, 1, config.Redis.DB, "Redis.DB should match")
}

func TestLoad_SuccessWithDefaultValues(t *testing.T) {
	// Setup: Ensure no environment variables are set
	os.Clearenv()

	// Test
	config, err := Load()
	require.NoError(t, err, "Load should succeed")

	// Assertions
	assert.Equal(t, "development", config.Environment, "Environment should use default")
	assert.Equal(t, "8080", config.Port, "Port should use default")
	assert.Equal(t, "localhost", config.Database.Host, "Database.Host should use default")
	assert.Equal(t, "5432", config.Database.Port, "Database.Port should use default")
	assert.Equal(t, "postgres", config.Database.User, "Database.User should use default")
	assert.Equal(t, "password", config.Database.Password, "Database.Password should use default")
	assert.Equal(t, "hybrid_framework", config.Database.Name, "Database.Name should use default")
	assert.Equal(t, "disable", config.Database.SSLMode, "Database.SSLMode should use default")
	assert.Equal(t, "postgres", config.Database.Driver, "Database.Driver should use default")
	assert.Equal(t, "localhost", config.Redis.Host, "Redis.Host should use default")
	assert.Equal(t, "6379", config.Redis.Port, "Redis.Port should use default")
	assert.Equal(t, "", config.Redis.Password, "Redis.Password should use default")
	assert.Equal(t, 0, config.Redis.DB, "Redis.DB should use default")
}

func TestLoad_InvalidRedisDB(t *testing.T) {
	// Setup: Set an invalid REDIS_DB value
	err := os.Setenv("REDIS_DB", "invalid")
	require.NoError(t, err, "Failed to set REDIS_DB")
	defer os.Unsetenv("REDIS_DB")

	// Test
	config, err := Load()
	require.NoError(t, err, "Load should succeed even with invalid REDIS_DB")

	// Assertion: REDIS_DB should default to 0
	assert.Equal(t, 0, config.Redis.DB, "Redis.DB should default to 0 on invalid input")
}

func TestGetEnv_WithValue(t *testing.T) {
	// Setup
	err := os.Setenv("TEST_KEY", "test_value")
	require.NoError(t, err, "Failed to set TEST_KEY")
	defer os.Unsetenv("TEST_KEY")

	// Test
	result := getEnv("TEST_KEY", "default_value")

	// Assertion
	assert.Equal(t, "test_value", result, "getEnv should return environment variable value")
}

func TestGetEnv_WithoutValue(t *testing.T) {
	// Setup: Ensure TEST_KEY is not set
	os.Unsetenv("TEST_KEY")

	// Test
	result := getEnv("TEST_KEY", "default_value")

	// Assertion
	assert.Equal(t, "default_value", result, "getEnv should return default value")
}

//func TestLoad_WithDotEnvFile(t *testing.T) {
//	// Setup: Create a temporary .env file in a writable directory
//	dir, err := os.MkdirTemp("", "config-test")
//	require.NoError(t, err, "Failed to create temp directory")
//	defer os.RemoveAll(dir)
//
//	envFile := filepath.Join(dir, ".env")
//	envContent := `
//ENVIRONMENT=staging
//PORT=9090
//DB_HOST=db.local
//REDIS_DB=2
//`
//	err = os.WriteFile(envFile, []byte(envContent), 0644)
//	require.NoError(t, err, "Failed to write temp .env file")
//
//	// Clear environment variables to isolate the test
//	os.Clearenv()
//
//	// Mock godotenv.Load to load the specific .env file
//	err = godotenv.Load(envFile)
//	require.NoError(t, err, "Failed to load .env file")
//
//	// Test
//	config, err := Load()
//	require.NoError(t, err, "Load should succeed with .env file")
//
//	// Assertions
//	assert.Equal(t, "staging", config.Environment, "Environment should be loaded from .env")
//	assert.Equal(t, "9090", config.Port, "Port should be loaded from .env")
//	assert.Equal(t, "db.local", config.Database.Host, "Database.Host should be loaded from .env")
//	assert.Equal(t, 2, config.Redis.DB, "Redis.DB should be loaded from .env")
//	// Verify defaults for unprovided values
//	assert.Equal(t, "5432", config.Database.Port, "Database.Port should use default")
//}
