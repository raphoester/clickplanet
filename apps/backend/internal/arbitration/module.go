package arbitration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/arbitrate_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/erase_decision_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_handler/decision_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_picture_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_picture_handler/picture_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_decisions_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_decisions_handler/decisions_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_tasks_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/mark_decision_wrong_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/claude_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/openai_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/postgres_decision_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase/log_arbitrate"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/erase_decision_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/erase_decision_usecase/audit_erase_decision"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/mark_wrong_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "arbitration"

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config, props)
		},
	}
}

func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	clock := cptime.SystemClock{}

	model, err := modelOf(config)
	if err != nil {
		return err
	}

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect arbitration to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	settings := config.Tasks.settings()
	settings[""] = config.Defaults.settings()
	redis := cpredis.New(config.Redis, props.Metrics)
	if err := redis.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("connect arbitration to redis: %w", err)
	}
	relay := cpredis.CloseAfter(redis, props.Logger, cpoutbox.NewRelay(moduleName, db, redis, props.Logger))
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, relay))

	store := postgres_decision_store.New(db)
	internal := arbitrationv1controller.InternalService{
		ArbitrateHandler: arbitrate_handler.New(log_arbitrate.New(
			arbitrate_usecase.New(decisions.NewDesk(settings, store), model, store, clock), props.Logger)),
	}
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return arbitrationv1connect.NewInternalServiceHandler(internal, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount arbitration.v1.InternalService: %w", err)
	}

	admin := arbitrationv1controller.AdminService{
		ListTasksHandler: list_tasks_handler.ListTasksHandler{DB: db},
		MarkDecisionWrongHandler: mark_decision_wrong_handler.MarkDecisionWrongHandler{
			UseCase: mark_wrong_usecase.New(db, store, cpoutbox.New(db), clock),
		},

		ListDecisionsHandler:      list_decisions_handler.New(decisions_query.NewPostgresQuery(db)),
		GetDecisionHandler:        get_decision_handler.New(decision_query.NewPostgresQuery(db)),
		GetDecisionPictureHandler: get_decision_picture_handler.New(picture_query.NewPostgresQuery(db)),
		EraseDecisionHandler: erase_decision_handler.New(
			audit_erase_decision.New(erase_decision_usecase.New(db, store, clock), props.Logger)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return arbitrationv1connect.NewAdminServiceHandler(admin, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount arbitration.v1.AdminService: %w", err)
	}

	keyed := config.OpenAI.APIKey != ""
	if config.provider() == anthropic {
		keyed = config.Anthropic.APIKey != ""
	}
	props.Logger.Info("arbitration built", slog.String("schema", config.Database.Schema),
		slog.String("provider", config.provider()), slog.Bool("keyed", keyed))
	return nil
}

// Construct exactly one adapter. A missing key or a failed request never selects the other provider.
func modelOf(config Config) (arbitrate_usecase.Model, error) {
	switch config.provider() {
	case openAI:
		client, err := cpopenai.NewClient(config.OpenAI)
		if errors.Is(err, cpopenai.ErrNoKey) {
			return openai_model.Unkeyed{}, nil
		}
		if err != nil {
			return nil, fmt.Errorf("failed to build OpenAI client: %w", err)
		}
		return openai_model.New(client), nil
	case anthropic:
		return claudeModel(config.Anthropic)
	default:
		return nil, fmt.Errorf("unknown arbitration provider %q", config.Provider)
	}
}

func claudeModel(config cpanthropic.Config) (arbitrate_usecase.Model, error) {
	client, err := cpanthropic.NewClient(config)
	if errors.Is(err, cpanthropic.ErrNoKey) {
		return claude_model.Unkeyed{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to build the client of Anthropic's API: %w", err)
	}
	return claude_model.New(client), nil
}
