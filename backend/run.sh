#!/bin/bash
# Usage: ./run.sh {dev|prod|stop|logs|restart|attach|migrate|reset} [dev|prod]
cd "$(dirname "$0")"

command=$1
env=${2:-dev}

case "$command" in
dev)     docker compose -f compose.dev.yml up -d ;;
prod)    docker compose -f compose.prod.yml up -d --build ;;
stop)    docker compose -f compose.$env.yml down ;;
logs)    docker compose -f compose.$env.yml logs -f ;;
restart) docker compose -f compose.$env.yml restart ;;
attach)
    service=$([ "$env" = "prod" ] && echo simon-fleet-api || echo simon-fleet-api-dev)
    docker compose -f compose.$env.yml exec "$service" sh ;;
migrate) go run ./cmd/db --migrations --seed ;;
reset)   docker compose -f compose.$env.yml down -v ;;
*)
    echo "Usage: $0 {dev|prod|stop|logs|restart|attach|migrate|reset} [dev|prod]"
    exit 1 ;;
esac
