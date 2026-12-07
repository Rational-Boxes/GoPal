// Package mail is the part of Drupal\Core\Mail (Drupal 11.4.14) that sending a module's
// email needs: MailManager::mail() builds the message, lets the module's hook_mail() and the
// hook_mail_alter() implementations fill it in, has the mail backend format it and send it,
// and reports a failure as Drupal does (a "mail" log entry and the "Unable to send email"
// error message).
//
// adapt: Drupal's MailManager is a plugin manager whose backend (php_mail, symfony_mailer,
// test_mail_collector) is chosen by system.mail interface per module and key. Gopal has one
// Backend per site, behind the MailInterface below; the only backend so far is LogMail,
// which logs the message instead of sending it. A real transport (SMTP, sendmail) is a new
// MailInterface implementation. Relative URLs in Markup body parts are not made absolute
// (Html::transformRootRelativeUrlsToAbsolute()): user mails build absolute URLs.
package mail

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// Header is a mail header; Message.Headers keeps them in the order PHP's array has them.
type Header struct{ Name, Value string }

// Message is the $message array of MailManager::doMail().
type Message struct {
	ID, Module, Key string
	To, From        string
	// ReplyTo is 'reply-to' ("" is NULL).
	ReplyTo  string
	Langcode string
	Params   map[string]any
	// Send is 'send': a hook_mail_alter() implementation may cancel sending.
	Send    bool
	Subject string
	// Body are the body parts: strings or render.Markup.
	Body    []any
	Headers []Header
	// Result is 'result': nil when the message was not sent, else whether sending
	// succeeded.
	Result *bool
}

// Header is the value of the header name ("" when there is none).
func (m *Message) Header(name string) string {
	for _, h := range m.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}
	return ""
}

// SetHeader sets the header name, in place when the message has it.
func (m *Message) SetHeader(name, value string) {
	for i, h := range m.Headers {
		if h.Name == name {
			m.Headers[i].Value = value
			return
		}
	}
	m.Headers = append(m.Headers, Header{name, value})
}

// MailInterface is Drupal\Core\Mail\MailInterface: the backend that formats and sends a
// message.
type MailInterface interface {
	// Format is format(): the message with its body formatted.
	Format(ctx context.Context, message *Message) (*Message, error)
	// Mail is mail(): whether the message was accepted for delivery.
	Mail(ctx context.Context, message *Message) (bool, error)
}

// Hook is a module's hook_mail($key, &$message, $params) implementation.
type Hook func(ctx context.Context, key string, message *Message, params map[string]any) error

// AlterHook is a hook_mail_alter(&$message) implementation.
type AlterHook func(ctx context.Context, message *Message) error

// Site is the system.site configuration the manager reads.
type Site struct {
	// Mail is system.site mail; Name is system.site name.
	Mail, Name string
}

// MailManager is Drupal\Core\Mail\MailManager (plugin.manager.mail).
type MailManager struct {
	// Site returns system.site.
	Site func(ctx context.Context) Site
	// Hooks are the modules' hook_mail() implementations, by module name; Alters are the
	// hook_mail_alter() implementations in module order.
	Hooks  map[string]Hook
	Alters []AlterHook
	// Backend is the mail backend (the plugin system.mail interface names).
	Backend MailInterface
	// Logger is the "mail" logger channel.
	Logger    logger.Logger
	Messenger messenger.Messenger
	// Renderer is the renderer mail() runs doMail() in a render context of its own with;
	// nil runs it directly.
	Renderer RenderContextExecutor
	// DoMailFunc replaces doMail() when it is not nil (TestMailManager overrides doMail()).
	DoMailFunc func(ctx context.Context, module, key, to, langcode string, params map[string]any, reply string, send bool) (*Message, error)
}

// RenderContextExecutor is the part of RendererInterface mail() uses.
type RenderContextExecutor interface {
	ExecuteInRenderContext(ctx context.Context, rc *render.RenderContext, fn func(ctx context.Context) error) error
}

// Mail is mail(): composes and optionally sends an email message.
//
// Mailing can invoke rendering (e.g., generating URLs, replacing tokens), but emails are not
// HTTP responses: they're not cached, they don't have attachments. Therefore we perform
// mailing inside its own render context, to ensure it doesn't leak into the render context
// for the HTTP response to the current request.
func (m *MailManager) Mail(ctx context.Context, module, key, to, langcode string, params map[string]any, reply string, send bool) (*Message, error) {
	doMail := m.DoMail
	if m.DoMailFunc != nil {
		doMail = m.DoMailFunc
	}
	if m.Renderer == nil {
		return doMail(ctx, module, key, to, langcode, params, reply, send)
	}
	var message *Message
	err := m.Renderer.ExecuteInRenderContext(ctx, render.NewRenderContext(), func(ctx context.Context) error {
		var err error
		message, err = doMail(ctx, module, key, to, langcode, params, reply, send)
		return err
	})
	return message, err
}

