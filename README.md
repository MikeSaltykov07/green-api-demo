# GREEN-API Demo
Тестовое задание Грин-Апи


Здесь есть страница, через которую можно проверить основные методы GREEN-API:

- `getSettings`
- `getStateInstance`
- `sendMessage`
- `sendFileByUrl`

Все запросы идут через локальный backend на Go

## Что внутри

- `apps/frontend` - страница с формой
- `apps/backend` - backend для запросов в GREEN-API
- `infra` - Docker для запуска

## Запуск

Из корня проекта:
```powershell
docker compose -f infra/docker-compose.yml up --build
```


После запуска открыть:
```text
http://localhost:8080
```

## Что нужно для проверки

- `idInstance`
- `apiTokenInstance`
- номер WhatsApp или `chatId`
- публичная ссылка на файл, если проверяешь `sendFileByUrl`

## Полезные команды

Запуск в фоне:
```powershell
docker compose -f infra/docker-compose.yml up -d --build
```

Остановка:
```powershell
docker compose -f infra/docker-compose.yml down
```

Логи:
```powershell
docker compose -f infra/docker-compose.yml logs -f
```

## Скриншоты

### getSettings

![getSettings](./screenshots/1.%20getSettings.png)

### getStateInstance

![getStateInstance](./screenshots/2.%20getStateInstance.png)

### sendMessage

![sendMessage](./screenshots/3.%20sendMessage.png)

Проверка, что сообщение реально дошло:

![verifyMessage](./screenshots/3.%20verifyMessage.jpg)

### sendFileByUrl

![sendFileByUrl](./screenshots/4.%20sendFileByUrl.png)

Проверка, что файл реально дошел:

![verifyFileByUrl](./screenshots/4.%20verifyFileByUrl.jpg)
