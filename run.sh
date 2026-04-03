#!/bin/bash

echo "========================================="
echo "     LASTOP Project Launcher"
echo "========================================="
echo ""

# Проверка наличия Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker не установлен!"
    echo "Установите Docker Desktop или OrbStack"
    exit 1
fi

# Проверка наличия Go
if ! command -v go &> /dev/null; then
    echo "❌ Go не установлен!"
    echo "Установите Go: brew install go"
    exit 1
fi

echo "✅ Проверка зависимостей пройдена"
echo ""

# Запуск базы данных
echo "📦 Запуск PostgreSQL..."
docker-compose up -d postgres

# Ожидание готовности БД
echo "⏳ Ожидание запуска базы данных..."
sleep 5

# Запуск бэкенда в фоне
echo "🔧 Запуск Go сервера..."
cd backend
go mod download
go run main.go &
BACKEND_PID=$!
cd ..

# Ожидание запуска бэкенда
sleep 3

# Запуск фронтенда
echo "🌐 Запуск фронтенда..."
if command -v live-server &> /dev/null; then
    cd frontend
    live-server --port=3000 &
    FRONTEND_PID=$!
    cd ..
else
    echo "⚠️ Live Server не установлен. Установите: npm install -g live-server"
    echo "Или откройте frontend/index.html в браузере вручную"
fi

echo ""
echo "========================================="
echo "✅ Проект успешно запущен!"
echo "========================================="
echo "📱 Фронтенд: http://localhost:3000"
echo "🔌 Бэкенд API: http://localhost:8080"
echo "🗄️ База данных: localhost:5432"
echo ""
echo "📝 Тестовые данные:"
echo "   Email: demo@lastop.com"
echo "   Пароль: demo123"
echo ""
echo "🛑 Для остановки нажмите Ctrl+C"
echo "========================================="

# Ожидание сигнала остановки
trap 'echo ""; echo "🛑 Остановка проекта..."; docker-compose down; kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; exit 0' INT

wait