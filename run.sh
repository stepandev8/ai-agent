#!/bin/bash
# Скрипт для быстрого запуска AI Browser Agent

echo "🤖 AI Browser Agent - Quick Start"
echo "=================================="

# Проверка наличия .env файла
if [ ! -f .env ]; then
    echo "⚠️  Файл .env не найден!"
    echo "Создаю .env (заполните ANTHROPIC_API_KEY вручную)..."
    cat > .env <<'EOF'
ANTHROPIC_API_KEY=
EOF
fi

# Запуск
echo "🚀 Запуск агента..."
go run main.go


