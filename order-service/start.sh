#!/bin/bash
set -e

echo "Waiting for PostgreSQL to be ready..."
wait-for-it postgres:5432 --timeout=60 --strict -- echo "PostgreSQL is up"

echo "Waiting for RabbitMQ to be ready..."
wait-for-it rabbitmq:5672 --timeout=60 --strict -- echo "RabbitMQ is up"

echo "All dependencies are ready. Starting order-service..."
exec /usr/src/app/order-service