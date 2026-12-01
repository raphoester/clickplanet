package promov1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1/promov1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/mail_clicked_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/resume_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/set_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/stop_emails_handler"
)

type EmailService struct {
	get_emails_handler.GetEmailsHandler
	set_emails_handler.SetEmailsHandler
	stop_emails_handler.StopEmailsHandler
	resume_emails_handler.ResumeEmailsHandler
	mail_clicked_handler.MailClickedHandler
}

var _ promov1connect.EmailServiceHandler = EmailService{}
