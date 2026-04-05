package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"bytes"
	"io"
	"net/http"
	"github.com/joho/godotenv"
	"time"
)

//TYPES

type Response struct {
	Request  string
    Mode     string
    Plan     []string
    Files    []string
    Result   string
    Warnings []string
    Status   string
}

type Session struct {
	ProjectName string
	Inputs      []string
	Responses   []Response
	Notes       []string
}

type ProjectMemory struct {
	ProjectName        string   `json:"projectName"`
	LastSessionSummary string   `json:"lastSessionSummary"`
	CompletedTasks     []string `json:"completedTasks"`
	NextSteps          []string `json:"nextSteps"`
	ImportantNotes     []string `json:"importantNotes"`
}

type LLMClient interface {
	Generate(input string, mode string, session Session) (string, error)
}

type OllamaClient struct {
	BaseURL string
	Model   string
}

type OpenAIClient struct {
	APIKey string
	Model  string
}

type AnthropicClient struct {
	APIKey string
	Model  string
}

//HELPER

//for input sorting
func containsAny(input string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(input, keyword) {
			return true
		}
	}
	return false
}

//for memory saving
func ensureCynxDir() error {
	return os.MkdirAll(".cynx", 0755)
}

func getSessionPath() string {
	return filepath.Join(".cynx", "session_state.json")
}

func getMemoryPath() string {
	return filepath.Join(".cynx", "project_memory.json")
}

//LOGIC

func getUserInput() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter a prompt: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input: ", err)
		return ""
	}

	return strings.TrimSpace(input)
}

//return reponse
func handleInput(input string, session Session, llm LLMClient) Response {
	lowerInput := strings.ToLower(input)

	if lowerInput == "" {
		return Response{
			Request: input,
			Mode: "chat",
			Plan: []string{
				"check for empty input",
			},
			Files: []string{},
			Result: "no input provided",
			Warnings: []string{
				"empty input",
			},
			Status: "ERROR",
		}
	}

	if lowerInput == "help" {
		return Response{
			Request: input,
			Mode: "chat",
			Plan: []string{
				"show available commands",
			},
			Files: []string{},
			Result: "Commands:\n- help\n- exit",
			Warnings: []string{
				"file operations are not enabled yet",
			},
			Status: "OK",
		}
	}

	mode := classifyInput(input)
	llmResult, err := llm.Generate(input, mode, session)
    if err != nil {
        llmResult = "LLM error: " + err.Error()
    }

	switch mode {
	case "code":
		return Response{
			Request: input,
			Mode: "code",
			Plan: []string{
				"analyze request",
				"return function or code",
			},
			Files: []string{},
			Result: llmResult,
			Warnings: []string{
				"this is plaecholder bevaviour",
			},
			Status: "OK",
		}
	
	case "plan":
		return Response{
			Request: input,
			Mode: "plan",
			Plan: []string{
				"understand the request",
				"return steps/process",
			},
			Files: []string{},
			Result: llmResult,
			Warnings: []string{
				"this is plaecholder bevaviour",
			},
			Status: "OK",
		}
	default:
		return Response{
			Request: input,
			Mode: "chat",
			Plan: []string{
				"understand the request",
				"return response for question",
			},
			Files: []string{},
			Result: llmResult,
			Warnings: []string{
				"this is plaecholder bevaviour",
			},
			Status: "OK",
		}
	}
}

//memory storage
func classifyInput(input string) string {
	lowerInput := strings.ToLower(input)

	codeKeywords := []string{"function", "code", "implement", "write", "algorithm"}
	planKeywords := []string{"build", "create", "app", "project", "steps", "design"}

	if containsAny(lowerInput, codeKeywords) {
		return "code"
	}

	if containsAny(lowerInput, planKeywords) {
		return "plan"
	}

	return "chat"
}

func saveSession(session Session) error {
	err := ensureCynxDir()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(getSessionPath(), data, 0644)
}

