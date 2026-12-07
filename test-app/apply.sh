#!/usr/bin/env bash
# Put the test app's pages on a new app of the installer: test-app/apply.sh <app folder>
#
# The installer's Go app ships a welcome page and no accounts pages. This overlay adds, from the
# framework's own documentation, the pages the official starter kits of the PHP edition have (log in,
# register, forgot and reset password, email verification, password confirmation, a dashboard and the
# settings), an SMTP mailer for a local mail catcher, the password rules of production (12 characters,
# mixed case), the accounts seeder and one fixture route that fails (for the 500 and debug pages).
# The files of test-app/app/ are copied over the app's; the app's stylesheet gets the class-based dark
# variant the appearance settings use. Run it again on the same app: it changes nothing more.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
app="${1:?Usage: test-app/apply.sh <app folder>}"
[ -f "${app}/go.mod" ] && [ -f "${app}/bootstrap/app.go" ] || { echo "${app} is not an app of the installer (no go.mod or bootstrap/app.go)." >&2; exit 1; }
cp -R "${here}/app/." "${app}/"
css="${app}/resources/css/app.css"
grep -q 'custom-variant dark' "${css}" || printf '\n@custom-variant dark (&:where(.dark, .dark *));\n' >> "${css}"
echo "The test app is on ${app}."
