# Лабораторная работа №7 — MinIO Object Storage

REST API для управления каталогом книг с JWT-аутентификацией, OAuth 2.0 (Yandex), кешированием Redis и хранением файлов в MinIO.

## Запуск

```bash
cp .env.example .env
# заполните .env своими значениями
docker-compose up --build
```

Приложение будет доступно на `http://localhost:4200`.  
Swagger UI: `http://localhost:4200/api/docs/index.html` (при `SWAGGER_ENABLED=true`).  
MinIO Console: `http://localhost:9001`.

## Переменные окружения (.env.example)

```env
DB_USER=student
DB_PASSWORD=student_secure_password
DB_NAME=wp_labs

MONGO_URI=mongodb://student:student_secure_password@localhost:27017/wp_labs?authSource=admin
MONGO_DB=wp_labs

JWT_ACCESS_SECRET=change_me_access_secret
JWT_REFRESH_SECRET=change_me_refresh_secret
JWT_ACCESS_EXPIRATION=15m
JWT_REFRESH_EXPIRATION=7d

CLIENT_ID=your_yandex_client_id
CLIENT_SECRET=your_yandex_client_secret
CALLBACK_URL=http://localhost:4200/auth/oauth/yandex/callback

SWAGGER_ENABLED=true

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=redis_secure_password
CACHE_TTL_DEFAULT=300

MINIO_ACCESS_KEY=minio_admin
MINIO_SECRET_KEY=minio_secure_password_change_in_prod
MINIO_BUCKET=wp-labs-files
MAX_FILE_SIZE=10485760
```

## API — эндпоинты

### Аутентификация
| Метод | URI | Описание |
|-------|-----|----------|
| POST | /auth/register | Регистрация |
| POST | /auth/login | Вход (устанавливает cookies) |
| POST | /auth/refresh | Обновление токенов |
| GET  | /auth/whoami | Текущий пользователь |
| POST | /auth/logout | Выход |
| POST | /auth/logout-all | Выход со всех устройств |
| POST | /auth/forgot-password | Запрос сброса пароля |
| POST | /auth/reset-password | Сброс пароля |
| GET  | /auth/oauth/yandex | OAuth через Яндекс |

### Книги (требуется авторизация)
| Метод | URI | Описание |
|-------|-----|----------|
| GET    | /books | Список книг (пагинация) |
| GET    | /books/:id | Книга по ID |
| POST   | /books | Создать книгу |
| PUT    | /books/:id | Полное обновление |
| PATCH  | /books/:id | Частичное обновление |
| DELETE | /books/:id | Soft Delete |

### Файлы (требуется авторизация)
| Метод | URI | Описание |
|-------|-----|----------|
| POST   | /files | Загрузка файла (multipart/form-data, поле `file`) |
| GET    | /files/:fileId | Скачивание файла (поток) |
| DELETE | /files/:fileId | Soft Delete + удаление из MinIO |

### Профиль (требуется авторизация)
| Метод | URI | Описание |
|-------|-----|----------|
| GET  | /profile | Текущий профиль |
| POST | /profile | Обновление профиля (displayName, bio, avatarFileId) |
