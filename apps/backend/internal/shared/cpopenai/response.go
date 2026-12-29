package cpopenai

import (
	"encoding/json"
	"strings"
)

type Response struct {
	Raw, Text, StopReason string
	Usage                 Usage
}

// Counts are disjoint. The API's total input includes both cache reads and writes.
type Usage struct{ Input, CacheWrite, CacheRead, Output int64 }

// Dollars estimates standard GPT-6 Luna pricing (https://developers.openai.com/api/docs/models/gpt-6-luna).
func (u Usage) Dollars() float64 {
	input := float64(u.Input)*0.10 + float64(u.CacheWrite)*0.125 + float64(u.CacheRead)*0.01
	output := float64(u.Output) * 0.50
	if u.Input+u.CacheWrite+u.CacheRead > 272000 {
		input *= 2
		output *= 1.5
	}
	return (input + output) / 1e6
}

type result struct {
	Status     string    `json:"status"`
	Error      *struct{} `json:"error"`
	Incomplete struct {
		Reason string `json:"reason"`
	} `json:"incomplete_details"`
	Output []struct {
		Type    string `json:"type"`
		Role    string `json:"role"`
		Status  string `json:"status"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
	Usage struct {
		Input   int64 `json:"input_tokens"`
		Details struct {
			Cached int64 `json:"cached_tokens"`
			Writes int64 `json:"cache_write_tokens"`
		} `json:"input_tokens_details"`
		Output int64 `json:"output_tokens"`
	} `json:"usage"`
}

func decode(data []byte) (Response, error) {
	var r result
	if json.Unmarshal(data, &r) != nil || r.Error != nil {
		return Response{}, ErrNoAnswer
	}
	u := r.Usage
	answer := Response{Raw: string(data), Usage: Usage{
		Input: u.Input - u.Details.Cached - u.Details.Writes, CacheRead: u.Details.Cached, CacheWrite: u.Details.Writes, Output: u.Output,
	}}
	if r.Status == "incomplete" {
		switch r.Incomplete.Reason {
		case "max_output_tokens":
			answer.StopReason = "max_tokens"
		case "content_filter":
			answer.StopReason = "content_filter"
		default:
			answer.StopReason = "incomplete"
		}
		return answer, nil
	}
	if r.Status != "completed" {
		return answer, ErrNoAnswer
	}
	for _, item := range r.Output {
		if item.Type == "reasoning" {
			continue
		}
		if item.Type != "message" || item.Role != "assistant" || item.Status != "completed" || len(item.Content) != 1 || answer.StopReason != "" {
			return Response{Usage: answer.Usage}, ErrNoAnswer
		}
		part := item.Content[0]
		switch part.Type {
		case "refusal":
			answer.StopReason = "refusal"
		case "output_text":
			text := strings.TrimSpace(part.Text)
			if !strings.HasPrefix(text, "{") || !json.Valid([]byte(text)) {
				return answer, ErrNoAnswer
			}
			answer.Text, answer.StopReason = text, "end_turn"
		default:
			return answer, ErrNoAnswer
		}
	}
	if answer.StopReason == "" {
		return answer, ErrNoAnswer
	}
	return answer, nil
}
