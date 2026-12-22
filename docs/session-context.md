# Session context

## Project

`cocker` — Linux-only учебный container runtime с production-oriented архитектурой.

## Current status

- Репозиторий создан с нуля.
- Базовый process runner завершён. В блоке конфигурации завершены Tasks 1–5. Milestone review change 002 пройден после исправления validation пустого executable.
- Product vision, architecture overview и lifecycle specification подготовлены.
- ADR-0001 зафиксировал cgroup v2 как модель для MVP.
- ADR-0002 зафиксировал запуск MVP от root с архитектурной подготовкой к rootless mode.
- ADR-0003 зафиксировал Go 1.26 как минимальную поддерживаемую версию.
- ADR-0004 зафиксировал CLI-флаги и JSON-файл как источники конфигурации с единой ContainerSpec.
- ADR-0005 зафиксировал `/var/lib/cocker` как default runtime state directory с `--state-dir` override.
- ADR-0006 зафиксировал `os/exec` и внутренний child mode для создания процесса и настройки namespaces.
- ADR-0007 зафиксировал mount namespace и `pivot_root` как основную модель rootfs для MVP.
- Архитектурный review завершён; end-to-end flow согласован и готов к декомпозиции changes.
- Git flow зафиксирован в `docs/development/git-flow.md`: `master` — stable, `develop` — latest checked, рабочие ветки создаются от `develop`.
- Реальная process структура уточнена: contract находится в `internal/runtime/process`, Linux implementation — в `internal/platform/linux/process/runner_linux.go`, composition root — в `cmd/cocker/main.go`.
- Change 002 влит в develop (`3b50518`). [Результаты задач и milestone review](changes/002-container-config/tasks.md).
- Активный блок — [Change 003 — Metadata and Lifecycle Domain](changes/003-metadata-lifecycle/tasks.md).
- Task 1 завершена и влита в develop через PR #5 (`20dbd23`). Приняты доменные типы, переходы и тесты.
- Task 2 — File metadata repository в работе на `feature/change-003/task-2`, последний коммит кода `d398b53`. Подготовлены [proposal](changes/003-metadata-lifecycle/proposal.md) и [design](changes/003-metadata-lifecycle/design.md).
- Добавлены `ContainerID.Validate` и ошибки. В `internal/storage/file` начаты `NewRepository`, `Create`, `Get` и тесты создания. При сравнении времени после JSON используется `time.Time.Equal`.
- Согласовано и перенесено в рабочем дереве после `6e185f9` — контракт `ContainerRepository` принадлежит потребителю в `internal/app/storage`, константы прав доступа принадлежат адаптеру `internal/storage/file`. См. [структуру пакетов](architecture/package-structure.md).
- По [ADR-0005](adr/0005-runtime-state-directory.md) каталоги создаются с `0700`, `record.json` с `0600` до применения `umask`. Путь записи — `<state-dir>/containers/<id>/record.json`.
- Согласованы отдельные DTO всех вложенных типов и ручное преобразование в файловом адаптере. Первая официальная схема имеет версию 1 и использует snake_case. Неподдерживаемые версии возвращают `ErrUnknownSchema`, миграции пока нет.
- 2026-12-22 завершена и принята подзадача `ContainerRecord validation + schema v1 + NewRepository/Create/Get`. Repository создаёт и повторно открывает state directory, проверяет тип каталогов, сохраняет filesystem causes и ограничивает права `0700/0600`. `Get` использует `os.OpenInRoot` и не читает `record.json` через symlink за пределами `containers`. Проверены JSON на диске, цикл `Create → Get`, ошибки формата и отсутствие filesystem mutation при ошибке encode.
- Формат сопровождения зафиксирован: по умолчанию давать сигнатуры, цели, стартовые детали, assertions и команды проверки без полного листинга кода.
- После завершения каждого связанного блока задач требуется отдельное большое milestone review до начала следующего блока.
- Границы блоков определяет агент до реализации и явно фиксирует цель, задачи, критерий завершения, исключения и проверки.
- Блок `Basic Process Runner` реализован и прошёл milestone review: Go module, runtime process contract, Linux runner, CLI `run`, runner tests и CLI tests включают проверку приоритета `Canceled` над диагностическим `Signal`.

## Agreed constraints

- При каждой новой сессии агент после чтения этого файла должен до начала работы ознакомиться с документацией из `docs/development/`, начиная с `workflow.md`.
- Разработка и запуск ориентированы на Ubuntu/Linux.
- Код пишет пользователь вручную.
- Работа ведётся через спецификации, design-документы и небольшие задачи.
- Основной API — стандартная библиотека Go.
- Низкоуровневый доступ к Linux выполняется через `golang.org/x/sys/unix`.
- Абстракции runtime, storage и platform должны позволять дальнейшее расширение.
- Каждая задача сопровождается краткой справкой по нужным темам Go и Linux.
- Все решения и текущий прогресс должны быть доступны следующей сессии без обращения к истории чата.

## Next step

Следующий блок Task 2 — атомарная запись и cleanup при ошибках. Запись должна
готовить temporary file внутри container directory, закрывать его и заменять
`record.json` через rename; при любой ошибке temporary file удаляется, а
существующая запись остаётся неизменной. После этого остаются `Update`, `List`
и `Delete`.
Итоговое milestone review Change 003 ещё не проводилось.

## Отложенные вопросы Change 002

Отложены упрощение helpers проверки цифр и единый overflow sentinel между parser'ами.
