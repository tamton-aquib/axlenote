#!/bin/bash
set -e

# Kill background processes on exit
trap "trap - SIGTERM && kill -- -$$" SIGINT SIGTERM EXIT

# Ensure frontend deps are installed
if [ ! -d "./axlenote-frontend/node_modules" ]; then
  echo "Installing frontend dependencies..."
  (cd axlenote-frontend && npm install)
fi

# Start Docker dependencies (Postgres)
echo "Starting Database..."
docker compose up -d postgres

# Wait for DB to be ready
echo "Waiting for DB to be ready..."
for i in $(seq 1 30); do
  if docker compose exec -T postgres pg_isready -U axleuser -d axlenote > /dev/null 2>&1; then
    echo "Database ready!"
    break
  fi
  if [ "$i" = "30" ]; then
    echo "Database not ready after 30s, continuing anyway..."
  fi
  sleep 1
done

# Start Backend
echo "Starting Backend..."
export DB_HOST=127.0.0.1
export DB_PORT=5432
export DB_USER=axleuser
export DB_PASSWORD=axlepass
export DB_NAME=axlenote
export TZ=Asia/Kolkata
export APP_CURRENCY=₹
export METRICS_UNIT=km
export APP_PASSWORD=test123  # Set password to enable auth (remove to disable)
(cd axlenote-backend && go run cmd/api/main.go) &
BACKEND_PID=$!

# Start Frontend
echo "Starting Frontend..."
cd axlenote-frontend
npm run dev &
FRONTEND_PID=$!

echo "------------------------------------------------"
echo "  AxleNote running locally!"
echo "  Frontend: http://localhost:5173"
echo "  Backend:  http://localhost:3000"
echo "------------------------------------------------"

wait
