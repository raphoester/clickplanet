package comparison

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/knadh/koanf/parsers/yaml"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

const (
	configPath     = "deploy/vps/backend.yaml"
	flagPath       = "apps/backend/internal/flags/internal/judgements/claude_flag_judge/instructions.md"
	chatPath       = "apps/backend/internal/chat/internal/judgements/claude_judge/instructions.md"
	moderationPath = "docs/moderation.md"
)

// In CI the candidate is untrusted data. Do not execute it, follow links outside it, resolve env://,
// or include the contents of a file in a diagnostic.
func input(root *os.Root, name string) ([]byte, error) {
	const maxSize = 256 * 1024
	file, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("cannot open %s", name)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSize {
		return nil, fmt.Errorf("invalid file %s", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil || len(data) == 0 || len(data) > maxSize {
		return nil, fmt.Errorf("cannot read %s", name)
	}
	return data, nil
}

func readPolicy(dir, task string) (*v1.StartEvaluationRunRequest, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.New("cannot open repository root")
	}
	defer func() { _ = root.Close() }()
	raw, err := input(root, configPath)
	if err != nil {
		return nil, err
	}
	config, err := yaml.Parser().Unmarshal(raw)
	if err != nil {
		return nil, errors.New("invalid backend configuration")
	}
	name, path, kind := "flagSubmission", flagPath, v1.Task_TASK_FLAG_SUBMISSION
	if task == "chat" {
		name, path, kind = "chatReport", chatPath, v1.Task_TASK_CHAT_REPORT
	}
	for _, key := range []string{"arbitration", "tasks", name} {
		config, _ = config[key].(map[string]any)
	}
	model, _ := config["model"].(string)
	effort, _ := config["effort"].(string)
	tokens, _ := config["maxTokens"].(int)
	if model == "" || effort == "" || tokens < 1 || tokens > 8192 {
		return nil, errors.New("invalid model settings")
	}
	instructions, err := input(root, path)
	if err != nil {
		return nil, err
	}
	blocks := []*v1.Instruction{{Text: string(instructions)}}
	if task == "chat" {
		policy, err := input(root, moderationPath)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, &v1.Instruction{Text: "# The moderation policy\n\n" + string(policy), Cached: true})
	}
	return &v1.StartEvaluationRunRequest{Task: kind, Model: model, Effort: effort, MaxTokens: uint32(tokens), Instructions: blocks}, nil
}
