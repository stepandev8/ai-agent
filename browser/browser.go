package browser

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"
)

type Browser struct {
	pw         *playwright.Playwright
	browser    playwright.Browser
	context    playwright.BrowserContext
	page       playwright.Page
	dataDir    string
	screenshots int
}

// New создает новый браузер с persistent session
func New(dataDir string) (*Browser, error) {
	// Создаем директорию для данных браузера
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	// Создаем директорию для скриншотов
	screenshotsDir := "./screenshots"
	if err := os.MkdirAll(screenshotsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create screenshots dir: %w", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to start playwright: %w", err)
	}

	// Создаем persistent context - настоящий профиль браузера с сохранением данных
	context, err := pw.Chromium.LaunchPersistentContext(dataDir,
		playwright.BrowserTypeLaunchPersistentContextOptions{
			Headless: playwright.Bool(false),
			Args: []string{
				"--disable-blink-features=AutomationControlled",
			},
			Viewport: &playwright.Size{
				Width:  1600,   // Половина ширины экрана
				Height: 1080,  // Полная высота экрана
			},
			UserAgent: playwright.String("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
			AcceptDownloads: playwright.Bool(true),
		})
	if err != nil {
		pw.Stop()
		return nil, fmt.Errorf("failed to launch persistent context: %w", err)
	}

	page, err := context.NewPage()
	if err != nil {
		context.Close()
		pw.Stop()
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	return &Browser{
		pw:      pw,
		browser: nil, // Не используется при persistent context
		context: context,
		page:    page,
		dataDir: dataDir,
	}, nil
}

// Navigate переходит на указанный URL
func (b *Browser) Navigate(url string) error {
	// Пробуем с более мягким условием ожидания
	_, err := b.page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateLoad, // Только загрузка DOM, не ждем networkidle
		Timeout:   playwright.Float(60000),       // Увеличиваем timeout до 60 сек
	})
	if err != nil {
		return fmt.Errorf("failed to navigate to %s: %w", url, err)
	}

	// Даем время на загрузку динамического контента
	time.Sleep(2 * time.Second)
	return nil
}

// Click выполняет клик по элементу
func (b *Browser) Click(selector string) error {
	err := b.page.Click(selector, playwright.PageClickOptions{
		Timeout: playwright.Float(10000),
	})
	if err != nil {
		return fmt.Errorf("failed to click %s: %w", selector, err)
	}

	// Пауза после клика
	time.Sleep(500 * time.Millisecond)
	return nil
}

// ClickByText выполняет клик по элементу используя текст или описание
func (b *Browser) ClickByText(description string) error {
	// Пробуем разные стратегии поиска элемента
	
	// 1. Поиск по точному тексту
	locator := b.page.Locator(fmt.Sprintf("text=%s", description))
	count, _ := locator.Count()
	if count > 0 {
		err := locator.First().Click(playwright.LocatorClickOptions{
			Timeout: playwright.Float(10000),
		})
		if err == nil {
			time.Sleep(500 * time.Millisecond)
			return nil
		}
	}
	
	// 2. Поиск по частичному тексту (case-insensitive)
	locator = b.page.Locator(fmt.Sprintf("text=/%s/i", description))
	count, _ = locator.Count()
	if count > 0 {
		err := locator.First().Click(playwright.LocatorClickOptions{
			Timeout: playwright.Float(10000),
		})
		if err == nil {
			time.Sleep(500 * time.Millisecond)
			return nil
		}
	}
	
	// 3. Поиск кнопки или ссылки с текстом
	locator = b.page.Locator(fmt.Sprintf("button:has-text('%s'), a:has-text('%s'), [role='button']:has-text('%s')", description, description, description))
	count, _ = locator.Count()
	if count > 0 {
		err := locator.First().Click(playwright.LocatorClickOptions{
			Timeout: playwright.Float(10000),
		})
		if err == nil {
			time.Sleep(500 * time.Millisecond)
			return nil
		}
	}
	
	// 4. Если ничего не нашли, пробуем как CSS селектор (fallback)
	err := b.page.Click(description, playwright.PageClickOptions{
		Timeout: playwright.Float(5000),
	})
	if err == nil {
		time.Sleep(500 * time.Millisecond)
		return nil
	}
	
	return fmt.Errorf("element with description '%s' not found", description)
}

