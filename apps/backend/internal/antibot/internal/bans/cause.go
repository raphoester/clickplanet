package bans

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
)

const MaxReasonLength = 500

var ErrInvalidReason = errors.New("the reason is invalid")

func ByOperator(account, client, reason string) (*antibotv1.BanCause, error) {
	cleaned, err := reasonOf(reason)
	if err != nil {
		return nil, err
	}
	return &antibotv1.BanCause{By: &antibotv1.BanCause_Operator{Operator: &antibotv1.OperatorAct{
		OperatorAccountId: account, Client: client, Reason: cleaned,
	}}}, nil
}

func reasonOf(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("%w: not valid UTF-8", ErrInvalidReason)
	}

	var b strings.Builder
	for _, r := range strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", " ").Replace(value) {
		if unicode.IsControl(r) && r != '\n' {
			continue
		}
		b.WriteRune(r)
	}

	cleaned := strings.TrimSpace(b.String())
	if utf8.RuneCountInString(cleaned) > MaxReasonLength {
		return "", fmt.Errorf("%w: longer than %d characters", ErrInvalidReason, MaxReasonLength)
	}
	return cleaned, nil
}
