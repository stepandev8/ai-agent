package context

import (
	"ai-agent/llm"
)

type Manager struct {
	maxHistoryMessages int
	currentTokens      int
	maxTokens          int
}

func NewManager() *Manager {
	return &Manager{
		maxHistoryMessages: 200,  // Увеличиваем лимит, чтобы не сокращать слишком рано
		maxTokens:          150000, // Увеличиваем лимит токенов
	}
}

// ShouldTruncate проверяет, нужно ли сократить историю
func (m *Manager) ShouldTruncate(messages []llm.Message) bool {
	return len(messages) > m.maxHistoryMessages
}

// TruncateMessages сокращает историю сообщений, сохраняя целостность структуры
func (m *Manager) TruncateMessages(messages []llm.Message) []llm.Message {
	if len(messages) <= m.maxHistoryMessages {
		return messages
	}

	// Просто оставляем последние N сообщений без первого
	// Это проще и не нарушает структуру tool_use/tool_result
	keepRecent := m.maxHistoryMessages
	startIndex := len(messages) - keepRecent
	
	if startIndex < 0 {
		startIndex = 0
	}
	
	// Убедимся что начинаем с user message, а не с assistant
	for startIndex < len(messages) && messages[startIndex].Role == "assistant" {
		startIndex++
	}
	
	truncated := messages[startIndex:]
	
	return truncated
}

// EstimateTokens примерно оценивает количество токенов
func (m *Manager) EstimateTokens(messages []llm.Message) int {
	// Грубая оценка: 1 токен ≈ 4 символа
	totalChars := 0
	for _, msg := range messages {
		for _, content := range msg.Content {
			if content.Text != nil {
				totalChars += len(*content.Text)
			}
		}
	}
	return totalChars / 4
}

