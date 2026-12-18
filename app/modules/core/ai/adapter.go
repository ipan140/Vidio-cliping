package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type TrackCandidate struct {
	StartSec float64 `json:"start_sec"`
	EndSec   float64 `json:"end_sec"`
	Score    float64 `json:"score"`
	Reason   string  `json:"reason"`
	Hook     string  `json:"hook"`
}

type ProviderConfig struct {
	Provider      string
	Model         string
	BaseURL       string
	GeminiAPIKey  string
	OpenAIAPIKey  string
	OllamaBaseURL string
}

type Provider interface {
	Name() string
	RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error)
	DraftCopy(ctx context.Context, hook, transcriptSnippet string) (map[string]string, error)
}

type Gateway struct {
	provider Provider
}

func NewGateway(providerName string) *Gateway {
	return NewGatewayWithConfig(ProviderConfig{Provider: providerName})
}

func NewGatewayWithConfig(cfg ProviderConfig) *Gateway {
	client := &http.Client{Timeout: 180 * time.Second}
	switch strings.ToLower(cfg.Provider) {
	case "gemini":
		return &Gateway{provider: &geminiProvider{apiKey: cfg.GeminiAPIKey, model: cfg.Model, client: client}}
	case "openai":
		ep := cfg.BaseURL
		if ep == "" {
			ep = "https://api.openai.com/v1/chat/completions"
		}
		return &Gateway{provider: &openaiProvider{apiKey: cfg.OpenAIAPIKey, model: cfg.Model, baseURL: ep, client: client}}
	case "deepseek":
		ep := cfg.BaseURL
		if ep == "" {
			ep = "https://api.deepseek.com/chat/completions"
		}
		return &Gateway{provider: &openaiProvider{apiKey: cfg.OpenAIAPIKey, model: cfg.Model, baseURL: ep, client: client}}
	case "ollama":
		return &Gateway{provider: &ollamaProvider{baseURL: cfg.OllamaBaseURL, model: cfg.Model, client: client}}
	case "none", "":
		return &Gateway{provider: &deterministicProvider{}}
	default:
		if cfg.BaseURL != "" {
			return &Gateway{provider: &openaiProvider{apiKey: cfg.OpenAIAPIKey, model: cfg.Model, baseURL: cfg.BaseURL, client: client}}
		}
		return &Gateway{provider: &deterministicProvider{}}
	}
}

func (g *Gateway) RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error) {
	if g.provider == nil {
		return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
	}
	res, err := g.provider.RankTracks(ctx, transcript, stylePrompt)
	if err != nil || len(res) == 0 {
		return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
	}
	return res, nil
}

func (g *Gateway) DraftCopy(ctx context.Context, hook, transcriptSnippet string) (map[string]string, error) {
	if g.provider == nil {
		return (&deterministicProvider{}).DraftCopy(ctx, hook, transcriptSnippet)
	}
	res, err := g.provider.DraftCopy(ctx, hook, transcriptSnippet)
	if err != nil || len(res) == 0 {
		return (&deterministicProvider{}).DraftCopy(ctx, hook, transcriptSnippet)
	}
	return res, nil
}

func extractJSONArray(raw string) ([]TrackCandidate, error) {
	start := strings.Index(raw, "[")
	end := strings.LastIndex(raw, "]")
	if start == -1 || end <= start {
		return nil, errors.New("no json array found")
	}
	var out []TrackCandidate
	if err := json.Unmarshal([]byte(raw[start:end+1]), &out); err != nil {
		return nil, err
	}
	return out, nil
}

type deterministicProvider struct{}

func (d *deterministicProvider) Name() string { return "deterministic" }

func (d *deterministicProvider) RankTracks(_ context.Context, _ string, _ string) ([]TrackCandidate, error) {
	return []TrackCandidate{
		{StartSec: 10, EndSec: 45, Score: 0.90, Reason: "Opening hook segment (deterministic)", Hook: "Watch this key moment!"},
		{StartSec: 60, EndSec: 95, Score: 0.84, Reason: "Mid-video high-density segment (deterministic)", Hook: "Here is the main takeaway"},
		{StartSec: 120, EndSec: 155, Score: 0.78, Reason: "Closing punchline segment (deterministic)", Hook: "Don't miss this final insight"},
	}, nil
}

