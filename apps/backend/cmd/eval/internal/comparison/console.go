package comparison

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type console struct{ host string }

const rpc = "docker exec -i cp-backend wget -qO- -T 20 --header 'Content-Type: application/json' --post-file=/dev/stdin http://127.0.0.1:8081/arbitration.v1.AdminService/"

func (c console) start(ctx context.Context, in *v1.StartEvaluationRunRequest) (*v1.EvaluationRun, error) {
	var response v1.StartEvaluationRunResponse
	if err := c.ask(ctx, rpc+"StartEvaluationRun", in, &response); err != nil {
		return nil, err
	}
	return response.GetRun(), nil
}

func (c console) result(ctx context.Context, id string) (*v1.EvaluationRun, error) {
	var response v1.GetEvaluationRunResponse
	if err := c.ask(ctx, rpc+"GetEvaluationRun", &v1.GetEvaluationRunRequest{Id: id}, &response); err != nil {
		return nil, err
	}
	return response.GetRun(), nil
}

func (c console) ask(ctx context.Context, command string, in, out proto.Message) error {
	if c.host == "" || strings.HasPrefix(c.host, "-") {
		return errors.New("set CLICKPLANET_SSH or -ssh")
	}
	body, err := protojson.Marshal(in)
	if err != nil {
		return errors.New("invalid request")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// Both commands are constants. The proposal travels only on stdin and never enters a shell.
	call := exec.CommandContext(ctx, "ssh", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "ForwardAgent=no", "-o", "ClearAllForwardings=yes", "--", c.host, command) //nolint:gosec // fixed RPC commands, operator's host follows --.
	call.Stdin = bytes.NewReader(body)
	raw, err := call.Output()
	if err != nil {
		return fmt.Errorf("private console request failed: %w", err)
	}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(raw, out); err != nil {
		return errors.New("invalid response from the private console")
	}
	return nil
}
