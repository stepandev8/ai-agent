package llm

// Message представляет сообщение в диалоге с Claude
type Message struct {
	Role    string        `json:"role"`
	Content []ContentItem `json:"content"`
}

// ContentItem может быть текстом, изображением или результатом tool use
type ContentItem struct {
	Type string `json:"type"` // "text", "image", "tool_use", "tool_result"

	// Для type="text"
	Text *string `json:"text,omitempty"`

	// Для type="image"
	Source *ImageSource `json:"source,omitempty"`

	// Для type="tool_use"
	ID    *string         `json:"id,omitempty"`
	Name  *string         `json:"name,omitempty"`
	Input *map[string]any `json:"input,omitempty"`

	// Для type="tool_result"
	ToolUseID *string `json:"tool_use_id,omitempty"`
	Content   *string `json:"content,omitempty"`
}

// ImageSource для отправки изображений в Claude
type ImageSource struct {
	Type      string `json:"type"`       // "base64"
	MediaType string `json:"media_type"` // "image/png", "image/jpeg", "image/webp"
	Data      string `json:"data"`       // base64-encoded image data
}

// Tool описывает инструмент для Claude
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// Request для Claude API
type Request struct {
	Model       string    `json:"model"`
	MaxTokens   int       `json:"max_tokens"`
	Messages    []Message `json:"messages"`
	Tools       []Tool    `json:"tools,omitempty"`
	System      string    `json:"system,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// Response от Claude API
type Response struct {
	ID           string        `json:"id"`
	Type         string        `json:"type"`
	Role         string        `json:"role"`
	Content      []ContentItem `json:"content"`
	Model        string        `json:"model"`
	StopReason   string        `json:"stop_reason"`
	StopSequence *string       `json:"stop_sequence"`
	Usage        Usage         `json:"usage"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// ToolCall представляет вызов инструмента
type ToolCall struct {
	ID    string
	Name  string
	Input map[string]any
}

