# Metadata and Lifecycle Domain

## Task 1 — Domain lifecycle model and state transitions — completed

### Цель и предусловия

На основе готового `ContainerSpec` представить сведения о контейнере и его
жизненный цикл в `internal/domain`. Единые правила переходов позволяют
проверять запуск, остановку и ошибки без процессов, файлового хранилища и root.

Основание — [спецификация состояний](../../specs/container-lifecycle/states.md),
[модель metadata](../../architecture/metadata-storage.md) и
[момент фиксации состояния](../../architecture/state-timing.md).

### Компоненты и термины

- `lifecycle.go` задаёт шесть статусов и разрешённые переходы. Из конечных
  состояний `stopped` и `failed` переходов нет.
- `metadata.go` и `record.go` связывают идентификатор, конфигурацию, ресурсы
  и временные отметки контейнера с текущим состоянием.
- `state.go` содержит `ContainerState` и `StoredError` — снимок диагностики.
  Методы Go получают копию структуры по значению. Указатели при этом
  копируются поверхностно, поэтому новые значения результата процесса
  и ошибки очистки копируются отдельно.
- `errors/invalid_transition.error.go` определяет `InvalidTransitionError`.

### Приёмка и вопросы ревью

- Проверяют ли `BeginStarting`, `MarkRunning`, `BeginStopping`, `RecordExit` и
  `Fail` допустимость перехода через общий приватный метод `transition`?
- Обновляется ли `UpdatedAt` при успехе? Возвращается ли исходное состояние
  при ошибке с доступными через `errors.As` статусами запрещённого перехода?
- Сохраняет ли `RecordExit` ровно один результат завершения и причину остановки?
  Разделяет ли `Fail` основную ошибку и ошибку очистки?

### Результат

Task 1 принята после повторного ревью. Все замечания закрыты.
`lifecycle_test.go` проверяет 8 разрешённых и 28 запрещённых пар статусов,
а также неизвестные значения. `state_test.go` проверяет результаты операций,
возврат исходного состояния при ошибках, очистку устаревших значений
и независимость от входных указателей.

При финальном ревью успешно выполнены `go test ./... -count=1`, `go vet ./...`,
`go build -o /dev/null ./cmd/cocker`, `gofmt -l internal/domain` и
`git diff HEAD --check`. Привилегированные проверки не требуются.
Milestone review Change 003 остаётся отдельным этапом.

## Task 2 — File metadata repository — in progress

### Цель и предусловия

Сохранить `ContainerRecord` в файловом state directory через отдельный
repository contract. Задача использует domain-типы из Task 1 и требования
документов [metadata storage](../../architecture/metadata-storage.md),
[state timing](../../architecture/state-timing.md) и ADR-0005.

### Компоненты и термины

- `ContainerRepository` — application-facing контракт CRUD и list без
  filesystem details.
- `ContainerID` — валидируемый ключ контейнера, который не может выйти за
  пределы `containers/<id>`.
- `record envelope` — JSON-объект со `schema_version`, `metadata` и `state`.
- `atomic replace` — запись временного файла в том же каталоге и замена через
  `rename`, чтобы текущий record не стал частичным JSON.
- `corrupt record` — существующий файл, который нельзя декодировать или
  проверить по schema version.

### Предусловия

- Task 1 принята;
- proposal и design Change 003 согласованы;
- repository получает state directory явно, без hardcoded production path.

### Изменяемые компоненты

- `internal/domain` для `ContainerID` и моделей записи;
- `internal/app/storage` для контракта `ContainerRepository` на стороне потребителя;
- `internal/storage/file` для файловой реализации и констант прав доступа;
- unit tests storage;
- этот task result и `docs/session-context.md` после завершения.

### Критерии приёмки

- round-trip сохраняет и возвращает metadata/state без потери значений;
- duplicate create, missing get/update/delete и invalid ID возвращают
  различимые ошибки;
- schema version записывается и проверяется при чтении;
- corrupted JSON и unknown version не интерпретируются как пустой record;
- list возвращает записи в детерминированном порядке и не скрывает corruption;
- update заменяет запись атомарно на уровне наблюдаемого результата;
- repository не содержит Linux system calls и не знает default state path;
- tests используют `t.TempDir()`.

### Способ проверки

```text
gofmt -w <изменённые Go-файлы>
go test ./... -count=1
go vet ./...
go build -o /dev/null ./cmd/cocker
git diff HEAD --check
```

Privileged integration tests для Task 2 не требуются.

### Вопросы для code review

- Проверяется ли ID до любой операции с filesystem path?
- Сохраняет ли update старый record при ошибке подготовки новой записи?
- Различаются ли not-found, duplicate, corrupt и unknown-version errors через
  `errors.Is`/`errors.As`?
- Не зависит ли list от порядка `os.ReadDir`?
- Не протекают ли storage DTO и JSON tags в domain API?

### Результат

Промежуточный результат от 2026-12-22. В `Create` и `Get` подключены отдельные
DTO схемы 2 и ручное преобразование вложенных полей. Тесты сверяют JSON
с независимым образцом, проверяют цикл записи и чтения, диагностику ошибок,
отсутствующую запись, неверный ID, повреждённые данные и версии 1 и 99.
`go test ./... -count=1`, `go vet ./...` и `go build -o /dev/null ./cmd/cocker` прошли.
Task 2 остаётся открытой до завершения остальных операций и ревью.
