//go:build testing

package openai_model_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/openai_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

// One paid request with synthetic evidence. Opting in without a key must fail the evaluation.
func TestLiveOpenAI(t *testing.T) {
	if os.Getenv("CLICKPLANET_LIVE_OPENAI") != "1" {
		t.Skip("set CLICKPLANET_LIVE_OPENAI=1 to spend API credits")
	}
	client, err := cpopenai.NewClient(cpopenai.Config{APIKey: os.Getenv("OPENAI_API_KEY")})
	require.NoError(t, err)

	square := image.NewRGBA(image.Rect(0, 0, 128, 128))
	draw.Draw(square, square.Bounds(), image.NewUniform(color.RGBA{B: 255, A: 255}), image.Point{}, draw.Src)
	var picture bytes.Buffer
	require.NoError(t, png.Encode(&picture, square))
	asked := decisions.Question{
		Task: "example.color", Subject: "square",
		Instructions: []decisions.Instruction{{Text: "Identify the dominant color of the supplied picture.", Cached: true}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{
			{Kind: &arbitrationv1.Block_Picture{Picture: &arbitrationv1.Picture{MediaType: "image/png", Data: picture.Bytes()}}},
			{Kind: &arbitrationv1.Block_Text{Text: "What color is the square?"}},
		}},
		Schema: `{"type":"object","properties":{"color":{"type":"string","enum":["red","blue","green"]}},"required":["color"],"additionalProperties":false}`,
	}
	task := decisions.Settings{Model: cpopenai.DefaultModel, Effort: "medium", MaxTokens: 1000, Timeout: time.Minute}
	reply, err := openai_model.New(client).Ask(t.Context(), task, asked)
	require.NoError(t, err)
	require.Equal(t, decisions.Finished, reply.Ending(), reply.StopReason)
	require.JSONEq(t, `{"color":"blue"}`, reply.Text)
}
