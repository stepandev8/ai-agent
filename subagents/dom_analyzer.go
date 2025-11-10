package subagents

import (
	"ai-agent/browser"
	"ai-agent/llm"
	"fmt"
	"strings"
)

type DOMAnalyzer struct {
	llmClient *llm.Client
	browser   *browser.Browser
}

func NewDOMAnalyzer(llmClient *llm.Client, browser *browser.Browser) *DOMAnalyzer {
	return &DOMAnalyzer{
		llmClient: llmClient,
		browser:   browser,
	}
}

// Query анализирует DOM и отвечает на вопрос
func (d *DOMAnalyzer) Query(query string) (string, error) {
	// Получаем упрощенное представление DOM
	dom, err := d.browser.GetSimplifiedDOM()
	if err != nil {
		return "", fmt.Errorf("failed to get DOM: %w", err)
	}

	pageInfo, _ := d.browser.GetPageInfo()

	// Формируем system prompt для DOM sub-agent
	// Проверяем, содержит ли запрос просьбу извлечь большой текст (резюме, вакансию)
	isTextExtractionQuery := strings.Contains(strings.ToLower(query), "извлеки полное") || 
		strings.Contains(strings.ToLower(query), "извлеки содержимое") ||
		strings.Contains(strings.ToLower(query), "полный текст") ||
		strings.Contains(strings.ToLower(query), "резюме") ||
		strings.Contains(strings.ToLower(query), "вакансия") ||
		strings.Contains(strings.ToLower(query), "описание")
	
	var systemPrompt string
	if isTextExtractionQuery {
		// Для запросов на извлечение текста - другой промпт
		systemPrompt = `Ты - специализированный анализатор контента. Твоя задача - извлекать и структурировать информацию из веб-страниц.

Тебе предоставляется извлеченный текст со страницы и список интерактивных элементов.

Важные правила:
1. Если запрашивают резюме - извлеки: опыт работы, навыки, образование, достижения, контакты
2. Если запрашивают вакансию - извлеки: название позиции, требования, обязанности, условия работы, зарплата
3. Структурируй информацию четко и понятно
4. Сохрани всю важную информацию - не пропускай детали
5. Отвечай на русском языке
6. Если информация не найдена - укажи это явно

Формат ответа:
=== НАЗВАНИЕ РАЗДЕЛА ===
Информация из этого раздела

=== СЛЕДУЮЩИЙ РАЗДЕЛ ===
...`
	} else {
		// Стандартный промпт для поиска элементов
		systemPrompt = `Ты - специализированный DOM-анализатор. Твоя задача - анализировать КЛИКАБЕЛЬНЫЕ элементы страницы и отвечать на вопросы.

Тебе предоставляется список всех интерактивных элементов (кнопки, ссылки, поля ввода) с их селекторами и текстом.

Важные правила:
1. Отвечай КРАТКО и ТОЧНО - сразу давай селектор
2. ВСЕГДА указывай точный CSS селектор из списка
3. Если спрашивают "есть ли элемент X" - ответь "Да, селектор: .class" или "Нет, не найдено"
4. Если нужно перечислить - перечисли ТОЛЬКО релевантные элементы с селекторами
5. Отвечай на русском языке

Примеры ответов:
- "Да, есть кнопка 'Войти', селектор: .login-button"
- "Да, есть поле поиска, селектор: #search-input"  
- "Найдено 3 кнопки добавления: 1) селектор: .add-btn-1, 2) селектор: .add-btn-2, 3) селектор: .add-btn-3"
- "Не найдено элементов с адресом"`
	}

	// Создаем сообщение для sub-agent
	var userMessage string
	if isTextExtractionQuery {
		// Для запросов на извлечение текста - включаем весь текст страницы
		pageText, err := d.browser.GetPageText()
		if err == nil {
			userMessage = fmt.Sprintf(`Информация о странице:
%s

=== ИЗВЛЕЧЕННЫЙ ТЕКСТ СТРАНИЦЫ ===
%s

=== КЛИКАБЕЛЬНЫЕ ЭЛЕМЕНТЫ ===
%s

Вопрос: %s

Извлеки запрашиваемую информацию из текста страницы и структурируй её.`, pageInfo, pageText, dom, query)
		} else {
			// Fallback если не удалось извлечь текст
			userMessage = fmt.Sprintf(`Информация о странице:
%s

Список ВСЕХ кликабельных элементов на странице (кнопки, ссылки, поля):
%s

Вопрос: %s

Попробуй извлечь информацию из доступных элементов.`, pageInfo, dom, query)
		}
	} else {
		// Стандартное сообщение для поиска элементов
		userMessage = fmt.Sprintf(`Информация о странице:
%s

Список ВСЕХ кликабельных элементов на странице (кнопки, ссылки, поля):
%s

Вопрос: %s

Найди нужный элемент в списке и верни его селектор.`, pageInfo, dom, query)
	}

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

	// Отправляем запрос к Claude
	response, err := d.llmClient.SendMessage(messages, nil, systemPrompt)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}

	// Извлекаем текстовый ответ
	answer := llm.ExtractTextContent(response)
	if answer == "" {
		return "DOM Sub-agent не смог проанализировать страницу", nil
	}

	return answer, nil
}

