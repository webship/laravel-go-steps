#!/usr/bin/env bash
# The app .github/scripts/build-app.sh built: app.sh start | debug | down | up | logs | remove
#   start   serve it in production mode (APP_ENV=production, APP_DEBUG=false)
#   debug   serve it in debug mode, for the debug page lane (CUCUMBER_TAGS=@debug-page)
#   down    maintenance mode with the bypass secret of cucumber.js; up ends it
#   logs    the last lines the app wrote
#   remove  the containers and the network of the build
set -euo pipefail
NAME="${BUILD_NAME:-laravel-go-steps}"
APP_PORT="${APP_PORT:-8000}"
SECRET="${MAINTENANCE_SECRET:-webship-maintenance-bypass}"
run() { docker exec "${NAME}-app" bash -c "$1" < /dev/null; }

serve() {
  run 'pkill -f "^./app serve" || true'
  sleep 1
  docker exec -d -e APP_ENV="$1" -e APP_DEBUG="$2" -e SERVER_HOST=0.0.0.0 "${NAME}-app" \
    bash -c 'cd app && exec ./app serve >> /work/serve.log 2>&1'
  for _ in $(seq 1 60); do
    curl -fs -o /dev/null "http://127.0.0.1:${APP_PORT}/up" && { echo "Served: APP_ENV=$1 APP_DEBUG=$2"; return 0; }
    sleep 1
  done
  echo "The app did not answer at http://127.0.0.1:${APP_PORT}/up." >&2
  tail -n 30 "$(docker inspect -f '{{range .Mounts}}{{if eq .Destination "/work"}}{{.Source}}{{end}}{{end}}' "${NAME}-app")/serve.log" >&2 || true
  return 1
}

case "${1:-}" in
  start) serve production false ;;
  debug) serve local true ;;
  down) run "cd app && ./app down -n --secret ${SECRET}" ;;
  up) run 'cd app && ./app up -n' ;;
  logs) run 'tail -n 200 /work/serve.log' ;;
  remove)
    docker rm -f "${NAME}-app" "${NAME}-db" "${NAME}-mail" > /dev/null 2>&1 || true
    docker network rm "${NAME}" > /dev/null 2>&1 || true ;;
  *) sed -n '2,8p' "$0" >&2; exit 2 ;;
esac
