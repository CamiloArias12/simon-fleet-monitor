#!/bin/bash
# Usage: ./run.sh {dev|stop|logs|restart|attach|migrate|test|reset}
cd "$(dirname "$0")"

compose="docker compose -f compose.dev.yml"

case "$1" in
dev)     $compose up -d ;;
stop)    $compose down ;;
logs)    $compose logs -f ;;
restart) $compose restart ;;
attach)  $compose exec simon-fleet-api-dev sh ;;
migrate)
    $compose exec simon-fleet-api-dev go run ./cmd/db --migrations --seed &&
        $compose restart simon-fleet-simulator-dev ;;
test)    $compose exec simon-fleet-api-dev sh -c 'go vet ./... && go test -race ./...' ;;
reset)   $compose down -v ;;
*)
    echo "Usage: $0 {dev|stop|logs|restart|attach|migrate|test|reset}"
    exit 1 ;;
esac
