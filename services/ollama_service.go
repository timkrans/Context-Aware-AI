package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type OllamaService struct {
	BaseURL        string
	GenerateBaseURL string
	EmbeddingBaseURL string
	GenerateModel  string
	EmbeddingModel string
	APIStyle       string // "ollama" or "openai"
}

type EmbeddingResponse struct {
	Embedding []float64 `json:"embedding"`
}

type GenerateResponse struct {
	Response string `json:"response"`
}

// OpenAI compatible response structure
type OpenAIChatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type OpenAIEmbeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

// getEmbeddingBaseURL returns the appropriate base URL, falling back to BaseURL if not set
func (os *OllamaService) getEmbeddingBaseURL() string {
	if os.EmbeddingBaseURL != "" {
		return os.EmbeddingBaseURL
	}
	return os.BaseURL
}

// getGenerateBaseURL returns the appropriate base URL, falling back to BaseURL if not set
func (os *OllamaService) getGenerateBaseURL() string {
	if os.GenerateBaseURL != "" {
		return os.GenerateBaseURL
	}
	return os.BaseURL
}

func (os *OllamaService) GetEmbedding(text string) ([]float64, error) {
	if os.APIStyle == "openai" {
		return os.getOpenAIEmbedding(text)
	}
	
	url := fmt.Sprintf("%s/api/embeddings", os.getEmbeddingBaseURL())
	payload := fmt.Sprintf(`{"model": "%s", "prompt": %q}`, os.EmbeddingModel, text)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(payload)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var r EmbeddingResponse
	err = json.Unmarshal(body, &r)
	if err != nil {
		return nil, err
	}
	return r.Embedding, nil
}

func (os *OllamaService) getOpenAIEmbedding(text string) ([]float64, error) {
	url := fmt.Sprintf("%s/v1/embeddings", os.getEmbeddingBaseURL())
	payload := fmt.Sprintf(`{"model": "%s", "input": %q}`, os.EmbeddingModel, text)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(payload)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var r OpenAIEmbeddingResponse
	err = json.Unmarshal(body, &r)
	if err != nil {
		return nil, err
	}
	if len(r.Data) > 0 {
		return r.Data[0].Embedding, nil
	}
	return []float64{}, nil
}

func (os *OllamaService) GenerateResponse(prompt string) (string, error) {
	if os.APIStyle == "openai" {
		return os.getOpenAIResponse(prompt)
	}
	
	url := fmt.Sprintf("%s/api/generate", os.getGenerateBaseURL())
	payload := fmt.Sprintf(`{"model":"%s","prompt":%q,"stream":false}`, os.GenerateModel, prompt)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer([]byte(payload)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var r GenerateResponse
	json.Unmarshal(body, &r)
	return r.Response, nil
}

func (os *OllamaService) getOpenAIResponse(prompt string) (string, error) {
	url := fmt.Sprintf("%s/v1/chat/completions", os.getGenerateBaseURL())
	
	// Create OpenAI-style request body
	requestBody := map[string]interface{}{
		"model": os.GenerateModel,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"stream": false,
	}
	
	jsonData, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	
	var r OpenAIChatCompletionResponse
	err = json.Unmarshal(body, &r)
	if err != nil {
		return "", err
	}
	
	if len(r.Choices) > 0 {
		return r.Choices[0].Message.Content, nil
	}
	
	return "", fmt.Errorf("no response from model")
}