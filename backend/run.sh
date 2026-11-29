#!/bin/bash
# Usage: ./run.sh {dev|stop|logs|restart|attach|migrate|reset}
cd "$(dirname "$0")"

compose="docker compose -f compose.dev.yml"

case "$1" in
dev)     $compose up -d ;;
stop)    $compose down ;;
logs)    $compose logs -f ;;
restart) $compose restart ;;
attach)  $compose exec simon-fleet-api-dev sh ;;
migrate) go run ./cmd/db --migrations --seed ;;
reset)   $compose down -v ;;
*)
    echo "Usage: $0 {dev|stop|logs|restart|attach|migrate|reset}"
    exit 1 ;;
esac
