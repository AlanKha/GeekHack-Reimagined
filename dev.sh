#!/bin/bash

# GeekHack Reimagined - Development Script
# Usage: ./dev.sh [start|stop|restart|logs|status]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${GREEN}==>${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}==>${NC} $1"
}

print_error() {
    echo -e "${RED}==>${NC} $1"
}

start() {
    print_status "Starting GeekHack Reimagined..."

    # Check if Docker is running
    if ! docker info > /dev/null 2>&1; then
        print_error "Docker is not running. Please start Docker first."
        exit 1
    fi

    # Start all services
    docker compose up -d

    print_status "Waiting for services to be healthy..."
    sleep 3

    # Show status
    docker compose ps

    echo ""
    print_status "Services started successfully!"
    echo ""
    echo "  Frontend:  http://localhost:3000"
    echo "  Backend:   http://localhost:8080/api"
    echo ""
    echo "  View logs: ./dev.sh logs"
    echo "  Stop:      ./dev.sh stop"
}

stop() {
    print_status "Stopping GeekHack Reimagined..."
    docker compose down
    print_status "All services stopped."
}

restart() {
    stop
    echo ""
    start
}

logs() {
    SERVICE=${2:-""}
    if [ -n "$SERVICE" ]; then
        docker compose logs -f "$SERVICE"
    else
        docker compose logs -f
    fi
}

status() {
    print_status "Service Status:"
    docker compose ps
}

clean() {
    print_warning "This will remove all containers and volumes (data will be lost)."
    read -p "Are you sure? (y/N) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        docker compose down -v
        print_status "All containers and volumes removed."
    else
        print_status "Cancelled."
    fi
}

usage() {
    echo "GeekHack Reimagined - Development Script"
    echo ""
    echo "Usage: ./dev.sh <command>"
    echo ""
    echo "Commands:"
    echo "  start     Start all services (PostgreSQL, Redis, Backend, Frontend)"
    echo "  stop      Stop all services"
    echo "  restart   Restart all services"
    echo "  logs      View logs (optionally: ./dev.sh logs backend)"
    echo "  status    Show service status"
    echo "  clean     Stop and remove all containers and volumes"
    echo ""
}

# Main
case "${1:-}" in
    start)
        start
        ;;
    stop)
        stop
        ;;
    restart)
        restart
        ;;
    logs)
        logs "$@"
        ;;
    status)
        status
        ;;
    clean)
        clean
        ;;
    *)
        usage
        exit 1
        ;;
esac
