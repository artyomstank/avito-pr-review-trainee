# PR Review Service - Avito

REST API сервис управления процессом review pull request'ов с распределением ревьюеров по командам.

## Запуск
```bash
docker compose up
```
### Я выполнял тестовое задание с помощью следущюих инструментов

- **gin-gonic/gin** - HTTP framework
- **jackc/pgx** - PostgreSQL driver
- **prometheus/client_golang** - Metrics collection
- **uber/zap** - Structured logging
- **Database:** PostgreSQL 17
- **Monitoring:** Prometheus + Grafana
- **Testing:** Bash scripts, Apache Bench, K6
- **Deployment:** Docker & Docker Compose
- **Code Quality:** golangci-lint

### архитектура сервиса разделена слоями и реализованы сущности этих слоев с помощью интерфейсов:
- **handler** слой с эндпоинтами
- **service** слой с бизнес логикой
- **repository** слой взаимодействия с БД

```
avito/
├── cmd/
│   ├── main.go              # точка входа
│   └── server/
│       └── server.go        # настройка сервера
├── internal/
│   ├── handler/             # HTTP слой
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   ├── pull_request.go
│   │   ├── team.go
│   │   ├── user.go
│   │   └── stats.go
│   ├── service/             # Слой бизнес логики
│   │   ├── interfaces.go
│   │   ├── pr.go
│   │   ├── team.go
│   │   └── user.go
│   ├── repository/          # Слой работы с БД
│   │   ├── interfaces.go
│   │   ├── postgres.go
│   │   ├── pr.go
│   │   ├── team.go
│   │   ├── user.go
│   │   └── stats.go
│   ├── models/              # модели данных
│   │   ├── models.go
│   │   ├── pr.go
│   │   ├── team.go
│   │   ├── user.go
│   │   └── statistics.go
│   ├── logger/              # логирование
│   │   └── logger.go
│   └── metrics/             # Prometheus
│       └── metrics.go
├── migration/               # миграции БД
│   └── 001_init.sql
├── reports/
|    └─── LOAD_TEST_REPORT.md    # результаты тестов
├── docker-compose.yml       
├── Dockerfile              
├── Makefile                
├── prometheus.yml          # настройка метрик
├── go.mod, go.sum         # зависимости
└── README.md              
```
### Так же проводил нагрузочное тестирование в несколько этапов при помощи баш скриптов, результаты приложил ниже
![text](./img/image_3.png)
![text](./img/image_2.png)
![text](./img/image_1.png)

видно общее количество запросов, количество запросов с pr, время задержки и ошибки на временных отрезках в процессе тестирования

### Реализовал интеграционное тестирование и тестирование критических точек в приложении, чтобы соблюдались условия, предоставленные в тестовом

### все тесты запускаются командами из makefile:
```bash
make test            # Все тесты
make test-curl       # HTTP тесты
make test-integration # Интеграционные тесты
make test-e2e        # E2E тесты
make test-load       # Нагрузочные тесты
make test-stress     # Стресс-тесты (K6)
```

### прочая информация:
- в проекте использованы контексты на всех слоях логики
- разбиение данных, приходящих в json по структурным тэгам разбивается на три сущности user, pr(pull request), team
- по аналогии с моделями данных выполнено и разбиение файлов с функциями user, pr, team
- логируется каждый http запрос и отдельными тэгами merge и pull request запросы для последующей работы с метриками
- конфигурация линтера в корне проекта
- тесты e2e и http запросов написаны bash скриптами

более подробная информация о проекте в reports/ProjectInfo.md с результатами тестов