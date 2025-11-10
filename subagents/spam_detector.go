package subagents

import (
	"ai-agent/llm"
	"fmt"
)

type SpamDetector struct {
	llmClient *llm.Client
}

func NewSpamDetector(llmClient *llm.Client) *SpamDetector {
	return &SpamDetector{
		llmClient: llmClient,
	}
}

// IsSpam проверяет, является ли письмо спамом
func (s *SpamDetector) IsSpam(subject, sender, content string) (bool, string, error) {
	systemPrompt := `Ты - специалист по определению спама в электронной почте. 
Твоя задача - анализировать письма и определять, являются ли они спамом.

Признаки спама:
- Рекламные рассылки
- Подозрительные отправители
- Фишинг (просьбы ввести пароль, данные карты)
- Письма с подозрительными ссылками
- Массовые рассылки с промо-кодами
- Лотереи, выигрыши, "бесплатные" предложения

НЕ спам:
- Личные письма
- Важные уведомления от известных сервисов
- Письма от коллег, друзей
- Подтверждения заказов
- Транзакции, чеки

Отвечай ТОЛЬКО в формате:
SPAM: <краткая причина>
или
NOT_SPAM: <краткая причина>`

	userMessage := fmt.Sprintf(`Тема: %s
Отправитель: %s
Содержание: %s

Является ли это письмо спамом?`, subject, sender, content)

	messages := []llm.Message{
		{
			Role: "user",
			Content: []llm.ContentItem{
				{
					Type: "text",
					Text: &userMessage,
				},
			},
		},
	}

	response, err := s.llmClient.SendMessage(messages, nil, systemPrompt)
	if err != nil {
		return false, "", fmt.Errorf("LLM request failed: %w", err)
	}

	answer := llm.ExtractTextContent(response)

	// Парсим ответ
	isSpam := len(answer) > 4 && answer[:4] == "SPAM"
	reason := answer
	if len(answer) > 6 {
		reason = answer[6:] // Убираем префикс "SPAM: " или "NOT_SPAM: "
	}

	return isSpam, reason, nil
}


