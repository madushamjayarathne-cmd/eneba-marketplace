
#!/bin/sh
set -eu

cd /app

echo "Running database migrations..."
./migrate up

echo "Seeding database..."
./seed

echo "Starting Eneba API..."
exec ./server
