// Package tasks names a task on the wire and in the domain.
package tasks

import (
	"fmt"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

func Of(task arbitrationv1.Task) (calls.Task, error) {
	switch task {
	case arbitrationv1.Task_TASK_FLAG_SUBMISSION:
		return calls.FlagSubmission, nil
	case arbitrationv1.Task_TASK_CHAT_REPORT:
		return calls.ChatReport, nil
	case arbitrationv1.Task_TASK_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %s", calls.ErrUnknownTask, task)
}
