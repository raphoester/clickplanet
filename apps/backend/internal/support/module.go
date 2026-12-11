package support

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1/supportv1connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/commands/decide_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/mime_reader"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/postgres_conversation_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/usecases/answer_note_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/usecases/answer_note_usecase/audit_answer_note"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/usecases/close_note_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/usecases/receive_reply_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/conversations/usecases/receive_reply_usecase/log_receive_reply"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions/postgres_decision_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions/usecases/decide_report_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions/usecases/decide_report_usecase/audit_decide_report"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/letter_post"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/postgres_letter_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/anonymize_letters_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/close_letter_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/prune_letters_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/receive_letter_reply_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/receive_letter_reply_usecase/log_receive_letter_reply"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/write_letter_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/usecases/write_letter_usecase/audit_write_letter"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/uuid_letter_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/mailroomcontroller/receive_reply_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/mail_post"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/postgres_note_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/rpc_addresses"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/s3_attachment_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/usecases/anonymize_notes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/usecases/create_upload_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/usecases/prune_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/usecases/prune_usecase/log_prune"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/usecases/report_bug_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/usecases/suggest_feature_usecase"
	note_ids "github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/uuid_id_provider"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports/postgres_report_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports/usecases/forget_reports_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports/usecases/prune_reports_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports/usecases/report_player_usecase"
	report_ids "github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports/uuid_id_provider"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/answer_note_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/close_letter_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/close_note_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/create_upload_handler"
	admin_decide_report_handler "github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/decide_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_attachment_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_report_handler/report_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_letters_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_letters_handler/letters_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_notes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_notes_handler/notes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_reports_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_reports_handler/reports_query"
	report_players "github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_reports_handler/reports_query/rpc_players"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/report_bug_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/report_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/suggest_feature_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/write_letter_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/uploads"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/uploads/postgres_upload_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/uploads/usecases/discard_unsent_usecase"
)

const moduleName = "support"

