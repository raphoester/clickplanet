package flags

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/postgres_appeal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/usecases/answer_appeal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/usecases/appeal_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/appeals/usecases/reopen_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/random_flag_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/add_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/close_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/expire_flags_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/open_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/rename_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/restate_flags_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/set_anthem_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/postgres_credit_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/use_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/uuid_credit_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/feed/usecases/tell_streams_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/add_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/admin_grant_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/appeal_submission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/approve_submission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/backfill_decision_ids_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/close_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/create_flag_upload_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/create_submission_upload_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/credits_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/delete_rejected_picture_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/flagmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/get_payable_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_credits_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_flags_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_flags_handler/flags_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_my_submissions_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_submissions_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_unpaid_submissions_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/open_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/open_submitted_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/reject_submission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/rename_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/reopen_submission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/set_anthem_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissionmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissions_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submit_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/take_back_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/use_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/get_payable_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/grant_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/grant_time_usecase/log_grant_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/release_held_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/take_back_time_usecase/log_take_back_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/claude_flag_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/postgres_judgement_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/review_verdicts"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/judge_submissions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/keep_judgement_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/usecases/reverse_approval_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures/s3_picture_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures/usecases/create_upload_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures/uuid_upload_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/approve_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/create_submission_upload_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/delete_rejected_picture_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/open_submitted_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/reject_submission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/submit_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/uuid_submission_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/approved_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/decision_marked_wrong_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/told_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/verdict_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "flags"

// The flags a page that reads nothing may fall behind before its stream is closed: it opens it again and reads the list.
const streamBuffer = 32

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config.withDefaults(), props)
		},
	}
}

