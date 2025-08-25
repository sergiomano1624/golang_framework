#!/bin/bash

# Migration script for hybrid-go-framework
# Applies migrations from internal/database/migrations for SQLite or PostgreSQL

set -e

# Load environment variables from .env file
if [ -f .env ]; then
    echo "Loading environment variables from .env..."
    export $(grep -v '^#' .env | xargs)
else
    echo "⚠️ Warning: .env file not found, using default environment variables"
fi

# Default environment variables (overridden by .env)
DB_DRIVER=${DB_DRIVER:-postgres}
DB_NAME=${DB_NAME:-vcgo}
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-}
DB_SSL_MODE=${DB_SSL_MODE:-disable}
MIGRATIONS_DIR=${MIGRATIONS_DIR:-./internal/database/migrations}

# Ensure migrations directory exists
if [ ! -d "$MIGRATIONS_DIR" ]; then
    echo "❌ Error: Migrations directory $MIGRATIONS_DIR not found"
    exit 1
fi

# Check if migrate tool is installed
if ! command -v migrate &> /dev/null; then
    echo "❌ Error: migrate tool not found. Install it with 'go install -tags \"sqlite,postgres\" github.com/golang-migrate/migrate/v4/cmd/migrate@latest'"
    exit 1
fi

# Construct DATABASE_URL based on DB_DRIVER
if [ "$DB_DRIVER" = "sqlite" ]; then
    # Use file-based SQLite for migrations
    if [ "$DB_NAME" = ":memory:" ]; then
        echo "⚠️ Warning: In-memory SQLite (:memory:) is not supported for migrations. Using test.db instead."
        DB_NAME="test.db"
    fi
    # Create test.db if it doesn't exist
    if [ ! -f "$DB_NAME" ]; then
        echo "Creating SQLite database file $DB_NAME..."
        touch "$DB_NAME"
    fi
    # Use absolute path for SQLite on Windows
    DB_NAME=$(realpath "$DB_NAME" 2>/dev/null || echo "$(pwd)/$DB_NAME")
    DATABASE_URL="sqlite://$DB_NAME"
else
    DATABASE_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSL_MODE}"
fi

# Debug: Print DATABASE_URL
echo "DEBUG: DATABASE_URL=$DATABASE_URL"

# Handle migration commands
case "$1" in
    up)
        echo "📊 Applying migrations to $DATABASE_URL..."
        migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" up
        ;;
    down)
        echo "↩️ Rolling back migrations from $DATABASE_URL..."
        migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" down
        ;;
    version)
        echo "📋 Checking migration status for $DATABASE_URL..."
        migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" version
        ;;
    *)
        echo "Usage: $0 {up|down|version}"
        exit 1
        ;;
esac

echo "✅ Migration command completed"