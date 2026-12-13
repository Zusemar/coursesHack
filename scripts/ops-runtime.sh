# Source from the operation scripts after resolving the repository root.
ops_error() { printf '%s\n' "$*" >&2; }

compose() {
    if [ -n "${ITAM_ENV_FILE:-}" ]; then
        docker compose --env-file "$ITAM_ENV_FILE" "$@"
    else
        docker compose "$@"
    fi
}

prepare_runtime() {
    runtime=${ITAM_RUNTIME:-auto}
    if [ "$runtime" = auto ]; then
        if command -v docker >/dev/null 2>&1 &&
            docker compose version >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
            runtime=docker
        else
            runtime=native
        fi
    fi

    case "$runtime" in
        docker)
            docker compose version >/dev/null 2>&1 || {
                ops_error 'Установите Docker Compose v2 или выберите ITAM_RUNTIME=native.'
                return 1
            }
            # Compose should operate on this machine, never a remote Docker context.
            endpoint=${DOCKER_HOST:-}
            if [ -n "${DOCKER_CONTEXT:-}" ] || [ -z "$endpoint" ]; then
                endpoint=$(docker context inspect --format '{{.Endpoints.docker.Host}}') || return 1
            fi
            case "$endpoint" in
                unix://*) ;;
                *) ops_error 'Для запуска выберите локальный Docker context с Unix-сокетом.'; return 1 ;;
            esac
            compose up -d --wait db api || {
                ops_error 'Запустите Docker, проверьте .env, свободные порты и docker compose logs db migrate api.'
                return 1
            }
            if ! backend checkin-list >/dev/null 2>&1; then
                ops_error 'Проверяю актуальность локального образа API.'
                compose up -d --build --wait db api || return 1
                backend checkin-list >/dev/null || return 1
            fi
            ;;
        native)
            command -v go >/dev/null 2>&1 || {
                ops_error 'Запустите Docker с Compose v2 или установите Go 1.26 и настройте локальную PostgreSQL.'
                return 1
            }
            if [ -z "${DATABASE_URL:-}${PGDATABASE:-}" ]; then
                ops_error 'Запустите Docker с Compose v2 или настройте DATABASE_URL / PGDATABASE для локальной PostgreSQL.'
                return 1
            fi
            export ITAM_LOCAL_POSTGRES=1
            backend migrate || {
                ops_error 'Проверьте доступность локальной PostgreSQL и права на миграции.'
                return 1
            }
            ;;
        *) ops_error 'ITAM_RUNTIME должен быть auto, docker или native.'; return 1 ;;
    esac
}

backend() {
    if [ "$runtime" = docker ]; then
        compose exec -T api itam-api "$@"
    else
        (cd "$root/backend" && go run . "$@")
    fi
}
