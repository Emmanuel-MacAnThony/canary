#!/bin/sh
set -e

echo "Running migrations..."
migrate -path /app/db/migrations -database "$DATABASE_URL" up
echo "Migrations complete."

echo "Starting Canary..."
exec /app/canary
