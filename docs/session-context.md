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
- Task 1 — completed на ветке `feature/change-003/task-1`. Приняты доменные типы, переходы и тесты. Все замечания закрыты. Тесты, vet, сборка, gofmt и diff check прошли.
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

Перед коммитом Task 1 обновить индекс Git. Затем оформить proposal и design
Change 003 и согласовать оставшиеся задачи. Milestone review всего блока
ещё не проводилось.

## Отложенные вопросы Change 002

Отложены упрощение helpers проверки цифр и единый overflow sentinel между parser'ами.
