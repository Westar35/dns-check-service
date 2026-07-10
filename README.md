# dns-check-service

Сервис подтверждения владения доменом через DNS TXT-запись (по аналогии с Google/Yandex Search Console). Пользователь передаёт домен, сервис выдаёт TXT-запись для DNS-зоны, после добавления записи проверяет её и сохраняет факт подтверждения за аккаунтом.

Стек: Go, Protocol Buffers + [ConnectRPC](https://connectrpc.com/) (генерация через [buf](https://buf.build/)), MongoDB.

## Как это работает

1. `GetDomainVerificationRecord` — по домену возвращает TXT-запись (`record_name`/`record_value`), которую нужно добавить в DNS-зону. В базу не пишет.
2. Пользователь добавляет TXT-запись в DNS-зону своего домена.
3. `VerifyDomain` — резолвит DNS, ищет ожидаемую запись. Если нашёл — сохраняет подтверждение за текущим `Account ID`; если нет — возвращает `NOT_VERIFIED`, ничего не меняя в базе.
4. `GetDomainStatus` / `ListVerifiedDomains` — чтение статуса/списка подтверждённых доменов текущего аккаунта.
5. `DeleteDomainVerification` — идемпотентное удаление подтверждения текущего аккаунта.

`Account ID` передаётся в заголовке `Account-Id` на каждый запрос (кроме `/healthz`).

## Запуск локально

Требуется Docker (для MongoDB) и Go 1.25+.

```
make mongo-up   # поднимает MongoDB в контейнере на localhost:27017
make run        # go run ./cmd
```

| Переменная | Дефолт | Назначение |
|---|---|---|
| `HTTP_ADDR` | `:8080` | адрес, на котором слушает HTTP-сервер |
| `MONGO_URI` | `mongodb://localhost:27017` | строка подключения к MongoDB |
| `MONGO_DATABASE` | `dns-check-service` | имя базы |
| `MONGO_COLLECTION` | `domains` | имя коллекции |
| `DNS_SERVERS` | `8.8.8.8:53` | DNS-сервер для проверки TXT-записей |

## Проверка через curl

```
curl -X POST http://localhost:8080/site_verification.v1.SiteVerificationService/GetDomainVerificationRecord \
  -H "Content-Type: application/json" \
  -H "Account-Id: test-account" \
  -d '{"domain":"example.com"}'
```

Health-check (без заголовка `Account-Id`):
```
curl http://localhost:8080/healthz
```

## Регенерация proto-контракта

После изменения `proto/site_verification/v1/site_verification.proto`:
```
make proto   # buf generate
```

## Docker

```
make docker-build
docker run --rm -p 8080:8080 --env MONGO_URI=mongodb://host.docker.internal:27017 dns-check-service
```
