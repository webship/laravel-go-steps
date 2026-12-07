#!/usr/bin/env bash
# Build the app the suite runs against, in containers, on a CI runner or a machine with Docker (or
# Podman as `docker`): nothing is installed on the host.
#
#   1. A toolchain image (Dockerfile.toolchain): the installer's CLI, Go and Node.js, pinned.
#   2. PostgreSQL and Mailpit, each in its own container, on a network of the build.
#   3. A new app made by the installer (`laravel new <name> --go`), the framework pinned in go.mod,
#      the test app of this pack put on it (test-app/apply.sh), the front end and the app built,
#      the database migrated and seeded with the accounts of cucumber.js.
#   4. The app served in production mode at http://127.0.0.1:${APP_PORT}, Mailpit at
#      http://127.0.0.1:${MAIL_PORT}.
#
# Every container is capped (memory); the Go compiler runs with a low GC target so the build fits.
# Run it again to start from nothing. .github/scripts/app.sh puts the app down or up, restarts it in
# debug mode, and removes everything.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "${here}/../.." && pwd)"
NAME="${BUILD_NAME:-laravel-go-steps}"
SITE_DIR="${SITE_DIR:-${root}/../laravel-go-app}"
APP_PORT="${APP_PORT:-8000}"
MAIL_PORT="${MAIL_PORT:-8125}"
FRAMEWORK_VERSION="${FRAMEWORK_VERSION:-v0.2.0}"
IMAGE="${NAME}-toolchain:1"

docker build -q -t "${IMAGE}" -f "${here}/Dockerfile.toolchain" "${here}" > /dev/null
"${here}/app.sh" remove > /dev/null 2>&1 || true
[ -d "${SITE_DIR}" ] && chmod -R u+w "${SITE_DIR}"
rm -rf "${SITE_DIR}" && mkdir -p "${SITE_DIR}"
SITE_DIR="$(cd "${SITE_DIR}" && pwd)"
mkdir -p "${SITE_DIR}/home"

docker network create "${NAME}" > /dev/null
docker run -d --name "${NAME}-db" --network "${NAME}" --memory 512m \
  -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=laravel postgres:17 > /dev/null
docker run -d --name "${NAME}-mail" --network "${NAME}" --memory 128m \
  -p "127.0.0.1:${MAIL_PORT}:8025" axllent/mailpit:v1.29 > /dev/null
docker run -d --name "${NAME}-app" --network "${NAME}" --memory 1g --memory-swap 1g \
  --user "$(id -u):$(id -g)" -p "127.0.0.1:${APP_PORT}:8000" \
  -v "${SITE_DIR}:/work" -v "${root}/test-app:/test-app:ro" -w /work \
  -e GOGC=20 -e GOFLAGS="-p=2 -modcacherw" -e GOMAXPROCS=2 \
  "${IMAGE}" sleep infinity > /dev/null

run() { docker exec "${NAME}-app" bash -c "$1" < /dev/null; }

echo "Making a new app with the installer ($(run 'laravel --version'), Go ${FRAMEWORK_VERSION#v} of the framework)."
# The CLI compiles the app as its last step; it reports a failed compile but leaves the app. The build
# below compiles it again and fails for real.
run 'laravel new app --go' || true
run 'test -f app/go.mod' || { echo "The installer made no app." >&2; exit 1; }
run "cd app && go get go.laravel.com@${FRAMEWORK_VERSION} && go mod tidy"
run '/test-app/apply.sh app'

cat >> "${SITE_DIR}/app/.env" <<ENV

# Set by .github/scripts/build-app.sh
DATABASE_URL=postgres://postgres@${NAME}-db/laravel
MAIL_MAILER=smtp
MAIL_HOST=${NAME}-mail
MAIL_PORT=1025
QUEUE_CONNECTION=sync
APP_URL=http://127.0.0.1:${APP_PORT}
ENV

until docker exec "${NAME}-db" pg_isready -U postgres > /dev/null 2>&1; do sleep 1; done
run 'cd app && npm run build > /dev/null && go build -o app . && ./app migrate -n && ./app db:seed -n'
"${here}/app.sh" start

echo "The app: http://127.0.0.1:${APP_PORT} (accounts member@example.com, unverified@example.com); its mail: http://127.0.0.1:${MAIL_PORT}"
echo "LAUNCH_URL=http://127.0.0.1:${APP_PORT}"
[ -n "${GITHUB_ENV:-}" ] && echo "LAUNCH_URL=http://127.0.0.1:${APP_PORT}" >> "${GITHUB_ENV}"
exit 0
