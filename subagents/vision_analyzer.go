package subagents

import (
	"ai-agent/browser"
	"ai-agent/llm"
	"encoding/base64"
	"fmt"
	"os"
)

type VisionAnalyzer struct {
	llmClient *llm.Client
	browser   *browser.Browser
}

func NewVisionAnalyzer(llmClient *llm.Client, browser *browser.Browser) *VisionAnalyzer {
	return &VisionAnalyzer{
		llmClient: llmClient,
		browser:   browser,
	}
}

// Query анализирует скриншот страницы и отвечает на вопрос
func (v *VisionAnalyzer) Query(query string) (string, error) {
	// 1. Создаем скриншот страницы
	screenshotPath, err := v.browser.TakeScreenshot(false)
	if err != nil {
		return "", fmt.Errorf("failed to take screenshot: %w", err)
	}

	// 2. Читаем файл скриншота
	imageData, err := os.ReadFile(screenshotPath)
	if err != nil {
		return "", fmt.Errorf("failed to read screenshot: %w", err)
	}

	// 3. Конвертируем в base64
	base64Image := base64.StdEncoding.EncodeToString(imageData)

	// 4. Получаем информацию о странице
	pageInfo, _ := v.browser.GetPageInfo()

	// 5. Формируем system prompt для Vision анализа
	systemPrompt := `Ты - специализированный визуальный анализатор веб-страниц. Твоя задача - анализировать скриншоты веб-страниц и отвечать на вопросы о видимых элементах.

Важные правила:
1. Отвечай КРАТКО и ТОЧНО на основе того, что видишь на скриншоте
2. Если спрашивают про селектор - опиши элемент визуально (расположение, текст, цвет)
3. Если элемент не виден - скажи прямо "Не вижу на скриншоте"
4. Опиши элементы так, чтобы их можно было найти: "кнопка с текстом X в правом верхнем углу"
5. Если нужно перечислить элементы - перечисли их с описанием расположения
6. Отвечай на русском языке

Примеры ответов:
- "Да, вижу поле поиска с placeholder 'Поиск' в центре верхней части страницы"
- "Найдено 3 карточки товара: 1) Хот-дог Датский слева (279₽), 2) Хот-дог Французский в центре (249₽), 3) Булочный хот-дог справа (159₽)"
- "Не вижу кнопки входа на этом скриншоте"
- "Вижу кнопку 'Добавить в корзину' под изображением товара"`

	// 6. Создаем сообщение с изображением
	userMessage := fmt.Sprintf(`Информация о странице:
%s

Вопрос: %s

Проанализируй скриншот и ответь на вопрос.`, pageInfo, query)

	textContent := userMessage
	messages := []llm.Message{
		{
			Role: "user",
			Content: []llm.ContentItem{
				{
					Type: "image",
					Source: &llm.ImageSource{
						Type:      "base64",
						MediaType: "image/png",
						Data:      base64Image,
					},
				},
				{
					Type: "text",
					Text: &textContent,
				},
			},
		},
	}

	// 7. Отправляем запрос к Claude с vision
	response, err := v.llmClient.SendMessage(messages, nil, systemPrompt)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}

	// 8. Извлекаем текстовый ответ
	answer := llm.ExtractTextContent(response)
	if answer == "" {
		return "Vision Analyzer не смог проанализировать скриншот", nil
	}

	return answer, nil
}


