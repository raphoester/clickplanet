package promov1controller_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/send_test_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/write_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_due_mails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/mail_clicked_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/preview_mail_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/save_scenario_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/send_test_mail_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/usecases/save_scenario_usecase"
)

type writer struct{ err error }

func (w writer) Write(context.Context, write_mail_usecase.In) (write_mail_usecase.Written, error) {
	return write_mail_usecase.Written{}, w.err
}

type tester struct{ err error }

func (u tester) Execute(context.Context, send_test_mail_usecase.In) (send_test_mail_usecase.Out, error) {
	return send_test_mail_usecase.Out{}, u.err
}

type saver struct{ err error }

func (u saver) Execute(context.Context, save_scenario_usecase.In) (save_scenario_usecase.Out, error) {
	return save_scenario_usecase.Out{}, u.err
}

type due struct{ asked time.Duration }

func (u *due) Execute(_ context.Context, within time.Duration) ([]rounds.Due, error) {
	u.asked = within
	return nil, nil
}

type clicks struct{ asked []mailings.MailID }

func (u *clicks) Execute(_ context.Context, id mailings.MailID) error {
	u.asked = append(u.asked, id)
	return nil
}

func codeOf(err error) connect.Code {
	return connect.CodeOf(err)
}

func TestAPreviewAndATestMailAnswerWhyTheyWereRefused(t *testing.T) {
	one := &promov1.PreviewMailRequest{
		Scenario: "flag-waiting", Step: 1, Version: promov1.MailVersionKind_MAIL_VERSION_KIND_ONE,
	}
	for err, code := range map[error]connect.Code{
		scenarios.ErrUnknownScenario:        connect.CodeNotFound,
		scenarios.ErrUnknownStep:            connect.CodeNotFound,
		write_mail_usecase.ErrNotInAudience: connect.CodeFailedPrecondition,
	} {
		_, refused := preview_mail_handler.New(writer{err: err}).PreviewMail(t.Context(), connect.NewRequest(one))
		assert.Equal(t, code, codeOf(refused), err.Error())
	}
	_, refused := preview_mail_handler.New(writer{}).PreviewMail(t.Context(),
		connect.NewRequest(&promov1.PreviewMailRequest{Scenario: "flag-waiting", Step: 1}))
	assert.Equal(t, connect.CodeInvalidArgument, codeOf(refused), "no version")
	_, refused = preview_mail_handler.New(writer{}).PreviewMail(t.Context(), connect.NewRequest(
		&promov1.PreviewMailRequest{Scenario: "flag-waiting", Step: 1, Version: one.GetVersion(), AccountId: "ada"}))
	assert.Equal(t, connect.CodeInvalidArgument, codeOf(refused), "no account id")

	test := &promov1.SendTestMailRequest{Scenario: "flag-waiting", Step: 1, Version: one.GetVersion()}
	for err, code := range map[error]connect.Code{
		send_test_mail_usecase.ErrNoOperator: connect.CodeFailedPrecondition,
		send_test_mail_usecase.ErrNoAddress:  connect.CodeFailedPrecondition,
		scenarios.ErrUnknownStep:             connect.CodeNotFound,
	} {
		_, refused := send_test_mail_handler.New(tester{err: err}).SendTestMail(t.Context(), connect.NewRequest(test))
		assert.Equal(t, code, codeOf(refused), err.Error())
	}
}

func TestASaveTheRulesRefuseIsAnInvalidArgument(t *testing.T) {
	_, refused := save_scenario_handler.New(saver{err: scenarios.ErrInvalidScenario}).SaveScenario(t.Context(),
		connect.NewRequest(&promov1.SaveScenarioRequest{}))
	assert.Equal(t, connect.CodeInvalidArgument, codeOf(refused))
}

func TestTheMailsDueAreReadWithinAWindowOfAMonthAtMost(t *testing.T) {
	read := &due{}
	handler := list_due_mails_handler.New(read)
	for _, within := range []time.Duration{0, -time.Hour, 31 * 24 * time.Hour} {
		_, refused := handler.ListDueMails(t.Context(),
			connect.NewRequest(&promov1.ListDueMailsRequest{Within: durationpb.New(within)}))
		assert.Equal(t, connect.CodeInvalidArgument, codeOf(refused), within.String())
	}
	_, err := handler.ListDueMails(t.Context(),
		connect.NewRequest(&promov1.ListDueMailsRequest{Within: durationpb.New(24 * time.Hour)}))
	require.NoError(t, err)
	assert.Equal(t, 24*time.Hour, read.asked)
}

func TestAClickNamesAMailByItsID(t *testing.T) {
	kept := &clicks{}
	handler := mail_clicked_handler.New(kept)

	_, refused := handler.MailClicked(t.Context(), connect.NewRequest(&promov1.MailClickedRequest{MailId: "m"}))
	assert.Equal(t, connect.CodeInvalidArgument, codeOf(refused))
	_, err := handler.MailClicked(t.Context(),
		connect.NewRequest(&promov1.MailClickedRequest{MailId: "3a000000-0000-0000-0000-000000000001"}))
	require.NoError(t, err)
	assert.Equal(t, []mailings.MailID{{0: 0x3a, 15: 1}}, kept.asked)
}
