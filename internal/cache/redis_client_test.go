package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRedisClient_Success(t *testing.T) {
	// Set environment variables for testing
	err := os.Setenv("REDIS_HOST", "localhost")
	require.NoError(t, err)
	err = os.Setenv("REDIS_PORT", "6379")
	require.NoError(t, err)
	err = os.Setenv("REDIS_PASSWORD", "")
	require.NoError(t, err)
	err = os.Setenv("REDIS_DB", "0")
	require.NoError(t, err)
	defer func() {
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")
	}()

	client, err := NewRedisClient()
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}
	defer client.Close()

	assert.NotNil(t, client, "NewRedisClient should return a non-nil RedisClient")
	assert.NotNil(t, client.Client(), "Client method should return a non-nil redis.Client")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := client.Client().Ping(ctx).Result()
	require.NoError(t, err, "Ping should succeed on a valid Redis connection")
	assert.Equal(t, "PONG", result, "Ping should return PONG")
}

func TestNewRedisClient_InvalidAddress(t *testing.T) {
	// Set invalid environment variables
	err := os.Setenv("REDIS_HOST", "invalidhost")
	require.NoError(t, err)
	err = os.Setenv("REDIS_PORT", "99999")
	require.NoError(t, err)
	err = os.Setenv("REDIS_PASSWORD", "")
	require.NoError(t, err)
	err = os.Setenv("REDIS_DB", "0")
	require.NoError(t, err)
	defer func() {
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")
	}()

	client, err := NewRedisClient()
	assert.Error(t, err, "NewRedisClient should return an error for invalid Redis address")
	assert.Nil(t, client, "NewRedisClient should return nil client on error")
}

func TestNewRedisClient_EnvFileLoading(t *testing.T) {
	// Create a temporary .env file
	envContent := "REDIS_HOST=localhost\nREDIS_PORT=6379\nREDIS_PASSWORD=\nREDIS_DB=1\n"
	err := os.WriteFile(".env", []byte(envContent), 0644)
	require.NoError(t, err)
	defer os.Remove(".env")

	client, err := NewRedisClient()
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := client.Client().Ping(ctx).Result()
	require.NoError(t, err, "Ping should succeed with .env configuration")
	assert.Equal(t, "PONG", result, "Ping should return PONG")

	// Verify the correct DB is selected
	_, err = client.Client().Get(ctx, "test_key").Result()
	assert.Error(t, err, "Expected error for non-existent key")
	assert.Contains(t, err.Error(), "nil", "Should return redis.Nil for non-existent key")
}

func TestRedisClient_Close(t *testing.T) {
	// Set environment variables for testing
	err := os.Setenv("REDIS_HOST", "localhost")
	require.NoError(t, err)
	err = os.Setenv("REDIS_PORT", "6379")
	require.NoError(t, err)
	err = os.Setenv("REDIS_PASSWORD", "")
	require.NoError(t, err)
	err = os.Setenv("REDIS_DB", "0")
	require.NoError(t, err)
	defer func() {
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")
	}()

	client, err := NewRedisClient()
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}

	err = client.Close()
	assert.NoError(t, err, "Close should succeed without error")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = client.Client().Ping(ctx).Result()
	assert.Error(t, err, "Ping should fail on a closed Redis client")
}

func TestParseDB(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"0", 0},
		{"1", 1},
		{"42", 42},
		{"invalid", 0}, // fmt.Sscanf defaults to 0 for invalid input
		{"", 0},        // Empty string defaults to 0
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseDB(tt.input)
			assert.Equal(t, tt.expected, result, "parseDB should return expected DB number")
		})
	}
}
