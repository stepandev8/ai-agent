package main

import (
	"ai-agent/agent"
	"ai-agent/browser"
	"ai-agent/config"
	"ai-agent/llm"
	"ai-agent/tools"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("🤖 AI Browser Agent")
	fmt.Println("===================")

	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("❌ Failed to load config: %v\n", err)
		fmt.Println("\nПожалуйста, установите переменную окружения ANTHROPIC_API_KEY:")
		fmt.Println("export ANTHROPIC_API_KEY='your-api-key-here'")
		os.Exit(1)
	}

	// Создаем LLM client
	llmClient := llm.NewClient(cfg.AnthropicAPIKey, cfg.ClaudeModel)

	// Создаем браузер
	fmt.Println("\n🌐 Запуск браузера...")
	browserInstance, err := browser.New(cfg.BrowserDataDir)
	if err != nil {
		fmt.Printf("❌ Failed to start browser: %v\n", err)
		os.Exit(1)
	}
	defer browserInstance.Close()

	fmt.Println("✅ Браузер запущен")

	// Создаем tool registry
	toolRegistry := tools.NewRegistry(browserInstance, llmClient)

	// Создаем агента
	mainAgent := agent.NewAgent(llmClient, toolRegistry)

	// Основной цикл взаимодействия
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n" + strings.Repeat("-", 80))
		fmt.Print("\n📝 Введите задачу для агента (или 'exit' для выхода):\n> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("❌ Error reading input: %v\n", err)
			continue
		}

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if strings.ToLower(input) == "exit" || strings.ToLower(input) == "quit" {
			fmt.Println("\n👋 До свидания!")
			break
		}

		// Выполняем задачу
		fmt.Println("\n🚀 Начинаю выполнение задачи...\n")
		err = mainAgent.Run(input)
		if err != nil {
			fmt.Printf("\n❌ Ошибка выполнения: %v\n", err)
		}

		fmt.Println("\n✨ Задача завершена")
	}
}

