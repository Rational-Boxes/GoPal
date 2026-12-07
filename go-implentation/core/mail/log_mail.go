package mail

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
)

// LogMail is a mail backend that sends nothing: it logs each message to the "mail" logger
// channel and reports it as sent. It is Gopal's (adapt: Drupal has no such plugin; its
// test_mail_collector keeps messages in state instead).
type LogMail struct {
	Logger logger.Logger
	// Sent, when not nil, receives each message (for tests).
	Sent func(message *Message)
}

var _ MailInterface = (*LogMail)(nil)

// Format is format(): the body parts joined by blank lines, as PhpMail::format() does.
//
// adapt: MailFormatHelper::htmlToText() and wrapMail() are not ported; the parts are joined
// as they are.
func (l *LogMail) Format(_ context.Context, message *Message) (*Message, error) {
	parts := make([]string, 0, len(message.Body))
	for _, p := range message.Body {
		if s, ok := p.(interface{ String() string }); ok {
			parts = append(parts, s.String())
		} else {
			parts = append(parts, phparray.ScalarString(p))
		}
	}
	message.Body = []any{strings.Join(parts, "\n\n")}
	return message, nil
}

// Mail is mail(): the message is logged, not sent.
func (l *LogMail) Mail(ctx context.Context, message *Message) (bool, error) {
	if l.Logger != nil {
		body := ""
		if len(message.Body) > 0 {
			body = phparray.ScalarString(message.Body[0])
			if s, ok := message.Body[0].(interface{ String() string }); ok {
				body = s.String()
			}
		}
		l.Logger.Log(ctx, logger.Info, "Email %id to %to not sent (no mail transport configured): %subject\n@body",
			phparray.Of("%id", message.ID, "%to", message.To, "%subject", message.Subject, "@body", body))
	}
	if l.Sent != nil {
		l.Sent(message)
	}
	return true, nil
}
