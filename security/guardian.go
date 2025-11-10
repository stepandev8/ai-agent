package security

import (
	"ai-agent/llm"
	"strings"
)

type Guardian struct {
	destructiveKeywords []string
}

func NewGuardian() *Guardian {
	return &Guardian{
		destructiveKeywords: []string{
			// Русские
			"удали", "удал", "delete", "remove",
			"оплат", "pay", "купи", "buy", "purchase",
			"отправ", "send", "submit",
			"подтверд", "confirm",
			"очист", "clear",
			// Английские
			"payment", "checkout", "order",
			"transfer", "перевод",
		},
	}
}

// IsDestructive проверяет, является ли действие деструктивным
func (g *Guardian) IsDestructive(toolCall llm.ToolCall) bool {
	// Проверяем имя инструмента
	if toolCall.Name == "click_element" {
		// Проверяем селектор на деструктивные ключевые слова
		if selector, ok := toolCall.Input["selector"].(string); ok {
			selectorLower := strings.ToLower(selector)
			for _, keyword := range g.destructiveKeywords {
				if strings.Contains(selectorLower, keyword) {
					return true
				}
			}
		}
	}

	// Проверяем type_text на опасные данные
	if toolCall.Name == "type_text" {
		if text, ok := toolCall.Input["text"].(string); ok {
			textLower := strings.ToLower(text)
			// Проверяем, не вводим ли мы платежные данные
			if strings.Contains(textLower, "card") || strings.Contains(textLower, "карт") ||
				strings.Contains(textLower, "cvv") || strings.Contains(textLower, "password") {
				return true
			}
		}
	}

	return false
}

// GetActionDescription возвращает описание действия для пользователя
func (g *Guardian) GetActionDescription(toolCall llm.ToolCall) string {
	switch toolCall.Name {
	case "click_element":
		if selector, ok := toolCall.Input["selector"].(string); ok {
			return "Click on element: " + selector
		}
	case "type_text":
		if selector, ok := toolCall.Input["selector"].(string); ok {
			if text, ok := toolCall.Input["text"].(string); ok {
				return "Type '" + text + "' into: " + selector
			}
		}
	}
	return toolCall.Name
}


