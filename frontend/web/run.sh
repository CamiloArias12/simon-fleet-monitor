#!/bin/bash
# Usage: ./run.sh {dev|prod|stop|logs|restart} [dev|prod]
cd "$(dirname "$0")"

command=$1
env=${2:-dev}

case "$command" in
dev)     docker compose -f compose.dev.yml up -d ;;
prod)    docker compose -f compose.prod.yml up -d --build ;;
stop)    docker compose -f compose.$env.yml down ;;
logs)    docker compose -f compose.$env.yml logs -f ;;
restart) docker compose -f compose.$env.yml restart ;;
*)
    echo "Usage: $0 {dev|prod|stop|logs|restart} [dev|prod]"
    exit 1 ;;
esac
