package agent

import (
	"ai-agent/context"
	"ai-agent/llm"
	"ai-agent/security"
	"ai-agent/tools"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Agent struct {
	llmClient      *llm.Client
	toolRegistry   *tools.Registry
	logger         *Logger
	securityGuard  *security.Guardian
	contextManager *context.Manager
}

func NewAgent(llmClient *llm.Client, toolRegistry *tools.Registry) *Agent {
	return &Agent{
		llmClient:      llmClient,
		toolRegistry:   toolRegistry,
		logger:         NewLogger(true),
		securityGuard:  security.NewGuardian(),
		contextManager: context.NewManager(),
	}
}

func (a *Agent) Run(userTask string) error {
	a.logger.LogInfo(fmt.Sprintf("Получена задача: %s", userTask))

	// Формируем system prompt
	systemPrompt := `Ты - автономный AI-агент, который управляет веб-браузером для выполнения задач пользователя.

Твои возможности:
1. Навигация по сайтам (navigate_to_url)
2. Анализ страниц (query_dom) - ОБЯЗАТЕЛЬНО используй перед любыми действиями на странице
3. Клики по элементам (click_element)
4. Ввод текста (type_text)
5. Ожидание загрузки (wait)
6. Создание скриншотов (take_screenshot)

Важные правила:
- Всегда используй query_dom ПЕРЕД кликом или вводом текста, чтобы найти правильный селектор
- Действуй последовательно и логично
- Если что-то не получается - пробуй альтернативные подходы
- После важных действий делай паузу (wait) для загрузки
- Отвечай на русском языке
- В конце работы предоставь подробный отчет о выполненных действиях

КРИТИЧЕСКИ ВАЖНО для задач с множественными элементами (например, обработка писем):
- НЕ ОСТАНАВЛИВАЙСЯ после обработки первых нескольких элементов
- ОБЯЗАТЕЛЬНО обработай ВСЕ требуемые элементы (например, все 10 писем, все сообщения, все задачи)
- Используй циклы и повторяющиеся действия для обработки всего списка
- Если задача требует обработать N элементов - обработай ВСЕ N, а не только первые несколько
- После обработки каждого элемента проверяй, сколько еще осталось
- Завершай работу только после полного выполнения задачи

ОСОБЕННО ВАЖНО для задач с резюме и откликами на вакансии (hh.ru и другие):
1. ОБЯЗАТЕЛЬНО сначала изучи резюме пользователя:
   - Найди страницу профиля/резюме пользователя
   - Используй query_dom для извлечения всей информации: "Извлеки полное содержимое резюме: опыт работы, навыки, образование, достижения"
   - Сохрани эту информацию для дальнейшего использования

2. Для каждой вакансии:
   - Сначала открой страницу вакансии
   - Используй query_dom для извлечения описания вакансии: "Извлеки полное описание вакансии: требования, обязанности, условия работы"
   - Проанализируй соответствие резюме требованиям вакансии

3. ГЕНЕРАЦИЯ ПЕРСОНАЛИЗИРОВАННОГО СОПРОВОДИТЕЛЬНОГО ПИСЬМА:
   - НИКОГДА не отправляй пустое или шаблонное письмо
   - ОБЯЗАТЕЛЬНО создавай уникальное письмо для каждой вакансии на основе:
     * Резюме пользователя (его опыт, навыки, достижения)
     * Описания вакансии (требования, обязанности)
     * Соответствия между ними
   - Упомяни конкретные навыки из резюме, которые подходят для вакансии
   - Упомяни релевантный опыт работы
   - Покажи заинтересованность в конкретной позиции
   - Письмо должно быть профессиональным, но не шаблонным

4. Процесс отклика:
   - Найди кнопку "Откликнуться" или "Отправить резюме"
   - Найди поле для сопроводительного письма
   - Сгенерируй персонализированное письмо используя информацию о резюме и вакансии
   - Введи письмо в поле
   - Отправь отклик

Пример работы с вакансиями:
1. Перейти на hh.ru
2. Найти и открыть профиль пользователя (Мой профиль / Резюме)
3. Извлечь содержимое резюме через query_dom
4. Выполнить поиск вакансий
5. Для каждой найденной вакансии:
   a. Открыть страницу вакансии
   b. Извлечь описание вакансии через query_dom
   c. Проанализировать соответствие резюме вакансии
   d. Сгенерировать персонализированное сопроводительное письмо
   e. Открыть форму отклика
   f. Ввести персонализированное письмо
   g. Отправить отклик

Пример хорошего подхода:
1. Перейти на сайт (navigate_to_url)
2. Подождать загрузки (wait)
3. Спросить у query_dom про элемент: "Есть ли поле поиска? Какой селектор?"
4. Использовать полученный селектор для действия
5. Подождать результата
6. Продолжить выполнение задачи`

	messages := []llm.Message{
		{
			Role: "user",
			Content: []llm.ContentItem{
				{
					Type: "text",
					Text: &userTask,
				},
			},
		},
	}

	maxIterations := 100
	iteration := 0

	for iteration < maxIterations {
		iteration++
		
		// Логируем текущую итерацию
		if iteration%5 == 0 || iteration == 1 {
			a.logger.LogInfo(fmt.Sprintf("Итерация %d/%d", iteration, maxIterations))
		}

		// Проверяем, нужно ли сократить историю
		if a.contextManager.ShouldTruncate(messages) {
			messages = a.contextManager.TruncateMessages(messages)
			a.logger.LogInfo("История сообщений сокращена для экономии токенов")
		}

		// Отправляем запрос к Claude
		response, err := a.llmClient.SendMessage(messages, a.toolRegistry.GetTools(), systemPrompt)
		if err != nil {
			a.logger.LogError(err)
			return fmt.Errorf("failed to send message to LLM: %w", err)
		}

		// Логируем размышления агента
		thinkingText := llm.ExtractTextContent(response)
		if thinkingText != "" {
			a.logger.LogThinking(thinkingText)
		}

		// Проверяем причину остановки
		if response.StopReason == "end_turn" {
			// Агент завершил работу
			if thinkingText != "" {
				a.logger.LogCompletion(thinkingText)
			} else {
				a.logger.LogCompletion("Задача выполнена")
			}
			break
		}

		// Извлекаем tool calls
		toolCalls := llm.ExtractToolCalls(response)
		if len(toolCalls) == 0 {
			// Нет tool calls, но и не end_turn - что-то пошло не так
			a.logger.LogInfo("Агент не вызвал инструменты. Завершаем работу.")
			break
		}

		// Добавляем ответ ассистента в историю
		messages = append(messages, llm.Message{
			Role:    "assistant",
			Content: response.Content,
		})

		// Выполняем tool calls
		toolResults := make([]llm.ContentItem, 0, len(toolCalls))

		for _, toolCall := range toolCalls {
			a.logger.LogToolCall(toolCall.Name, toolCall.Input)

			// Проверка безопасности
			if a.securityGuard.IsDestructive(toolCall) {
				actionDesc := a.securityGuard.GetActionDescription(toolCall)
				a.logger.LogSecurityCheck(actionDesc)

				// Запрашиваем подтверждение у пользователя
				reader := bufio.NewReader(os.Stdin)
				confirmation, _ := reader.ReadString('\n')
				confirmation = strings.TrimSpace(strings.ToLower(confirmation))

				if confirmation != "yes" && confirmation != "y" && confirmation != "да" {
					a.logger.LogInfo("Действие отменено пользователем")
					result := "Action cancelled by user due to security check"
					a.logger.LogToolResult(result)

					toolResults = append(toolResults, llm.ContentItem{
						Type:      "tool_result",
						ToolUseID: &toolCall.ID,
						Content:   &result,
					})
					continue
				}
			}

			// Выполняем инструмент
			result, err := a.toolRegistry.Execute(toolCall)
			if err != nil {
				result = fmt.Sprintf("Error: %v", err)
			}

			a.logger.LogToolResult(result)

			// Добавляем результат
			toolResults = append(toolResults, llm.ContentItem{
				Type:      "tool_result",
				ToolUseID: &toolCall.ID,
				Content:   &result,
			})
		}

		// Добавляем результаты инструментов в историю
		messages = append(messages, llm.Message{
			Role:    "user",
			Content: toolResults,
		})
	}

	if iteration >= maxIterations {
		a.logger.LogInfo(fmt.Sprintf("⚠️  Достигнут лимит итераций (%d). Задача может быть не завершена полностью.", maxIterations))
		a.logger.LogInfo("Если задача требует обработки множественных элементов, попробуйте разбить её на части или увеличить maxIterations.")
	} else {
		a.logger.LogInfo(fmt.Sprintf("✅ Задача завершена за %d итераций", iteration))
	}

	return nil
}

