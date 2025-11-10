package tools

import (
	"ai-agent/browser"
	"ai-agent/llm"
	"ai-agent/subagents"
	"encoding/json"
	"fmt"
)

type Registry struct {
	browser      *browser.Browser
	domAgent     *subagents.DOMAnalyzer
	visionAgent  *subagents.VisionAnalyzer
	spamAgent    *subagents.SpamDetector
	useVision    bool
}

func NewRegistry(browser *browser.Browser, llmClient *llm.Client) *Registry {
	return &Registry{
		browser:      browser,
		domAgent:     subagents.NewDOMAnalyzer(llmClient, browser),
		visionAgent:  subagents.NewVisionAnalyzer(llmClient, browser),
		spamAgent:    subagents.NewSpamDetector(llmClient),
		useVision:    false, // По умолчанию используем DOM (быстрее и точнее)
	}
}

// GetTools возвращает список всех доступных инструментов для Claude
func (r *Registry) GetTools() []llm.Tool {
	return []llm.Tool{
		{
			Name:        "navigate_to_url",
			Description: "Переход на указанный URL. Используй этот инструмент для открытия веб-страниц.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{
						"type":        "string",
						"description": "URL для перехода (например, https://lavka.yandex.ru)",
					},
				},
				"required": []string{"url"},
			},
		},
		{
			Name:        "query_dom",
			Description: "Анализирует текущую страницу и отвечает на вопросы о её содержимом. Используй этот инструмент для поиска элементов, получения селекторов, извлечения текста. Особенно полезен для извлечения резюме и описаний вакансий. Примеры вопросов: 'Есть ли на странице поле поиска? Какой у него селектор?', 'Какие товары отображаются?', 'Где находится кнопка корзины?', 'Извлеки полное содержимое резюме: опыт работы, навыки, образование', 'Извлеки полное описание вакансии: требования, обязанности, условия работы'",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Вопрос о содержимом страницы. Для извлечения больших текстов (резюме, вакансии) используй запросы вида: 'Извлеки полное содержимое резюме' или 'Извлеки полное описание вакансии'",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "extract_page_text",
			Description: "Извлекает весь видимый текстовый контент со страницы. Используй этот инструмент для получения полного текста резюме, описаний вакансий или других больших текстовых блоков. После извлечения текста используй эту информацию для генерации персонализированных сообщений.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "click_element",
			Description: "Выполняет клик по элементу на странице. Используй CSS селектор, полученный из query_dom.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"selector": map[string]any{
						"type":        "string",
						"description": "CSS селектор элемента для клика (например, '#search-button', '.cart-link')",
					},
				},
				"required": []string{"selector"},
			},
		},
		{
			Name:        "type_text",
			Description: "Вводит текст в поле ввода. Сначала используй query_dom для получения селектора поля.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"selector": map[string]any{
						"type":        "string",
						"description": "CSS селектор поля ввода",
					},
					"text": map[string]any{
						"type":        "string",
						"description": "Текст для ввода",
					},
				},
				"required": []string{"selector", "text"},
			},
		},
		{
			Name:        "wait",
			Description: "Ожидает указанное количество секунд. Используй для загрузки динамического контента.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"seconds": map[string]any{
						"type":        "number",
						"description": "Количество секунд для ожидания",
					},
				},
				"required": []string{"seconds"},
			},
		},
		{
			Name:        "take_screenshot",
			Description: "Создает скриншот текущей страницы для отладки.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"full_page": map[string]any{
						"type":        "boolean",
						"description": "Делать скриншот всей страницы или только видимой части",
					},
				},
				"required": []string{"full_page"},
			},
		},
	}
}

// Execute выполняет tool call
func (r *Registry) Execute(toolCall llm.ToolCall) (string, error) {
	switch toolCall.Name {
	case "navigate_to_url":
		return r.executeNavigate(toolCall.Input)
	case "query_dom":
		return r.executeQueryDOM(toolCall.Input)
	case "extract_page_text":
		return r.executeExtractPageText(toolCall.Input)
	case "click_element":
		return r.executeClick(toolCall.Input)
	case "type_text":
		return r.executeType(toolCall.Input)
	case "wait":
		return r.executeWait(toolCall.Input)
	case "take_screenshot":
		return r.executeScreenshot(toolCall.Input)
	default:
		return "", fmt.Errorf("unknown tool: %s", toolCall.Name)
	}
}

func (r *Registry) executeNavigate(input map[string]any) (string, error) {
	url, ok := input["url"].(string)
	if !ok {
		return "", fmt.Errorf("invalid url parameter")
	}

	err := r.browser.Navigate(url)
	if err != nil {
		return "", fmt.Errorf("navigation failed: %w", err)
	}

	pageInfo, _ := r.browser.GetPageInfo()
	return fmt.Sprintf("Successfully navigated to %s\n%s", url, pageInfo), nil
}

func (r *Registry) executeQueryDOM(input map[string]any) (string, error) {
	query, ok := input["query"].(string)
	if !ok {
		return "", fmt.Errorf("invalid query parameter")
	}

	// DOM анализатор сам определит, нужно ли извлекать текст, основываясь на запросе
	// Поэтому просто передаем запрос напрямую
	
	// Используем Vision Analyzer для анализа скриншота
	if r.useVision {
		return r.visionAgent.Query(query)
	}
	
	// Используем DOM анализ (он сам обработает запросы на извлечение текста)
	return r.domAgent.Query(query)
}

func (r *Registry) executeExtractPageText(input map[string]any) (string, error) {
	text, err := r.browser.GetPageText()
	if err != nil {
		return "", fmt.Errorf("failed to extract page text: %w", err)
	}
	
	return fmt.Sprintf("Извлеченный текст со страницы:\n%s", text), nil
}

func (r *Registry) executeClick(input map[string]any) (string, error) {
	selector, ok := input["selector"].(string)
	if !ok {
		return "", fmt.Errorf("invalid selector parameter")
	}

	err := r.browser.Click(selector)
	if err != nil {
		return "", fmt.Errorf("click failed: %w. Element may not be visible or selector is incorrect", err)
	}

	return fmt.Sprintf("Successfully clicked element: %s", selector), nil
}

func (r *Registry) executeType(input map[string]any) (string, error) {
	selector, ok := input["selector"].(string)
	if !ok {
		return "", fmt.Errorf("invalid selector parameter")
	}

	text, ok := input["text"].(string)
	if !ok {
		return "", fmt.Errorf("invalid text parameter")
	}

	err := r.browser.Type(selector, text)
	if err != nil {
		return "", fmt.Errorf("typing failed: %w", err)
	}

	return fmt.Sprintf("Successfully typed text into: %s", selector), nil
}

func (r *Registry) executeWait(input map[string]any) (string, error) {
	seconds, ok := input["seconds"].(float64)
	if !ok {
		return "", fmt.Errorf("invalid seconds parameter")
	}

	r.browser.Wait(int(seconds))
	return fmt.Sprintf("Waited for %d seconds", int(seconds)), nil
}

func (r *Registry) executeScreenshot(input map[string]any) (string, error) {
	fullPage, ok := input["full_page"].(bool)
	if !ok {
		fullPage = false
	}

	filename, err := r.browser.TakeScreenshot(fullPage)
	if err != nil {
		return "", fmt.Errorf("screenshot failed: %w", err)
	}

	return fmt.Sprintf("Screenshot saved as %s", filename), nil
}

// Helper для красивой печати JSON
func prettyJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(b)
}

