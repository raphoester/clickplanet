package notes

import (
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

// The operator's answer to a note, as it is mailed: the answer, then the note quoted under the day it was sent.
type Letter struct {
	Note    NoteID
	To      cpmail.Address
	Subject string
	Answer  string
	// "On 11 October 2026, you wrote:"
	Attribution string
	Quoted      string
	// The earlier mails about the note, oldest first: the player's client keeps them in one thread.
	Thread []cpmail.MessageID
}

var subjects = map[Kind]string{
	KindSuggestion: "Re: your idea",
	KindBug:        "Re: your bug report",
}

// A note with no address cannot be answered, nor take a reply.
func (n Note) AddressError() error {
	if n.replyAddress == "" {
		return ErrNoReplyAddress
	}
	return nil
}

// The answer, then the note quoted.
func (n Note) Answer(text string, thread []cpmail.MessageID) (Letter, error) {
	if err := n.AddressError(); err != nil {
		return Letter{}, err
	}
	answer, err := AnswerTextOf(text)
	if err != nil {
		return Letter{}, err
	}

	return Letter{
		Note: n.id, To: n.replyAddress, Subject: subjects[n.kind], Answer: answer,
		Attribution: fmt.Sprintf("On %s, you wrote:", n.at.UTC().Format("2 January 2006")), Quoted: n.text,
		Thread: thread,
	}, nil
}