func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("failed to dial the other modules: %w", err)
	}
	arbitration := arbitrationv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the flags module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	redis := cpredis.New(config.Redis, props.Metrics)
	if err := redis.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the flags module to redis: %w", err)
	}

	clock := cptime.SystemClock{}
	files, err := cps3.New(config.Pictures.bucket(), clock, &http.Client{Timeout: bucketTimeout})
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to build the bucket of the flags' pictures: %w", err)
	}
	bucket := s3_picture_bucket.New(files, config.Pictures.UploadTTL)
	rules := pictures.Rules{MaxBytes: config.Pictures.MaxBytes}
	messages := flagmessage.New(config.Pictures.PublicBaseURL)

	store := postgres_flag_store.New(db)
	// Facts decided before this boot are told again for the other modules, never to the pages: they read the list.
	streams := feed.NewBoard(streamBuffer)
	tell := tell_streams_usecase.New(feed.NewsSince(clock.Now()), store, streams)
	opened, err := cpredis.Subscribe(ctx, redis, "flags-streams-opened",
		log_subscriber.New(told_subscriber.NewOpened(tell), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the streams to flags.v1.FlagOpened: %w", err)
	}
	closed, err := cpredis.Subscribe(ctx, redis, "flags-streams-closed",
		log_subscriber.New(told_subscriber.NewClosed(tell), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the streams to flags.v1.FlagClosed: %w", err)
	}
	renamed, err := cpredis.Subscribe(ctx, redis, "flags-streams-renamed",
		log_subscriber.New(told_subscriber.NewRenamed(tell), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the streams to flags.v1.FlagRenamed: %w", err)
	}
	anthems, err := cpredis.Subscribe(ctx, redis, "flags-streams-anthems",
		log_subscriber.New(told_subscriber.NewAnthemChanged(tell), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the streams to flags.v1.AnthemChanged: %w", err)
	}

	// Each module keeps what it heard: one that subscribed after a flag was told hears it at the next boot.
	if err := restate_flags_usecase.New(db, store, cpoutbox.New(db)).Execute(ctx); err != nil {
		_ = redis.Close()
		_ = db.Close()
		return err //nolint:wrapcheck // the use case named it.
	}

	gallery := pictures.NewGallery(bucket, rules)
	submitted := postgres_submission_store.New(db)
	opening := catalog.NewOpening(random_flag_ids.Provider{}, clock)

	judged := postgres_judgement_store.New(db)
	appealed := postgres_appeal_store.New(db)

	// The shop's payments: the time each bought, granted once, and taken back after a refund.
	paidTime := postgres_grant_store.New(db)
	grantTime := grant_time_usecase.New(opening, clock, db,
		grant_time_usecase.Stores{Grants: paidTime, Submissions: submitted, Judgements: judged, Flags: store},
		cpoutbox.New(db),
	)
	takeBackTime := take_back_time_usecase.New(clock, db, paidTime, store, cpoutbox.New(db))
	// A flag paid for before its review opens when its approval is heard.
	released, err := cpredis.Subscribe(ctx, redis, "flags-release-held",
		log_subscriber.New(approved_subscriber.New(release_held_time_usecase.New(
			opening, clock, db, release_held_time_usecase.Stores{Grants: paidTime, Submissions: submitted, Flags: store},
			cpoutbox.New(db),
		), props.Logger), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe to flags.v1.SubmissionApproved: %w", err)
	}
	// An appeal is answered by the operator's verdict on its submission.
	answer := answer_appeal_usecase.New(db, appealed)
	answeredYes, err := cpredis.Subscribe(ctx, redis, "flags-appeals-approved",
		log_subscriber.New(verdict_subscriber.NewApproved(answer), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the appeals to flags.v1.SubmissionApproved: %w", err)
	}
	answeredNo, err := cpredis.Subscribe(ctx, redis, "flags-appeals-rejected",
		log_subscriber.New(verdict_subscriber.NewRejected(answer), props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the appeals to flags.v1.SubmissionRejected: %w", err)
	}
	uploads := create_upload_usecase.New(uuid_upload_ids.Provider{}, rules, bucket)
	uploadLimiter := cpratelimit.New("flags-upload-limiter", config.SubmissionUploads, clock)
	props.Runners.Add(uploadLimiter)

	held := postgres_credit_store.New(db)
	grantCredit := grant_credit_usecase.New(clock, db, held)
	approve := approve_submission_usecase.New(clock, gallery, db,
		approve_submission_usecase.Stores{Submissions: submitted, Flags: store}, cpoutbox.New(db))
	reopen := reopen_submission_usecase.New(clock, db, reopen_submission_usecase.Stores{Submissions: submitted, Judgements: judged, Appeals: appealed})
	reject := reject_submission_usecase.New(clock, db, submitted, cpoutbox.New(db))
	closeFlag := close_flag_usecase.New(clock, db, store, submitted, cpoutbox.New(db))
	reversal := decision_marked_wrong_subscriber.Subscriber{
		Tx: db, Judgements: judged, Approve: approve,
		ReverseApproval: reverse_approval_usecase.UseCase{
			Tx: db, Clock: clock, Credits: grantCredit, TakeBack: takeBackTime, Reject: reject, Close: closeFlag, Outbox: cpoutbox.New(db),
			Stores: reverse_approval_usecase.Stores{Submissions: submitted, Flags: store, Grants: paidTime},
		},
	}
	wrong, err := cpredis.Subscribe(ctx, redis, "flags-wrong-decisions", log_subscriber.New(reversal, props.Logger))
	if err != nil {
		_ = redis.Close()
		_ = db.Close()
		return fmt.Errorf("subscribe to arbitration decisions: %w", err)
	}
	judging := judge_submissions_usecase.NewRunner(judgeEvery, judge_submissions_usecase.New(
		clock, judgements.Cases{Judgements: judged, Submissions: submitted, Pictures: gallery, Flags: store},
		claude_flag_judge.New(arbitration), review_verdicts.New(approve, reject),
		keep_judgement_usecase.New(clock, db, submitted, judged, cpoutbox.New(db)),
	), props.Logger)

	// Not a closer: closers run before the runners stop, and the relay uses the pool.
	runners := []cpbootstrap.Runner{
		judging,
		expire_flags_usecase.NewRunner(expiryInterval, expire_flags_usecase.New(clock, db, store, cpoutbox.New(db)),
			props.Logger),
		cpredis.CloseAfter(redis, props.Logger, opened, closed, renamed, anthems, released, wrong, answeredYes, answeredNo,
			cpoutbox.NewRelay("flags-outbox", db, redis, props.Logger)),
	}
	// Not a closer: closers run before the runners stop, and the relay uses the pool.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, runners...))

	list := list_flags_handler.New(flags_query.NewPostgresQuery(db, messages))
	reviews := submissionmessage.New(messages, bucket)
	review := submissions_query.EveryWaiting
	if config.PaidReview {
		review = submissions_query.PaidWaiting
	}
	submittedQuery := submissions_query.NewPostgresQuery(db, reviews, review)
	// Flag time held, from coins or the operator, used later on a flag as a payment's time.
	heldQuery := credits_query.NewPostgresQuery(db)
	if err := props.RPC.Mount(
		func(options ...connect.HandlerOption) (string, http.Handler) {
			return flagsv1connect.NewFlagServiceHandler(flagsv1controller.FlagService{
				ListFlagsHandler: list,
				ListenForEventsHandler: listen_for_events_handler.New(
					listen_for_events_usecase.New(streams, props.Server.StreamHeartbeat), messages,
				),
				CreateSubmissionUploadHandler: create_submission_upload_handler.New(
					create_submission_upload_usecase.New(uploads),
				),
				SubmitFlagHandler: submit_flag_handler.New(
					submit_flag_usecase.New(uuid_submission_ids.Provider{}, clock, gallery, db, submitted), reviews,
				),
				ListMySubmissionsHandler: list_my_submissions_handler.New(submittedQuery, heldQuery),
				AppealSubmissionHandler: appeal_submission_handler.New(appeal_submission_usecase.New(clock, db,
					appeal_submission_usecase.Stores{Submissions: submitted, Judgements: judged, Appeals: appealed},
					cpoutbox.New(db),
				), reviews),
				SetAnthemHandler: set_anthem_handler.New(set_anthem_usecase.New(clock, db, store, cpoutbox.New(db))),
			}, options...)
		},
		flagsv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		flagsv1controller.NewUploadLimitInterceptor(uploadLimiter),
	); err != nil {
		return fmt.Errorf("failed to mount flags.v1.FlagService: %w", err)
	}
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return flagsv1connect.NewInternalServiceHandler(flagsv1controller.InternalService{
			UseCreditHandler:             use_credit_handler.New(use_credit_usecase.New(clock, db, held, grantTime)),
			GetPayableHandler:            get_payable_handler.New(get_payable_usecase.New(submitted, store)),
			ListUnpaidSubmissionsHandler: list_unpaid_submissions_handler.New(submittedQuery),
			GrantCreditHandler:           grant_credit_handler.New(grantCredit),
			GrantTimeHandler:             grant_time_handler.New(log_grant_time.New(grantTime, props.Logger)),
			TakeBackTimeHandler:          take_back_time_handler.New(log_take_back_time.New(takeBackTime, props.Logger)),
		}, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount flags.v1.InternalService: %w", err)
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return flagsv1connect.NewAdminServiceHandler(flagsv1controller.AdminService{
			BackfillHandler:         backfill_decision_ids_handler.BackfillHandler{DB: db, Client: arbitration},
			ListFlagsHandler:        list,
			CreateFlagUploadHandler: create_flag_upload_handler.New(uploads),
			OpenFlagHandler: open_flag_handler.New(open_flag_usecase.New(
				opening, gallery, db, store, cpoutbox.New(db),
			), messages),
			AddTimeHandler:           add_time_handler.New(add_time_usecase.New(clock, db, store, cpoutbox.New(db)), messages),
			CloseFlagHandler:         close_flag_handler.New(closeFlag, messages),
			RenameFlagHandler:        rename_flag_handler.New(rename_flag_usecase.New(clock, db, store, cpoutbox.New(db)), messages),
			ListSubmissionsHandler:   list_submissions_handler.New(submittedQuery),
			ApproveSubmissionHandler: approve_submission_handler.New(approve, reviews),
			RejectSubmissionHandler:  reject_submission_handler.New(reject, reviews),
			DeleteRejectedPictureHandler: delete_rejected_picture_handler.New(
				delete_rejected_picture_usecase.New(db, submitted, gallery), reviews),
			ReopenSubmissionHandler: reopen_submission_handler.New(reopen, reviews),
			OpenSubmittedFlagHandler: open_submitted_flag_handler.New(open_submitted_flag_usecase.New(
				opening, db, submitted, store, cpoutbox.New(db),
			), messages),
			GrantCreditHandler: admin_grant_credit_handler.New(grantCredit, uuid_credit_ids.Provider{}),
			ListCreditsHandler: list_credits_handler.New(heldQuery),
		}, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount flags.v1.AdminService: %w", err)
	}

	props.Logger.Info("flags built", slog.String("schema", config.Database.Schema),
		slog.Bool("pictures", config.Pictures.Enabled))
	return nil
}

type Config struct {
	// The flags opened since the game shipped, and the outbox of what is told of them.
	Database cppg.Config
	// Where it tells each flag opened or closed.
	Redis cpredis.Config
	// The pictures of the flags opened since the game shipped.
	Pictures PicturesConfig
	// The pictures of flags an account and an address may upload in a day, for a submission.
	SubmissionUploads cpratelimit.Config
	// While the shop sells, a submission reaches the operator's review once its time is paid. main sets it from the
	// shop's config.
	PaidReview bool
}

// How often the judge looks for flags sent: a buyer is on Stripe's page meanwhile.
const judgeEvery = 3 * time.Second

// In the support module's bucket: uploaded under flags/uploads/, private, and drawn again under flags/pictures/, which
// Cloudflare serves on the public domain.
type PicturesConfig struct {
	Enabled  bool
	MaxBytes int64
	// The backoffice asks for a link right before it sends the file.
	UploadTTL time.Duration
	// The public domain's origin, such as https://media.clickplanet.lol: the pages read the pictures from it.
	PublicBaseURL string
	Bucket        cps3.Config
}

// Off, the bucket block is not read, and every picture call is FailedPrecondition: no flag can be opened.
func (c PicturesConfig) bucket() cps3.Config {
	if !c.Enabled {
		return cps3.Config{}
	}
	return c.Bucket
}

const (
	bucketTimeout = 10 * time.Second
	// A flag closes at most this long after its end.
	expiryInterval = 30 * time.Second

	defaultUploadsADay = 20
	day                = 24 * time.Hour

	defaultMaxPictureBytes = 5 << 20
	defaultUploadTTL       = 10 * time.Minute
	// A bucket refuses a link signed for longer.
	maxLinkTTL = 7 * 24 * time.Hour
)

func (c Config) withDefaults() Config {
	if c.Pictures.MaxBytes <= 0 {
		c.Pictures.MaxBytes = defaultMaxPictureBytes
	}
	if c.Pictures.UploadTTL <= 0 {
		c.Pictures.UploadTTL = defaultUploadTTL
	}
	// A burst of a day's allowance, refilled over the day.
	if c.SubmissionUploads.Burst <= 0 {
		c.SubmissionUploads.Burst = defaultUploadsADay
	}
	if c.SubmissionUploads.PerSecond <= 0 {
		c.SubmissionUploads.PerSecond = float64(c.SubmissionUploads.Burst) / day.Seconds()
	}
	return c
}

func (c Config) Validate() error {
	var errs []error
	if err := c.Database.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("flags.database: %w", err))
	}
	if err := c.Redis.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("flags.redis: %w", err))
	}
	if !c.Pictures.Enabled {
		return errors.Join(errs...)
	}
	if err := c.Pictures.Bucket.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("flags.pictures.bucket: %w", err))
	}
	if base, err := url.Parse(c.Pictures.PublicBaseURL); err != nil || base.Scheme != "https" || base.Host == "" ||
		(base.Path != "" && base.Path != "/") || base.RawQuery != "" {
		errs = append(errs, fmt.Errorf("flags.pictures.publicBaseURL is %q, and must be an https origin such as "+
			"https://media.clickplanet.lol", c.Pictures.PublicBaseURL))
	}
	if c.Pictures.UploadTTL > maxLinkTTL {
		errs = append(errs, fmt.Errorf("flags.pictures.uploadTTL is %s, and a bucket takes %s at most",
			c.Pictures.UploadTTL, maxLinkTTL))
	}
	return errors.Join(errs...)
}
