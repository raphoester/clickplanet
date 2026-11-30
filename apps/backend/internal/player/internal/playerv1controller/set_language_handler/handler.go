package set_language_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/usecases/set_language_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in set_language_usecase.In) (languages.Language, error)
}

func New(useCase UseCase) SetLanguageHandler {
	return SetLanguageHandler{useCase: useCase}
}

type SetLanguageHandler struct {
	useCase UseCase
}

func (h SetLanguageHandler) SetLanguage(
	ctx context.Context,
	req *connect.Request[playerv1.SetLanguageRequest],
) (*connect.Response[playerv1.SetLanguageResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}

	told := req.Msg.GetLanguage()
	kept, err := h.useCase.Execute(ctx, set_language_usecase.In{
		Account: account, Linked: cpctx.GetLinked(ctx), Tag: languages.Tag(told.GetTag()), Picked: told.GetPicked(),
	})
	switch {
	case errors.Is(err, languages.ErrGuest):
		return nil, connect.NewError(connect.CodePermissionDenied, languages.ErrGuest)
	case errors.Is(err, languages.ErrUnknownLanguage):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}

	answer := kept.TakeSnapshot()
	return connect.NewResponse(&playerv1.SetLanguageResponse{
		Language: &playerv1.Language{Tag: string(answer.Tag), Picked: answer.Picked},
	}), nil
}
