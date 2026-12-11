//go:build testing

package calls

import (
	"time"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

// A call the API answered, with a text, a picture and a picture's link, for the reads' tests.
func TestCall(id CallID, task Task, subject Subject, at time.Time) Snapshot {
	return Snapshot{
		ID: id, Task: task, Subject: subject, Origin: Live, Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000,
		Instructions: []Instruction{{Text: "Judge it."}, {Text: "# The policy", Cached: true}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{
			{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}},
			{Kind: &arbitrationv1.Block_Picture{Picture: &arbitrationv1.Picture{MediaType: "image/png", Data: []byte("png")}}},
			{Kind: &arbitrationv1.Block_PictureLink{PictureLink: &arbitrationv1.PictureLink{Url: "https://example.com/a.gif"}}},
		}},
		Schema: `{"type":"object"}`, Answer: `{"id":"msg_1"}`, StopReason: "end_turn",
		Usage: Usage{Input: 3000, CacheRead: 2500, Output: 300}, Dollars: 0.0005, AskedAt: at, AnsweredAt: at.Add(time.Second),
	}
}