// Type вводит текст в элемент
func (b *Browser) Type(selector, text string) error {
	err := b.page.Fill(selector, text)
	if err != nil {
		return fmt.Errorf("failed to type into %s: %w", selector, err)
	}

	time.Sleep(300 * time.Millisecond)
	return nil
}

// TypeByDescription вводит текст в поле по описанию или placeholder
func (b *Browser) TypeByDescription(description, text string) error {
	// Пробуем разные стратегии поиска поля ввода
	
	// 1. Поиск input с placeholder
	locator := b.page.Locator(fmt.Sprintf("input[placeholder*='%s' i], textarea[placeholder*='%s' i]", description, description))
	count, _ := locator.Count()
	if count > 0 {
		err := locator.First().Fill(text)
		if err == nil {
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}
	
	// 2. Поиск по aria-label
	locator = b.page.Locator(fmt.Sprintf("input[aria-label*='%s' i], textarea[aria-label*='%s' i]", description, description))
	count, _ = locator.Count()
	if count > 0 {
		err := locator.First().Fill(text)
		if err == nil {
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}
	
	// 3. Поиск по ID или name
	locator = b.page.Locator(fmt.Sprintf("input[id*='%s' i], input[name*='%s' i], textarea[id*='%s' i], textarea[name*='%s' i]", description, description, description, description))
	count, _ = locator.Count()
	if count > 0 {
		err := locator.First().Fill(text)
		if err == nil {
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}
	
	// 4. Просто ищем любой input/textarea с подходящим текстом рядом
	locator = b.page.Locator(fmt.Sprintf("input:near(:text('%s')), textarea:near(:text('%s'))", description, description))
	count, _ = locator.Count()
	if count > 0 {
		err := locator.First().Fill(text)
		if err == nil {
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}
	
	// 5. Fallback - пробуем как селектор
	err := b.page.Fill(description, text)
	if err == nil {
		time.Sleep(300 * time.Millisecond)
		return nil
	}
	
	return fmt.Errorf("input field with description '%s' not found", description)
}

// Wait ожидает указанное количество секунд
func (b *Browser) Wait(seconds int) {
	time.Sleep(time.Duration(seconds) * time.Second)
}

// TakeScreenshot создает скриншот страницы
func (b *Browser) TakeScreenshot(fullPage bool) (string, error) {
	b.screenshots++
	filename := fmt.Sprintf("screenshots/screenshot-%d.png", time.Now().Unix())

	_, err := b.page.Screenshot(playwright.PageScreenshotOptions{
		Path:     playwright.String(filename),
		FullPage: playwright.Bool(fullPage),
	})
	if err != nil {
		return "", fmt.Errorf("failed to take screenshot: %w", err)
	}

	return filename, nil
}

// GetSimplifiedDOM получает упрощенное представление DOM с КЛИКАБЕЛЬНЫМИ элементами
func (b *Browser) GetSimplifiedDOM() (string, error) {
	// JavaScript для извлечения ИНТЕРАКТИВНЫХ элементов
	script := `
	(function() {
		const clickableElements = [];
		
		// Находим все кликабельные элементы
		const elements = document.querySelectorAll('button, a, input, textarea, select, [role="button"], [onclick]');
		
		elements.forEach((el, index) => {
			const rect = el.getBoundingClientRect();
			const style = window.getComputedStyle(el);
			
			// Пропускаем невидимые элементы
			if (style.display === 'none' || style.visibility === 'hidden' || rect.width === 0 || rect.height === 0) {
				return;
			}
			
			// Получаем селектор
			let selector = '';
			if (el.id) {
				selector = '#' + el.id;
			} else if (el.className && typeof el.className === 'string') {
				const classes = el.className.split(' ').filter(c => c && c.length > 2).slice(0, 2);
				if (classes.length > 0) {
					selector = '.' + classes.join('.');
				}
			}
			if (!selector) {
				selector = el.tagName.toLowerCase() + ':nth-of-type(' + (index + 1) + ')';
			}
			
			clickableElements.push({
				tag: el.tagName.toLowerCase(),
				selector: selector,
				text: (el.innerText || el.textContent || '').trim().substring(0, 150),
				type: el.type || '',
				href: el.href || '',
				placeholder: el.placeholder || '',
				ariaLabel: el.getAttribute('aria-label') || '',
				value: el.value || '',
				role: el.getAttribute('role') || ''
			});
		});
		
		return {
			clickableElements: clickableElements,
			totalFound: clickableElements.length
		};
	})();
	`

	result, err := b.page.Evaluate(script)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate script: %w", err)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal DOM: %w", err)
	}

	return string(jsonData), nil
}

// GetPageInfo получает базовую информацию о странице
func (b *Browser) GetPageInfo() (string, error) {
	title, err := b.page.Title()
	if err != nil {
		return "", fmt.Errorf("failed to get title: %w", err)
	}

	url := b.page.URL()

	return fmt.Sprintf("Title: %s\nURL: %s", title, url), nil
}

// GetPageText извлекает весь видимый текстовый контент со страницы
// Полезно для извлечения резюме, описаний вакансий и другого контента
func (b *Browser) GetPageText() (string, error) {
	script := `
	(function() {
		// Удаляем скрипты и стили
		const scripts = document.querySelectorAll('script, style, noscript');
		scripts.forEach(el => el.remove());
		
		// Получаем весь видимый текст
		function getText(element) {
			const text = [];
			const walker = document.createTreeWalker(
				element,
				NodeFilter.SHOW_TEXT,
				{
					acceptNode: function(node) {
						// Пропускаем пустой текст
						if (!node.textContent.trim()) {
							return NodeFilter.FILTER_REJECT;
						}
						// Пропускаем скрытые элементы
						const parent = node.parentElement;
						if (parent) {
							const style = window.getComputedStyle(parent);
							if (style.display === 'none' || style.visibility === 'hidden') {
								return NodeFilter.FILTER_REJECT;
							}
						}
						return NodeFilter.FILTER_ACCEPT;
					}
				}
			);
			
			let node;
			while (node = walker.nextNode()) {
				const textContent = node.textContent.trim();
				if (textContent) {
					text.push(textContent);
				}
			}
			
			return text.join('\\n');
		}
		
		// Получаем текст из body
		const bodyText = getText(document.body);
		
		// Также получаем структурированную информацию
		const sections = [];
		const headings = document.querySelectorAll('h1, h2, h3, h4, h5, h6, [class*="title"], [class*="header"]');
		headings.forEach(heading => {
			const style = window.getComputedStyle(heading);
			if (style.display !== 'none' && style.visibility !== 'hidden') {
				sections.push({
					heading: heading.textContent.trim(),
					text: heading.nextElementSibling ? heading.nextElementSibling.textContent.trim().substring(0, 500) : ''
				});
			}
		});
		
		return {
			fullText: bodyText.substring(0, 50000), // Ограничиваем размер
			sections: sections.slice(0, 50) // Ограничиваем количество секций
		};
	})();
	`
	
	result, err := b.page.Evaluate(script)
	if err != nil {
		return "", fmt.Errorf("failed to extract page text: %w", err)
	}
	
	// Конвертируем в читаемый формат
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("unexpected result format")
	}
	
	var textBuilder strings.Builder
	
	// Добавляем полный текст
	if fullText, ok := resultMap["fullText"].(string); ok {
		textBuilder.WriteString("=== ПОЛНЫЙ ТЕКСТ СТРАНИЦЫ ===\n")
		textBuilder.WriteString(fullText)
		textBuilder.WriteString("\n\n")
	}
	
	// Добавляем структурированные секции
	if sections, ok := resultMap["sections"].([]interface{}); ok {
		textBuilder.WriteString("=== СТРУКТУРИРОВАННЫЕ СЕКЦИИ ===\n")
		for i, section := range sections {
			if sectionMap, ok := section.(map[string]interface{}); ok {
				if heading, ok := sectionMap["heading"].(string); ok && heading != "" {
					textBuilder.WriteString(fmt.Sprintf("\n[Секция %d] %s\n", i+1, heading))
					if text, ok := sectionMap["text"].(string); ok && text != "" {
						textBuilder.WriteString(text)
						textBuilder.WriteString("\n")
					}
				}
			}
		}
	}
	
	return textBuilder.String(), nil
}

// Close закрывает браузер
func (b *Browser) Close() error {
	// При LaunchPersistentContext всё сохраняется автоматически в dataDir
	
	if b.page != nil {
		b.page.Close()
	}
	if b.context != nil {
		b.context.Close()
	}
	if b.browser != nil {
		b.browser.Close()
	}
	if b.pw != nil {
		b.pw.Stop()
	}

	return nil
}

