#!/bin/bash
# Скрипт для полной установки AI Browser Agent

echo "🤖 AI Browser Agent - Installation"
echo "==================================="

# Установка Go зависимостей
echo ""
echo "📦 Установка Go зависимостей..."
go mod download
go mod tidy

# Установка Playwright браузеров
echo ""
echo "🌐 Установка Playwright и Chromium..."
echo "Это может занять несколько минут..."
go run github.com/playwright-community/playwright-go/cmd/playwright@v0.4201.1 install --with-deps chromium

# Создание .env если его нет
if [ ! -f .env ]; then
    echo ""
    echo "🔑 Создание .env файла (заполните ANTHROPIC_API_KEY вручную)..."
    cat > .env <<'EOF'
ANTHROPIC_API_KEY=
EOF
    echo "✅ .env файл создан"
fi

# Создание директорий
echo ""
echo "📁 Создание рабочих директорий..."
mkdir -p browser-data
mkdir -p screenshots

# Компиляция
echo ""
echo "🔨 Компиляция проекта..."
go build -o ai-agent

echo ""
echo "✅ Установка завершена!"
echo ""
echo "Для запуска используйте:"
echo "  ./run.sh"
echo "или"
echo "  go run main.go"


