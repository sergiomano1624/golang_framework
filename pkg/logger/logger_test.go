package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

// mockExit captures the exit code for testing Fatal
var mockExit = func(code int) {
	// Do nothing, just capture the exit call for testing
}

func TestInit_Production(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "production")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()

	// Verify log level and formatter
	assert.NotNil(t, log, "Logger should not be nil")
	assert.Equal(t, logrus.InfoLevel, log.GetLevel(), "Log level should be Info in production")
	assert.IsType(t, &logrus.JSONFormatter{}, log.Formatter, "Formatter should be JSONFormatter in production")
	assert.Equal(t, os.Stdout, log.Out, "Output should be set to Stdout")
}

func TestInit_NonProduction(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()

	// Verify log level and formatter
	assert.NotNil(t, log, "Logger should not be nil")
	assert.Equal(t, logrus.DebugLevel, log.GetLevel(), "Log level should be Debug in non-production")
	assert.IsType(t, &logrus.TextFormatter{}, log.Formatter, "Formatter should be TextFormatter in non-production")
	assert.True(t, log.Formatter.(*logrus.TextFormatter).FullTimestamp, "TextFormatter should have FullTimestamp enabled")
	assert.Equal(t, os.Stdout, log.Out, "Output should be set to Stdout")
}

func TestInfo(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test Info logging
	message := "Test info message"
	Info(message)

	// Verify output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	assert.Contains(t, output, "info")
	assert.Contains(t, output, message)
}

func TestDebug(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test Debug logging
	message := "Test debug message"
	Debug(message)

	// Verify output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	assert.Contains(t, output, "debug")
	assert.Contains(t, output, message)
}

func TestWarn(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test Warn logging
	message := "Test warn message"
	Warn(message)

	// Verify output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	assert.Contains(t, output, "warning")
	assert.Contains(t, output, message)
}

func TestError(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test Error logging
	message := "Test error message"
	err := errors.New("sample error")
	Error(message, err)

	// Verify output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	assert.Contains(t, output, "error")
	assert.Contains(t, output, message)
	assert.Contains(t, output, err.Error())
}

func TestInfo_Production_JSON(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "production")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test Info logging in production (JSON format)
	message := "Test info message"
	Info(message)

	// Parse JSON output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err)
	assert.Equal(t, "info", logEntry["level"], "Log level should be info")
	assert.Equal(t, message, logEntry["msg"], "Log message should match")
}

//func TestError_Production_JSON(t *testing.T) {
//	// Setup
//	os.Setenv("ENVIRONMENT", "production")
//	defer os.Unsetenv("ENVIRONMENT")
//	resetLogger()
//	Init()
//	var buf bytes.Buffer
//	log.SetOutput(&buf)
//
//	// Test Error logging in production (JSON format)
//	message := "Test error message"
//	err := errors.New("sample error")
//	Error(message, err)
//
//	// Parse JSON output
//	output := buf.String()
//	t.Logf("Buffer output: %q", output)
//	var logEntry map[string]interface{}
//	err = json.Unmarshal(buf.Bytes(), &logEntry)
//	assert.NoError(t, err, "JSON parsing should not fail")
//	assert.Equal(t, "error", logEntry["level"], "Log level should be error")
//	assert.Equal(t, message, logEntry["msg"], "Log message should match")
//	assert.Equal(t, err.Error(), logEntry["error"], "Error field should match")
//}

func TestWithField(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "production")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test WithField
	key := "user_id"
	value := "123"
	WithField(key, value).Info("Test with field")

	// Parse JSON output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err)
	assert.Equal(t, "info", logEntry["level"], "Log level should be info")
	assert.Equal(t, "Test with field", logEntry["msg"], "Log message should match")
	assert.Equal(t, value, logEntry[key], "Field should be present")
}

func TestWithFields(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "production")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Test WithFields
	fields := logrus.Fields{
		"user_id": "123",
		"action":  "login",
	}
	WithFields(fields).Info("Test with fields")

	// Parse JSON output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	assert.NoError(t, err)
	assert.Equal(t, "info", logEntry["level"], "Log level should be info")
	assert.Equal(t, "Test with fields", logEntry["msg"], "Log message should match")
	assert.Equal(t, "123", logEntry["user_id"], "Field user_id should be present")
	assert.Equal(t, "login", logEntry["action"], "Field action should be present")
}

func TestFatal(t *testing.T) {
	// Setup
	os.Setenv("ENVIRONMENT", "")
	defer os.Unsetenv("ENVIRONMENT")
	resetLogger()
	Init()
	var buf bytes.Buffer
	log.SetOutput(&buf)

	// Replace logrus exit handler
	origExit := log.ExitFunc
	log.ExitFunc = mockExit
	defer func() { log.ExitFunc = origExit }()

	// Test Fatal logging
	message := "Test fatal message"
	Fatal(message)

	// Verify output
	output := buf.String()
	t.Logf("Buffer output: %q", output)
	assert.Contains(t, output, "fatal")
	assert.Contains(t, output, message)
}

// Helper function to reset logger state before tests
func resetLogger() {
	log = nil
	logrus.StandardLogger().SetOutput(os.Stdout)
	logrus.StandardLogger().SetLevel(logrus.InfoLevel)
	logrus.StandardLogger().SetFormatter(&logrus.JSONFormatter{})
}