const (
	bucketTimeout = 4 * time.Second
	mailTimeout   = 10 * time.Second
)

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
	clock := cptime.SystemClock{}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the support module asks the player module how to name the accounts of a report and where to answer a note: %w", err)
	}
	player := playerv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the support module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the support module to redis: %w", err)
	}
	closeStores := func() {
		_ = streams.Close()
		_ = db.Close()
	}

	noteStore := postgres_note_store.New(db)
	conversationStore := postgres_conversation_store.New(db)
	reportStore := postgres_report_store.New(db)
	uploadStore := postgres_upload_store.New(db)
	letterStore := postgres_letter_store.New(db)

	bucket, err := s3_attachment_bucket.New(config.Attachments.bucket(), config.Attachments.lifetimes(), clock,
		&http.Client{Timeout: bucketTimeout})
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to build the bucket of the attachments: %w", err)
	}
	rules := config.Attachments.rules()
	shelf := uploads.NewShelf(uploadStore, config.Attachments.MaxStoredBytes, clock)

	notePrune := log_prune.New(prune_usecase.New(config.Retention, clock, noteStore, conversationStore),
		props.Logger.With(slog.String("pruned", "notes")))
	reportPrune := log_prune.New(prune_reports_usecase.New(config.Retention, clock, reportStore),
		props.Logger.With(slog.String("pruned", "reports")))
	letterPrune := log_prune.New(prune_letters_usecase.New(config.Retention, clock, letterStore),
		props.Logger.With(slog.String("pruned", "letters")))
	unsentDiscard := log_prune.New(discard_unsent_usecase.New(config.Attachments.KeepUnsent, clock, uploadStore, bucket),
		props.Logger.With(slog.String("pruned", "unsent files")))

	noteDeletions, err := cpredis.Subscribe(ctx, streams, "support-notes-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(anonymize_notes_usecase.New(noteStore, conversationStore)), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe the notes to player.v1.PlayerForgotten: %w", err)
	}

	reportDeletions, err := cpredis.Subscribe(ctx, streams, "support-reports-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(forget_reports_usecase.New(reportStore)), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe the reports to player.v1.PlayerForgotten: %w", err)
	}

	letterDeletions, err := cpredis.Subscribe(ctx, streams, "support-letters-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(anonymize_letters_usecase.New(letterStore)), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe the letters to player.v1.PlayerForgotten: %w", err)
	}

	decideReport := decide_report_usecase.New(postgres_decision_store.New(db), clock)
	decisionCommands, err := cpredis.Handle(ctx, streams,
		log_subscriber.New(decide_report_handler.New(decideReport, props.Logger), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to handle support.v1.DecideReport: %w", err)
	}

	// Not a closer: closers run before the runners stop, and the runners use the pool.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger,
		prune_usecase.NewRunner(config.PruneInterval, notePrune, reportPrune, letterPrune, unsentDiscard),
		cpredis.CloseAfter(streams, props.Logger, noteDeletions, reportDeletions, letterDeletions, decisionCommands,
			cpoutbox.NewRelay("support-outbox", db, streams, props.Logger))))

	limiter := cpratelimit.New("support-limiter", config.RateLimiter, clock)
	props.Runners.Add(limiter)
	noteLimiter := cpratelimit.New("support-note-limiter", config.NoteLimiter, clock)
	props.Runners.Add(noteLimiter)
	uploadLimiter := cpratelimit.New("support-upload-limiter", config.UploadLimiter, clock)
	props.Runners.Add(uploadLimiter)

	addresses := rpc_addresses.New(player)
	service := supportv1controller.SupportService{
		SuggestFeatureHandler: suggest_feature_handler.New(
			suggest_feature_usecase.New(note_ids.Provider{}, clock, rules, noteStore, bucket, addresses)),
		ReportBugHandler: report_bug_handler.New(
			report_bug_usecase.New(note_ids.Provider{}, clock, rules, noteStore, bucket, addresses)),
		ReportPlayerHandler: report_player_handler.New(report_player_usecase.New(
			report_ids.Provider{}, clock, db, reportStore, cpoutbox.New(db))),
		GetAttachmentRulesHandler: get_attachment_rules_handler.New(rules, shelf),
		CreateUploadHandler:       create_upload_handler.New(create_upload_usecase.New(note_ids.Provider{}, rules, shelf, bucket)),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return supportv1connect.NewSupportServiceHandler(service, options...)
	},
		supportv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		supportv1controller.NewRateLimitInterceptor(limiter),
		supportv1controller.NewNoteLimitInterceptor(noteLimiter),
		supportv1controller.NewUploadLimitInterceptor(uploadLimiter),
	); err != nil {
		return fmt.Errorf("failed to mount support.v1.SupportService: %w", err)
	}

	mailer, err := cpmail.New(config.Email, props.Logger, &http.Client{Timeout: mailTimeout})
	if err != nil {
		return fmt.Errorf("failed to build the mailer of the answers: %w", err)
	}
	if config.Email.Delivery == cpmail.DeliveryLog {
		props.Logger.Warn("support.email.delivery is log: answers to notes are written to the log, not sent")
	}
	from, err := cpmail.AddressOf(config.Email.From)
	if err != nil {
		return fmt.Errorf("support.email.from: %w", err)
	}
	inbox := notes.NewInbox(from)
	post := mail_post.New(mailer, config.Email.Sender(), inbox)

	adminService := supportv1controller.AdminService{
		ListNotesHandler:    list_notes_handler.New(notes_query.NewPostgresQuery(db, bucket)),
		ListReportsHandler:  list_reports_handler.New(reports_query.NewPostgresQuery(db, report_players.New(player))),
		DecideReportHandler: admin_decide_report_handler.New(audit_decide_report.New(decideReport, props.Logger)),
		AnswerNoteHandler: answer_note_handler.New(audit_answer_note.New(
			answer_note_usecase.New(noteStore, conversationStore, post, clock), props.Logger)),
		CloseNoteHandler: close_note_handler.New(close_note_usecase.New(conversationStore, clock)),
		WriteLetterHandler: write_letter_handler.New(audit_write_letter.New(write_letter_usecase.New(
			uuid_letter_ids.Provider{}, addresses, letterStore, letter_post.New(mailer, config.Email.Sender(), inbox), clock,
		), props.Logger)),
		ListLettersHandler: list_letters_handler.New(letters_query.NewPostgresQuery(db)),
		CloseLetterHandler: close_letter_handler.New(close_letter_usecase.New(letterStore, clock)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return supportv1connect.NewAdminServiceHandler(adminService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount support.v1.AdminService: %w", err)
	}
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return supportv1connect.NewInternalServiceHandler(supportv1controller.InternalService{
			GetReportHandler: get_report_handler.New(report_query.NewPostgresQuery(db)),
		}, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount support.v1.InternalService: %w", err)
	}

	if config.Mailroom.Secret != "" {
		replies := log_receive_reply.New(receive_reply_usecase.New(inbox, mime_reader.Reader{}, noteStore, conversationStore, clock),
			props.Logger)
		letterReplies := log_receive_letter_reply.New(
			receive_letter_reply_usecase.New(inbox, mime_reader.Reader{}, letterStore, clock), props.Logger)
		if err := props.AdminHTTP.Handle("POST "+receive_reply_handler.Path,
			receive_reply_handler.New(replies, letterReplies, config.Mailroom.Secret, config.Mailroom.MaxBytes)); err != nil {
			return fmt.Errorf("failed to mount the mailroom's endpoint: %w", err)
		}
	}

	props.Logger.Info("support built",
		slog.String("schema", config.Database.Schema), slog.Bool("attachments", config.Attachments.Enabled),
		slog.Bool("replies", config.Mailroom.Secret != ""))

	return nil
}

type Config struct {
	Database cppg.Config
	Redis    cpredis.Config

	Retention     time.Duration
	PruneInterval time.Duration

	RateLimiter cpratelimit.Config
	// A day's suggestions and bug reports, per account and per address.
	NoteLimiter cpratelimit.Config
	// A day's files, per account and per address.
	UploadLimiter cpratelimit.Config

	Attachments AttachmentsConfig

	// Where the operator answers notes from. Each note's replies come back to its own address under From.
	Email cpmail.Config

	Mailroom MailroomConfig
}

// The Worker that posts the players' replies. No secret: no reply is taken.
type MailroomConfig struct {
	Secret   string
	MaxBytes int64
}

type AttachmentsConfig struct {
	Enabled bool

	MaxPerNote int
	MaxBytes   int64
	// The most bytes the bucket holds, the files sent and the files that may still come.
	MaxStoredBytes int64
	// How long a file waits for the note that names it, before it is deleted. More than UploadTTL.
	KeepUnsent time.Duration

	UploadTTL time.Duration
	LinkTTL   time.Duration

	Bucket cps3.Config
}

// Off, a note carries no file, and the bucket block is not read.
func (c AttachmentsConfig) rules() notes.AttachmentRules {
	if !c.Enabled {
		return notes.AttachmentRules{}
	}
	return notes.AttachmentRules{MaxPerNote: c.MaxPerNote, MaxBytes: c.MaxBytes}
}

func (c AttachmentsConfig) bucket() cps3.Config {
	if !c.Enabled {
		return cps3.Config{}
	}
	return c.Bucket
}

func (c AttachmentsConfig) lifetimes() s3_attachment_bucket.Lifetimes {
	return s3_attachment_bucket.Lifetimes{Upload: c.UploadTTL, View: c.LinkTTL}
}

const (
	defaultRetention     = 90 * 24 * time.Hour
	defaultPruneInterval = time.Hour
	defaultBurst         = 3

	defaultMaxPerNote     = 10
	defaultMaxBytes       = 50 << 20
	defaultMaxStoredBytes = 9 << 30
	defaultKeepUnsent     = day
	// The page asks for a link right before it puts the file there.
	defaultUploadTTL = 10 * time.Minute
	defaultLinkTTL   = time.Hour

	// A bucket refuses a link signed for longer.
	maxLinkTTL = 7 * 24 * time.Hour
)

const defaultPerSecond = 1.0 / 60

const minSecretLength = 32

const (
	day = 24 * time.Hour

	defaultNotesADay   = 10
	defaultUploadsADay = 100
)

const (
	defaultFrom     = "support@clickplanet.lol"
	defaultFromName = "ClickPlanet"
	// Email Routing's own cap on a mail.
	defaultMailroomMaxBytes = 25 << 20
)

func (c Config) withDefaults() Config {
	if c.Email.Delivery == "" {
		c.Email.Delivery = cpmail.DeliveryLog
	}
	if c.Email.From == "" {
		c.Email.From = defaultFrom
	}
	if c.Email.FromName == "" {
		c.Email.FromName = defaultFromName
	}
	if c.Mailroom.MaxBytes <= 0 {
		c.Mailroom.MaxBytes = defaultMailroomMaxBytes
	}
	if c.Retention <= 0 {
		c.Retention = defaultRetention
	}
	if c.PruneInterval <= 0 {
		c.PruneInterval = defaultPruneInterval
	}
	if c.RateLimiter.PerSecond <= 0 {
		c.RateLimiter.PerSecond = defaultPerSecond
	}
	if c.RateLimiter.Burst <= 0 {
		c.RateLimiter.Burst = defaultBurst
	}
	c.NoteLimiter = daily(c.NoteLimiter, defaultNotesADay)
	c.UploadLimiter = daily(c.UploadLimiter, defaultUploadsADay)
	if c.Attachments.MaxStoredBytes <= 0 {
		c.Attachments.MaxStoredBytes = defaultMaxStoredBytes
	}
	if c.Attachments.KeepUnsent <= 0 {
		c.Attachments.KeepUnsent = defaultKeepUnsent
	}
	if c.Attachments.MaxPerNote <= 0 {
		c.Attachments.MaxPerNote = defaultMaxPerNote
	}
	if c.Attachments.MaxBytes <= 0 {
		c.Attachments.MaxBytes = defaultMaxBytes
	}
	if c.Attachments.UploadTTL <= 0 {
		c.Attachments.UploadTTL = defaultUploadTTL
	}
	if c.Attachments.LinkTTL <= 0 {
		c.Attachments.LinkTTL = defaultLinkTTL
	}
	return c
}

// A burst of a day's allowance, refilled over the day.
func daily(limiter cpratelimit.Config, aDay int) cpratelimit.Config {
	if limiter.Burst <= 0 {
		limiter.Burst = aDay
	}
	if limiter.PerSecond <= 0 {
		limiter.PerSecond = float64(limiter.Burst) / day.Seconds()
	}
	return limiter
}

func (c Config) Validate() error {
	var errs []error
	if err := c.Database.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("support.database: %w", err))
	}
	if err := c.Redis.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("support.redis: %w", err))
	}
	if err := c.withDefaults().Email.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("support.email: %w", err))
	}
	if secret := c.Mailroom.Secret; secret != "" && len(secret) < minSecretLength {
		errs = append(errs, fmt.Errorf("support.mailroom.secret is %d characters, and must be %d at least", len(secret), minSecretLength))
	}
	if !c.Attachments.Enabled {
		return errors.Join(errs...)
	}

	if err := c.Attachments.Bucket.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("support.attachments.bucket: %w", err))
	}
	for name, ttl := range map[string]time.Duration{"uploadTTL": c.Attachments.UploadTTL, "linkTTL": c.Attachments.LinkTTL} {
		if ttl > maxLinkTTL {
			errs = append(errs, fmt.Errorf("support.attachments.%s is %s, and a bucket takes %s at most", name, ttl, maxLinkTTL))
		}
	}
	// A file deleted while its link still works could come back, and take no room.
	if set := c.withDefaults().Attachments; set.KeepUnsent <= set.UploadTTL {
		errs = append(errs, fmt.Errorf("support.attachments.keepUnsent is %s, and must outlast uploadTTL, %s",
			set.KeepUnsent, set.UploadTTL))
	}
	return errors.Join(errs...)
}
