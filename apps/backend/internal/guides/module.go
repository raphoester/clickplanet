package guides

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1/guidesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/get_guides_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/get_guides_handler/marks_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/mark_guides_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "guides"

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
	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the guides module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the guides module to redis: %w", err)
	}

	projection := marks.NewPostgresProjection(db)
	forgotten, err := cpredis.Subscribe(ctx, streams, "guides-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(projection), props.Logger))
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the guides module: %w", err)
	}
	// Not a closer: closers run before the runners stop, and the runners use the pool.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger, forgotten)))

	service := guidesv1controller.GuideService{
		GetGuidesHandler:  get_guides_handler.New(marks_query.NewPostgresQuery(db)),
		MarkGuidesHandler: mark_guides_handler.New(projection),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return guidesv1connect.NewGuideServiceHandler(service, options...)
	},
		guidesv1controller.NewSessionInterceptor(props.Sessions, cptime.SystemClock{}, props.Metrics),
	); err != nil {
		return fmt.Errorf("failed to mount guides.v1.GuideService: %w", err)
	}

	props.Logger.Info("guides built", slog.String("schema", config.Database.Schema))
	return nil
}