// DoMail is doMail().
func (m *MailManager) DoMail(ctx context.Context, module, key, to, langcode string, params map[string]any, reply string, send bool) (*Message, error) {
	site := m.Site(ctx)
	// adapt: ini_get('sendmail_from') has no counterpart; an empty system.site mail stays
	// empty.
	siteMail := site.Mail

	// Bundle up the variables into a structured array for altering.
	message := &Message{
		ID:       module + "_" + key,
		Module:   module,
		Key:      key,
		To:       to,
		From:     siteMail,
		ReplyTo:  reply,
		Langcode: langcode,
		Params:   params,
		Send:     true,
	}

	// Build the default headers.
	message.Headers = []Header{
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8; format=flowed; delsp=yes"},
		{"Content-Transfer-Encoding", "8Bit"},
		{"X-Mailer", "Drupal"},
	}
	// To prevent email from looking like spam, the addresses in the Sender and Return-Path
	// headers should have a domain authorized to use the originating SMTP server.
	from := siteMail
	// Make sure the site-name is a RFC-2822 compliant 'display-name'.
	if siteMail != "" {
		from = mailbox(siteMail, site.Name)
	}
	message.SetHeader("From", from)
	message.SetHeader("Sender", siteMail)
	message.SetHeader("Return-Path", siteMail)
	if reply != "" {
		message.SetHeader("Reply-to", reply)
	}

	// Build the email (get subject and body, allow additional headers) by invoking
	// hook_mail() on this module.
	if hook := m.Hooks[module]; hook != nil {
		if err := hook(ctx, key, message, params); err != nil {
			return nil, err
		}
	}

	// Invoke hook_mail_alter() to allow all modules to alter the resulting email.
	for _, alter := range m.Alters {
		if err := alter(ctx, message); err != nil {
			return nil, err
		}
	}

	// Format the message body.
	message, err := m.Backend.Format(ctx, message)
	if err != nil {
		return nil, err
	}

	// Optionally send email.
	if !send {
		return message, nil
	}
	// The original caller requested sending. Sending was canceled by one or more
	// hook_mail_alter() implementations. We set 'result' to NULL, because FALSE indicates
	// an error in sending.
	if !message.Send {
		message.Result = nil
		return message, nil
	}
	// Ensure that subject is plain text. By default translated and formatted strings are
	// prepared for the HTML context and email subjects are plain strings.
	if message.Subject != "" {
		message.Subject = PlainText(message.Subject)
	}
	result, err := m.Backend.Mail(ctx, message)
	if err != nil {
		return nil, err
	}
	message.Result = &result
	// Log errors.
	if !result {
		replyTo := any(message.ReplyTo)
		if message.ReplyTo == "" {
			replyTo = crender.NewFormattableMarkup("not set", nil)
		}
		if m.Logger != nil {
			m.Logger.Log(ctx, logger.Error, "Error sending email (from %from to %to with reply-to %reply).",
				phparray.Of("%from", message.From, "%to", message.To, "%reply", replyTo))
		}
		var errorMessage any = crender.NewFormattableMarkup("Unable to send email. Contact the site administrator if the problem persists.", nil)
		if v, ok := params["_error_message"]; ok {
			errorMessage = v
		}
		if errorMessage != nil && errorMessage != "" {
			m.Messenger.AddMessage(ctx, errorMessage, messenger.TypeError)
		}
	}
	return message, nil
}

// mailbox is Symfony's MailboxHeader('From', new Address($mail, $name))->getBodyAsString()
// for an ASCII name: the address alone without a name, else the name (quoted when it holds
// characters that are special in a display name) and the address in angle brackets.
//
// adapt: names with non-ASCII characters are not RFC 2047 encoded.
func mailbox(address, name string) string {
	if name == "" {
		return address
	}
	if strings.ContainsAny(name, "()<>[]:;@\\,.\"") {
		name = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(name) + `"`
	}
	return name + " <" + address + ">"
}

// PlainText is PlainTextOutput::renderFromHtml(): the HTML's text, with its entities
// decoded and its tags stripped.
func PlainText(html string) string {
	return utility.DecodeEntities(utility.StripTags(html))
}
