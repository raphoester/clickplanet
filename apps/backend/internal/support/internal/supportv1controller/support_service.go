package supportv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1/supportv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/answer_note_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/close_letter_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/close_note_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/create_upload_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/decide_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_attachment_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/internal_decide_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_letters_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_notes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/list_reports_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/report_bug_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/report_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/suggest_feature_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/write_letter_handler"
)

type SupportService struct {
	suggest_feature_handler.SuggestFeatureHandler
	report_bug_handler.ReportBugHandler
	report_player_handler.ReportPlayerHandler
	get_attachment_rules_handler.GetAttachmentRulesHandler
	create_upload_handler.CreateUploadHandler
}

var _ supportv1connect.SupportServiceHandler = SupportService{}

type AdminService struct {
	list_notes_handler.ListNotesHandler
	list_reports_handler.ListReportsHandler
	decide_report_handler.DecideReportHandler
	answer_note_handler.AnswerNoteHandler
	close_note_handler.CloseNoteHandler
	write_letter_handler.WriteLetterHandler
	list_letters_handler.ListLettersHandler
	close_letter_handler.CloseLetterHandler
}

var _ supportv1connect.AdminServiceHandler = AdminService{}

type InternalService struct {
	internal_decide_report_handler.DecideReportHandler
}

var _ supportv1connect.InternalServiceHandler = InternalService{}
