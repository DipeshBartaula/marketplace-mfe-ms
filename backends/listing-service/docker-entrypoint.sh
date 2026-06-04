#!/bin/bash
set -e

echo "Checking and seeding database..."
python seed.py

echo "Starting FastAPI server..."
# Execute the CMD passed by the Dockerfile
exec "$@"
