package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Logger struct {
	verbose bool
}

func NewLogger(verbose bool) *Logger {
	return &Logger{verbose: verbose}
}

// LogToolCall логирует вызов инструмента
func (l *Logger) LogToolCall(name string, input map[string]any) {
	fmt.Printf("\n🔧 Using tool: %s\n", name)
	
	inputJSON, _ := json.MarshalIndent(input, "   ", "  ")
	fmt.Printf("   Input: %s\n", string(inputJSON))
}

// LogToolResult логирует результат выполнения инструмента
func (l *Logger) LogToolResult(result string) {
	// Если это query_dom, добавляем специальную отметку
	if strings.Contains(result, "найдено") || strings.Contains(result, "селектор") {
		fmt.Printf("   🤖 DOM Sub-agent: Processing query...\n")
	}
	
	fmt.Printf("   Result: %s\n", result)
}

// LogThinking логирует размышления агента
func (l *Logger) LogThinking(text string) {
	if text != "" && l.verbose {
		fmt.Printf("\n💭 Assistant: %s\n", text)
	}
}

// LogCompletion логирует завершение работы агента
func (l *Logger) LogCompletion(text string) {
	fmt.Printf("\n✅ Assistant: %s\n", text)
}

// LogError логирует ошибку
func (l *Logger) LogError(err error) {
	fmt.Printf("\n❌ Error: %v\n", err)
}

// LogInfo логирует информационное сообщение
func (l *Logger) LogInfo(message string) {
	fmt.Printf("\nℹ️  %s\n", message)
}

// LogSecurityCheck логирует проверку безопасности
func (l *Logger) LogSecurityCheck(action string) {
	fmt.Printf("\n🔒 Security check: %s\n", action)
	fmt.Printf("   Type 'yes' to confirm or 'no' to cancel: ")
}

