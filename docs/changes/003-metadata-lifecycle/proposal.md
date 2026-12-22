# Change 003: Metadata and Lifecycle Domain

## Статус

- Статус: proposed
- Версия: 0.1

## Проблема

После завершения domain-модели lifecycle состояние контейнера существует только
в памяти. Runtime не может сохранить результат запуска, показать состояние
завершённого контейнера или безопасно продолжить работу после следующего
вызова CLI.

## Цель

Добавить минимальный файловый repository для постоянного хранения
`ContainerRecord`: metadata контейнера и его lifecycle state. Repository должен
скрывать filesystem details от application/domain layers и обеспечивать
атомарную замену записи.

## Пользовательская ценность

Сохранённая запись позволит будущим командам `list`, `inspect`, `stop` и
recovery отличать контейнеры друг от друга, видеть результат завершения и
получать понятную диагностику повреждённого или отсутствующего состояния.

## Scope

В change входит:

- контракт repository без Linux system calls;
- файловая реализация в отдельном storage package;
- schema version записи;
- операции create, get, update, list и delete;
- безопасная валидация container ID;
- атомарная запись `record.json`;
- unit tests на временной директории.

## Не входит

- запуск процессов, namespaces, mounts и cgroups;
- stale PID detection и автоматическое recovery;
- межпроцессные блокировки;
- CLI-команды `list`, `inspect`, `stop`;
- SQLite или другая database implementation;
- изменение lifecycle transition rules из Task 1.

## Критерий успеха

Application layer может создать, прочитать, обновить, перечислить и удалить
`ContainerRecord` через repository interface. Повреждённая, неполная или
неизвестная по версии запись не интерпретируется молча, а запись не остаётся
частично записанным JSON после ошибки до rename.