func saveProjectMemory(memory ProjectMemory) error {
	err := ensureCynxDir()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(memory, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(getMemoryPath(), data, 0644)
}


func loadSession() (Session, error) {
	data, err := os.ReadFile(getSessionPath())
	if err != nil {
		return Session{}, err
	}

	var session Session
	err = json.Unmarshal(data, &session)
	if err != nil {
		return Session{}, err
	}

	return session, nil
}

func getProjectName() string {
	wd, err := os.Getwd()
	if err != nil {
		return "unknown-project"
	}
	return filepath.Base(wd)
}
//session trimming
func trimInputs(inputs []string, limit int) []string {
	if len(inputs) <= limit {
		return inputs
	}
	return inputs[len(inputs)-limit:]
}

func trimResponses(responses []Response, limit int) []Response {
	if len(responses) <= limit {
		return responses
	}
	return responses[len(responses)-limit:]
}

//LLM call

func buildPrompt(input string, mode string, session Session) string {
	base := ""

	var modePrompt string

	switch mode {
	case "code":
		modePrompt = "Return only code. No explanation unless asked.\n"
	case "plan":
		modePrompt = "Return a short numbered list of steps.\n"
	default:
		modePrompt = "Answer briefly and clearly.\n"
	}

	return base + modePrompt + "\nUser: " + input
}

func newLLMClientFromEnv() (LLMClient, error) {
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("LLM_PROVIDER")))
	model := strings.TrimSpace(os.Getenv("LLM_MODEL"))

	switch provider {
	case "ollama":
		if model == "" {
			model = "llama3"
		}
		baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
		if baseURL == "" {
			baseURL = "http://127.0.0.1:11434"
		}
		return OllamaClient{BaseURL: baseURL, Model: model}, nil

	case "openai":
		if model == "" {
			model = "gpt-4o-mini"
		}
		apiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is missing")
		}
		return OpenAIClient{APIKey: apiKey, Model: model}, nil

	case "anthropic":
		if model == "" {
			model = "claude-sonnet-4-5"
		}
		apiKey := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
		if apiKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY is missing")
		}
		return AnthropicClient{APIKey: apiKey, Model: model}, nil

	default:
		return nil, fmt.Errorf("unsupported LLM_PROVIDER: %s", provider)
	}
}

func (c OllamaClient) Generate(input string, mode string, session Session) (string, error) {
	url := c.BaseURL + "/api/generate"

	reqBody := map[string]interface{}{
		"model":  c.Model,
		"prompt": buildPrompt(input, mode, session),
		"stream": false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama request failed: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if response, ok := result["response"].(string); ok {
		return response, nil
	}

	return "", fmt.Errorf("no response from ollama")
}

func (c OpenAIClient) Generate(input string, mode string, session Session) (string, error) {
	url := "https://api.openai.com/v1/chat/completions"

	reqBody := map[string]interface{}{
		"model": c.Model,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "You are Cynx, a CLI coding assistant. Be concise.",
			},
			{
				"role":    "user",
				"content": buildPrompt(input, mode, session),
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	client := &http.Client{
		Timeout: 120 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("openai request failed: %s", string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices returned from openai")
	}

	return result.Choices[0].Message.Content, nil
}

func (c AnthropicClient) Generate(input string, mode string, session Session) (string, error) {
	url := "https://api.anthropic.com/v1/messages"

	reqBody := map[string]interface{}{
		"model":      c.Model,
		"max_tokens": 1000,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": buildPrompt(input, mode, session),
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("anthropic request failed: %s", string(body))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if len(result.Content) == 0 {
		return "", fmt.Errorf("no content returned from anthropic")
	}

	return result.Content[0].Text, nil
}

//FORMAT

func formatResponse(r Response) string {
	output := ""

	//REQUEST
	output += "REQUEST\n"
	output += r.Request + "\n\n"

	//MODE
	output += "MODE\n"
	output += r.Mode + "\n\n"
	
	//PLAN
	output += "PLAN\n"
	if len(r.Plan) == 0 {
		output += "- None"
	} else {
		for _, step := range r.Plan {
			output += "- " + step + "\n"
		}
	}
	output += "\n"

	//FILES
	output += "FILES\n"
	if len(r.Files) == 0 {
		output += "- None"
	} else {
		for _, file := range r.Files{
			output += "- " + file + "\n"
		}
	}
	output += "\n\n"

	//RESULT
	output += "RESULT\n"
	output += r.Result + "\n\n"

	//WARNINGS
	output += "WARNINGS\n"
	if len(r.Warnings) == 0 {
		output += "- None"
	} else {
		for _, w := range r.Warnings{
			output += "- " + w + "\n"
		}
	}
	output += "\n"

	//STATUS
	output += "STATUS\n"
	output += r.Status + "\n\n"	

	return output
}

//MAIN

func main() {
    fmt.Println("Cynx started")
	fmt.Println("Type 'exit' to quit")
	projectName := getProjectName();
	_ = godotenv.Load()

	llm, err := newLLMClientFromEnv()
	if err != nil {
		fmt.Println("LLM setup error:", err)
		return
	}

	session, err := loadSession()
	if err != nil {
		fmt.Println("No previous session found. Starting fresh.")
		session = Session{
			ProjectName: projectName,
			Inputs:      []string{},
			Responses:   []Response{},
			Notes: []string{
				"Session state is saved after each prompt",
			},
		}
	} else {
		fmt.Println("Previous session loaded from", getSessionPath())
		fmt.Println("Loaded", len(session.Inputs), "previous input(s)")
	}

	for {
		input := getUserInput()

		if strings.ToLower(input) == "exit" {

			fmt.Println("Cynx shutting down")
			break
		}
		response := handleInput(input, session, llm)

		session.Inputs = append(session.Inputs, input)
		session.Responses = append(session.Responses, response)

		session.Inputs = trimInputs(session.Inputs, 10)
		session.Responses = trimResponses(session.Responses, 10)

		err := saveSession(session)
		if err != nil {
			fmt.Println("Error saving session state:", err)
		}

		formatted := formatResponse(response)
		fmt.Println(formatted)
	}

}