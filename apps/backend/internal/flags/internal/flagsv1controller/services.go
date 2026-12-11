package flagsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/add_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/admin_grant_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/appeal_submission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/approve_submission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/backfill_judge_calls_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/close_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/create_flag_upload_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/create_submission_upload_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/delete_rejected_picture_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/get_payable_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/grant_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_credits_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/list_flags_handler"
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
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submit_flag_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/take_back_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/use_credit_handler"
)

type FlagService struct {
	list_flags_handler.ListFlagsHandler
	listen_for_events_handler.ListenForEventsHandler
	create_submission_upload_handler.CreateSubmissionUploadHandler
	submit_flag_handler.SubmitFlagHandler
	list_my_submissions_handler.ListMySubmissionsHandler
	appeal_submission_handler.AppealSubmissionHandler
	set_anthem_handler.SetAnthemHandler
	use_credit_handler.UseCreditHandler
}

var _ flagsv1connect.FlagServiceHandler = FlagService{}

type AdminService struct {
	list_flags_handler.ListFlagsHandler
	create_flag_upload_handler.CreateFlagUploadHandler
	open_flag_handler.OpenFlagHandler
	add_time_handler.AddTimeHandler
	close_flag_handler.CloseFlagHandler
	list_submissions_handler.ListSubmissionsHandler
	approve_submission_handler.ApproveSubmissionHandler
	reject_submission_handler.RejectSubmissionHandler
	reopen_submission_handler.ReopenSubmissionHandler
	delete_rejected_picture_handler.DeleteRejectedPictureHandler
	open_submitted_flag_handler.OpenSubmittedFlagHandler
	rename_flag_handler.RenameFlagHandler
	admin_grant_credit_handler.GrantCreditHandler
	list_credits_handler.ListCreditsHandler
	backfill_judge_calls_handler.BackfillJudgeCallsHandler
}

var _ flagsv1connect.AdminServiceHandler = AdminService{}

type InternalService struct {
	get_payable_handler.GetPayableHandler
	list_unpaid_submissions_handler.ListUnpaidSubmissionsHandler
	grant_credit_handler.GrantCreditHandler
	grant_time_handler.GrantTimeHandler
	take_back_time_handler.TakeBackTimeHandler
}

var _ flagsv1connect.InternalServiceHandler = InternalService{}
