package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	anthropicAPIURL = "https://api.anthropic.com/v1/messages"
	defaultModel    = "claude-sonnet-4-5-20250929"
	apiVersion      = "2023-06-01"
)

type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewClient(apiKey string, model string) *Client {
	if model == "" {
		model = defaultModel
	}
	return &Client{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

// SendMessage отправляет сообщения к Claude API с поддержкой tool calling
func (c *Client) SendMessage(messages []Message, tools []Tool, systemPrompt string) (*Response, error) {
	req := Request{
		Model:       c.model,
		MaxTokens:   8192,
		Messages:    messages,
		Tools:       tools,
		System:      systemPrompt,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", anthropicAPIURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", apiVersion)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// ExtractToolCalls извлекает tool calls из ответа
func ExtractToolCalls(response *Response) []ToolCall {
	var toolCalls []ToolCall

	for _, content := range response.Content {
		if content.Type == "tool_use" && content.ID != nil && content.Name != nil && content.Input != nil {
			toolCalls = append(toolCalls, ToolCall{
				ID:    *content.ID,
				Name:  *content.Name,
				Input: *content.Input,
			})
		}
	}

	return toolCalls
}

// ExtractTextContent извлекает текстовый контент из ответа
func ExtractTextContent(response *Response) string {
	var text string
	for _, content := range response.Content {
		if content.Type == "text" && content.Text != nil {
			text += *content.Text
		}
	}
	return text
}

