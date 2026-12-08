package play_rule_set_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

type Rules interface {
	Play(ctx context.Context, choice cprules.Choice) (cprules.Snapshot[*missionsv1.Rules], bool, error)
}

func New(rules Rules) PlayRuleSetHandler {
	return PlayRuleSetHandler{rules: rules}
}

type PlayRuleSetHandler struct {
	rules Rules
}

func (h PlayRuleSetHandler) PlayRuleSet(
	ctx context.Context,
	req *connect.Request[missionsv1.PlayRuleSetRequest],
) (*connect.Response[missionsv1.PlayRuleSetResponse], error) {
	taken, _, err := h.rules.Play(ctx, cprules.Choice{
		Set: cprules.SetName(req.Msg.GetRuleSet()), DecidedAt: req.Msg.GetDecidedAt().AsTime(),
	})
	switch {
	case errors.Is(err, cprules.ErrUnknownSet), errors.Is(err, cprules.ErrInvalidSet):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&missionsv1.PlayRuleSetResponse{Played: string(taken.Name)}), nil
}
