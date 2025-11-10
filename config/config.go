package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AnthropicAPIKey string
	BrowserDataDir  string
	ClaudeModel     string
}

func Load() (*Config, error) {
	// Загружаем .env файл (игнорируем ошибку, если файла нет)
	_ = godotenv.Load()

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable is required")
	}

	browserDataDir := os.Getenv("BROWSER_DATA_DIR")
	if browserDataDir == "" {
		browserDataDir = "./browser-data"
	}

	claudeModel := os.Getenv("CLAUDE_MODEL")
	if claudeModel == "" {
		claudeModel = "claude-sonnet-4-5-20250929" // Default model
	}

	return &Config{
		AnthropicAPIKey: apiKey,
		BrowserDataDir:  browserDataDir,
		ClaudeModel:     claudeModel,
	}, nil
}

