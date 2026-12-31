#!/bin/sh
# Runs Docker Compose on the deployment in this directory, never on the
# development environment. The Make targets of a deployment use it, and it takes
# any other Compose command, for example: sh scripts/deploy.sh logs -f api
#
# DEPLOY_DEPENDENCIES, from the environment or .env, chooses the containers:
# "local" also runs PostgreSQL, Redis and object storage, "external" does not.
set -eu

fail() {
    echo "deploy: $*" >&2
    exit 1
}

[ -f .env ] || fail "there is no .env: run make setup first"

# The project name comes from compose.deploy.yaml. A COMPOSE_PROJECT_NAME or
# COMPOSE_PROFILES in .env is meant for the development environment.
export COMPOSE_PROJECT_NAME= COMPOSE_PROFILES=

# Compose looks for .env and resolves paths from here, not from the files.
compose() {
    docker compose --project-directory . -f deploy/compose/compose.deploy.yaml "$@"
}

# Compose reads .env itself, so its quotes and comments count here too.
dependencies=$(compose config --environment | sed -n 's/^DEPLOY_DEPENDENCIES=//p')
case ${dependencies:-local} in
    local) compose -f deploy/compose/compose.deploy.local.yaml "$@" ;;
    external) compose "$@" ;;
    *) fail "DEPLOY_DEPENDENCIES must be local or external" ;;
esac
