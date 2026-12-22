# Change 003: Metadata and Lifecycle Domain — Design

## Решение

Приложение определяет `ContainerRepository` в `internal/app/storage`.
Домен предоставляет типы данных. Файловый адаптер в `internal/storage/file`
реализует контракт по сигнатурам методов без импорта приложения. Адаптер
получает state directory через конструктор; default `/var/lib/cocker` остаётся
ответственностью composition root и не зашивается в операции repository.

## Контракт

[Контракт приложения](../../../internal/app/storage/storage.go)

```go
type ContainerRepository interface {
	Create(ctx context.Context, record domain.ContainerRecord) error
	Get(ctx context.Context, id domain.ContainerID) (domain.ContainerRecord, error)
	List(ctx context.Context) ([]domain.ContainerRecord, error)
	Update(ctx context.Context, record domain.ContainerRecord) error
	Delete(ctx context.Context, id domain.ContainerID) error
}
```

`ContainerMetadata.ID`, `Get` и `Delete` используют `domain.ContainerID`.

Операции должны возвращать различимые sentinel errors для отсутствующей записи,
уже существующей записи, повреждённого JSON, неизвестной schema version и
недопустимого ID. Исходные filesystem errors сохраняются через wrapping.

## Формат хранения

Для каждого контейнера используется отдельный каталог:

```text
<state-dir>/containers/<id>/record.json
```

`record.json` содержит envelope:

```json
{
  "schema_version": 1,
  "metadata": {},
  "state": {}
}
```

Это схема оболочки. Внутри `internal/storage/file` отдельные DTO описывают
metadata, полную конфигурацию, переменные окружения, лимиты и квоту CPU,
пространства имён, ввод-вывод, состояние и диагностику. Ключи заданы явно
в snake_case, например `host_pid`, `cpu_quota` и `cleanup_error`.
Время записывается в RFC 3339 с дробной частью до наносекунд. Значения
`null`, пустой список и нулевой код завершения различаются.

`Create` проверяет запись и кодирует её до создания каталога ID.
`Get` проверяет [версию схемы](../../architecture/metadata-storage.md#versioning)
до преобразования вложенных полей. Версия 1 является первой официальной
версией формата; другие версии не мигрируются автоматически.
ID должен совпадать с именем каталога. При записи и восстановлении проверяются
ID, `ContainerSpec.Validate()`, известный статус и ненулевые `created_at` и
`updated_at`. Код выхода и сигнал взаимоисключающие. Для `stopped` требуется
один из них, для `failed` обязательна основная ошибка. Нарушение этих условий
в сохранённом файле даёт `ErrCorruptRecord`.

## Создание и обновление

`Create` создаёт container directory только после проверки ID и отклоняет
существующую запись. `Update` требует существующую запись и не меняет исходный
record в памяти.

`NewRepository` создаёт отсутствующие `state-dir` и `containers`, повторно
открывает существующие директории и отклоняет другие типы filesystem objects,
включая symlink.

Запись выполняется так:

1. сериализовать полный envelope в память;
2. создать временный файл внутри каталога контейнера;
3. записать bytes и закрыть файл;
4. заменить `record.json` через `os.Rename` в том же каталоге;
5. удалить временный файл при ошибке.

Вызов `Sync` каталога не является частью первой implementation task, если это
необходимо для переносимости unit tests; durability limitation фиксируется в
task result.

## List и порядок

`List` читает только директории контейнеров, сортирует записи по стабильному
ключу (`ID`) и возвращает ошибку повреждённой записи с контекстом ID. Молчаливое
пропускание записи запрещено. Несуществующий `containers` трактуется как
пустой repository, если root state directory уже сконфигурирован корректно.

## Безопасность пути

Перед построением пути адаптер вызывает `ContainerID.Validate`, поскольку
прямое преобразование строки в `ContainerID` обходит конструктор.
Правила заданы в [модели хранения](../../architecture/metadata-storage.md#файловая-структура).
Чтение `record.json` выполняется через `os.OpenInRoot`, rooted в `containers`,
поэтому symlink внутри repository не может вывести `Get` за границу этого
каталога.

## Permissions файловой структуры

Режимы доступа определяет [ADR-0005](../../adr/0005-runtime-state-directory.md).
Константы принадлежат файловому адаптеру `internal/storage/file`.

```text
state-dir:             0700
state-dir/containers:  0700
containers/<id>:       0700
record.json:           0600
```

Эти значения ограничивают чтение metadata другими пользователями. Фактические
права могут быть дополнительно сужены `umask`; storage не должен рассчитывать,
что `umask` расширит права. Групповой доступ и ownership policy остаются
отдельным deployment/security решением.

## Ошибки и частичные операции

- ошибка encode не создаёт или не заменяет текущий record;
- ошибка записи оставляет старый `record.json` нетронутым;
- ошибки файловой системы сохраняют причину, а повреждённый JSON даёт `ErrCorruptRecord`;
- неизвестная версия возвращается отдельно от JSON syntax error;
- `Delete` не удаляет каталог по недопустимому ID;
- удаление отсутствующей записи возвращает not-found, без широкого recursive
  удаления.

## Зависимости и границы

Storage использует стандартную библиотеку Go (`context`, `encoding/json`,
`os`, `path/filepath`, `sort`) и не вызывает Linux API. Domain не зависит от
storage. Composition root позднее свяжет state-dir и repository.

## Проверки

Unit tests должны покрывать:

- round-trip record;
- create duplicate, get/update missing и delete;
- invalid IDs, включая traversal attempts;
- corrupted JSON и unknown schema version;
- deterministic list order;
- update atomicity на уровне observable result.

Команды: `gofmt -w`, `go test ./... -count=1`, `go vet ./...`,
`go build -o /dev/null ./cmd/cocker` и `git diff HEAD --check`.

