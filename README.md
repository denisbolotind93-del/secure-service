# Secure Service (REST API на Go)

Безопасный сервис аутентификации с хешированием паролей (\crypt\), JWT-токенами и защитой от SQL-инъекций.

## Быстрый запуск

1. Скопируйте \.env.example\ в \.env\ и при необходимости обновите \JWT_SECRET\ (минимум 32 символа):
   \\\powershell
   copy .env.example .env
   \\\
2. Запустите PostgreSQL в Docker:
   \\\powershell
   docker-compose up -d
   \\\
3. Установите зависимости и запустите сервер:
   \\\powershell
   go mod tidy
   go run .
   \\\

## API Эндпоинты
- \GET /health\ — проверка статуса сервера
- \POST /register\ — регистрация нового пользователя
- \POST /login\ — аутентификация и получение JWT-токена
- \GET /profile\ — получение профиля (требуется заголовок \Authorization: Bearer <token>\)
