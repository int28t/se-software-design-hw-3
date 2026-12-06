# ДЗ №3 по курсу КПО. ВышBuild

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)

Выполнил студент БПИ252 Гришин Алексей Андреевич.

ВышBuild принимает исходники домашних работ и возвращает отчёт о проверке.
Студент передаёт имя, задание и файл. Преподаватель открывает сводку по заданию
в JSON или HTML.

## Запуск и проверка

Для запуска нужны Docker и Docker Compose. Выполняйте команды из корня проекта.

```bash
docker compose up --build -d
```

Gateway доступен на `http://127.0.0.1:8080`. Порт можно переопределить через
`VYSHBUILD_PORT`. Store и Analyze доступны внутри сети Compose.
Остановка через `docker compose down` сохраняет именованные тома с файлами и отчётами.

Для запуска тестов и сборки на хосте нужна Go 1.27 или новее.

| Команда | Что проверяет |
| --- | --- |
| `go test -buildvcs=false -race ./...` | Тесты правил анализа, хранения, HTTP и визуализации с детектором гонок |
| `go vet ./...` | Статические проверки Go |
| `go build -buildvcs=false ./cmd/...` | Сборку трёх приложений |
| `docker compose config --quiet` | Конфигурацию Compose |

## Архитектура

| Контейнер | Ответственность | Данные |
| --- | --- | --- |
| [Gateway](internal/gateway/http.go) | Принимает multipart, вызывает Store и Analyze по HTTP, выдаёт отчёт и сводку | Собственного хранилища нет |
| [Store](internal/store/http.go) | Записывает и выдаёт байты артефакта по сгенерированному ID | Том `artifacts` |
| [Analyze](internal/analyze/http.go) | Читает артефакт из Store, выполняет проверку и хранит отчёт вместе с метаданными сдачи | Том `reports` |

Два сервиса владеют своими данными. Analyze получает файл из Store через HTTP.
Store публикует файл после завершения записи. Analyze таким же способом
публикует JSON с метаданными и результатом, поэтому запрос сводки читает целые записи.
Между сервисами передаются байты файла и JSON. Общие структуры ответов лежат в
[internal/api](internal/api).

### Сценарий сдачи

```mermaid
sequenceDiagram
    participant C as Клиент
    participant G as Gateway
    participant S as Store
    participant A as Analyze
    C->>G: POST /submissions
    G->>S: POST /artifacts
    S-->>G: ID артефакта и размер
    G->>A: PUT /reports/{id}
    A->>S: GET /artifacts/{id}
    S-->>A: Байты файла
    A->>A: Проверка и запись отчёта
    A-->>G: Сохранённый отчёт
    G-->>C: 201 Created и отчёт
```

Gateway проверяет поля `student`, `assignment_id` и `file` и принимает файл до
10 МиБ. ID сдачи совпадает с ID артефакта. В отчёте сохраняются студент, задание,
имя файла, время сдачи, `status`, `success` и `details`.
И зелёный, и красный отчёт возвращаются с `201 Created`.
Для просмотра Gateway запрашивает отчёт или сводку у Analyze.

### Что происходит при отказе

| Ситуация | Ответ клиенту |
| --- | --- |
| Store недоступен при загрузке | `502 Bad Gateway` с `service: "store"`. Анализ этой загрузки не запускается. |
| Analyze недоступен после записи файла | `502 Bad Gateway` с `service: "analyze"` и `artifact_id`. Файл остаётся в Store. |
| Analyze не смог получить файл из Store | Gateway возвращает ошибку с `service: "store"` и известным `artifact_id`. |
| Истёк таймаут HTTP-вызова | `504 Gateway Timeout`. Если ID уже получен, клиент может запросить отчёт по нему, чтобы проверить, успел ли Analyze его записать. |

Таймаут для вызова Store составляет 2 секунды, для вызова Analyze из Gateway —
5 секунд. Gateway не повторяет загрузку автоматически. Новый `POST /submissions`
создаёт отдельную сдачу.

## Эвристика проверки

Проверка рассчитана на Go. Для файла `.go` Analyze разбирает синтаксис через
`go/parser`. Для `.zip` он читает список записей архива и ищет непустой `go.mod`
в корне или в папке верхнего уровня. В дереве того же модуля должен быть хотя бы
один непустой `.go` без суффикса `_test.go`.

Для пустого файла, неверного синтаксиса, повреждённой структуры ZIP,
отсутствующих файлов проекта или неподдерживаемого формата отчёт содержит
`failed` и причину. Такая эвристика даёт понятный первичный результат без
распаковки архива и выполнения присланного кода. Зелёный статус для `.go`
подтверждает синтаксис, а для ZIP — структуру проекта. Компиляцию,
типы и зависимости проверка не оценивает.
Реализация находится в [checker.go](internal/analyze/checker.go).

## Демонстрация

| Запрос к Gateway | Результат |
| --- | --- |
| `POST /submissions` | Сохранить файл и сразу получить отчёт |
| `GET /submissions/{id}/report` | Прочитать сохранённый отчёт. Для неизвестного ID возвращается `404`. |
| `GET /assignments/{assignment_id}/reports` | Получить отчёты и счётчики `total`, `passed`, `failed` |
| `GET /assignments/{assignment_id}/reports/view` | Открыть HTML-таблицу по заданию |

Импортируйте [коллекцию Postman](docs/VyshBuild.postman_collection.json) и
запустите запросы по порядку. Если Postman попросит заново выбрать локальные
файлы, они лежат в [testdata/submissions](testdata/submissions).

Если Newman уже установлен, коллекцию можно запустить из корня проекта.

```bash
newman run docs/VyshBuild.postman_collection.json --working-dir "$PWD" --no-insecure-file-read
```

Тот же сценарий можно пройти с `curl` и `jq`.

```bash
base_url="http://127.0.0.1:8080"
assignment="demo-$(date +%s)"

id=$(curl -fsS "$base_url/submissions" \
  -F 'student=Анна' -F "assignment_id=$assignment" \
  -F 'file=@testdata/submissions/main.go' | jq -er '.submission_id')

curl -fsS "$base_url/submissions" \
  -F 'student=Борис' -F "assignment_id=$assignment" \
  -F 'file=@testdata/submissions/notes.txt' | jq

curl -fsS "$base_url/submissions/$id/report" | jq
curl -fsS "$base_url/assignments/$assignment/reports" | jq
printf '%s\n' "$base_url/assignments/$assignment/reports/view"
```

В сводке будет две сдачи, одна успешная и одна неуспешная.
Для проверки отказа по очереди остановите `store` и `analyze` командой
`docker compose stop <сервис>` и повторите загрузку. После каждой проверки
запустите остановленный сервис через `docker compose start <сервис>`.

## Использование ИИ

Для разработки я использовал Codex. Перед началом работы согласовал план по
требованиям задания. ИИ помогал разбирать варианты реализации и проверять
изменения. При работе с Go применялись рекомендации Modern Go Guidelines.

Проверка шла по шагам. Сначала сверили с заданием границы Gateway, Store и
Analyze и проследили по коду путь от загрузки файла до сохранения отчёта.
Затем в Docker Compose воспроизвели успешную и неуспешную сдачу и сверили
отчёты со сводкой. Отдельно проверили ответы при остановке Store и Analyze,
сохранность файлов и отчётов после перезапуска и повторную загрузку после
восстановления сервисов.

В конце прошли тесты с `-race`, `go vet`, сборка и все пять запросов
коллекции Postman. Подробное описание запросов к ИИ есть в [AI_USAGE.md](AI_USAGE.md).