func (d *deterministicProvider) DraftCopy(_ context.Context, hook, snippet string) (map[string]string, error) {
	return map[string]string{
		"tiktok_script": fmt.Sprintf("[HOOK] %s\n[BODY] %s\n[CTA] Follow for more clips!", hook, snippet),
		"ig_carousel":   fmt.Sprintf("Slide 1: %s\nSlide 2: %s\nSlide 3: Save & share this post.", hook, snippet),
		"x_thread":      fmt.Sprintf("1/ %s\n\n2/ %s\n\n3/ What do you think?", hook, snippet),
		"linkedin_post": fmt.Sprintf("%s\n\n%s\n\n#content #repurposing", hook, snippet),
	}, nil
}

// --- Gemini Provider ---
type geminiProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func (g *geminiProvider) Name() string { return "gemini" }

func (g *geminiProvider) RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error) {
	if g.apiKey == "" {
		return nil, errors.New("gemini api key not configured")
	}
	model := g.model
	if model == "" {
		model = "gemini-2.0-flash"
	}
	prompt := fmt.Sprintf("Pick 3 best 30-60s video clip moments as JSON array [{start_sec,end_sec,score,reason,hook}]. Style: %s\nTranscript:\n%s", stylePrompt, transcript)
	body, _ := json.Marshal(map[string]interface{}{
		"contents": []map[string]interface{}{{"parts": []map[string]string{{"text": prompt}}}},
	})
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, g.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini status %d", resp.StatusCode)
	}
	rawBytes, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(rawBytes, &parsed); err == nil && len(parsed.Candidates) > 0 && len(parsed.Candidates[0].Content.Parts) > 0 {
		if tracks, err := extractJSONArray(parsed.Candidates[0].Content.Parts[0].Text); err == nil && len(tracks) > 0 {
			return tracks, nil
		}
	}
	return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
}

func (g *geminiProvider) DraftCopy(ctx context.Context, hook, snippet string) (map[string]string, error) {
	if g.apiKey == "" {
		return nil, errors.New("gemini api key not configured")
	}
	return (&deterministicProvider{}).DraftCopy(ctx, hook, snippet)
}

// --- OpenAI / DeepSeek Provider ---
type openaiProvider struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

func (o *openaiProvider) Name() string { return "openai" }

func (o *openaiProvider) RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error) {
	if o.apiKey == "" {
		return nil, errors.New("openai api key not configured")
	}
	model := o.model
	if model == "" {
		model = "gpt-4o-mini"
	}
	body, _ := json.Marshal(map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "Return the requested number of best clip moments (default 3) as JSON array [{start_sec,end_sec,score,reason,hook}]."},
			{"role": "user", "content": fmt.Sprintf("Style: %s\nTranscript: %s", stylePrompt, transcript)},
		},
	})
	endpoint := o.baseURL
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1/chat/completions"
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	resp, err := o.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("openai status %d", resp.StatusCode)
	}
	rawBytes, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(rawBytes, &parsed); err == nil && len(parsed.Choices) > 0 {
		if tracks, err := extractJSONArray(parsed.Choices[0].Message.Content); err == nil && len(tracks) > 0 {
			return tracks, nil
		}
	}
	return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
}

func (o *openaiProvider) DraftCopy(ctx context.Context, hook, snippet string) (map[string]string, error) {
	if o.apiKey == "" {
		return nil, errors.New("openai api key not configured")
	}
	return (&deterministicProvider{}).DraftCopy(ctx, hook, snippet)
}

// --- Ollama Provider ---
type ollamaProvider struct {
	baseURL string
	model   string
	client  *http.Client
}

func (ol *ollamaProvider) Name() string { return "ollama" }

func (ol *ollamaProvider) RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error) {
	if ol.baseURL == "" {
		return nil, errors.New("ollama base url not configured")
	}
	model := ol.model
	if model == "" {
		model = "llama3"
	}
	body, _ := json.Marshal(map[string]interface{}{
		"model":  model,
		"prompt": fmt.Sprintf("Pick 3 best clip moments as JSON array [{start_sec,end_sec,score,reason,hook}]. Style: %s\nTranscript: %s", stylePrompt, transcript),
		"stream": false,
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(ol.baseURL, "/")+"/api/generate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := ol.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ollama status %d", resp.StatusCode)
	}
	rawBytes, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(rawBytes, &parsed); err == nil && parsed.Response != "" {
		if tracks, err := extractJSONArray(parsed.Response); err == nil && len(tracks) > 0 {
			return tracks, nil
		}
	}
	return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
}

func (ol *ollamaProvider) DraftCopy(ctx context.Context, hook, snippet string) (map[string]string, error) {
	if ol.baseURL == "" {
		return nil, errors.New("ollama base url not configured")
	}
	return (&deterministicProvider{}).DraftCopy(ctx, hook, snippet)
}
