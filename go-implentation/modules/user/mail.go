package user

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/mail"
)

// MailTemplate is a user.mail entry: the subject and body of a user module email, with
// tokens.
type MailTemplate struct {
	Subject, Body string
}

// SiteConfig is the part of system.site the user module's mail uses.
type SiteConfig struct {
	// Name is system.site name; Mail system.site mail; MailNotification system.site
	// mail_notification.
	Name, Mail, MailNotification string
}

// Mailer is the user module's mail: _user_mail_notify(), UserHooks::mail() (hook_mail)
// and OneTimeAuthentication's URLs and tokens.
type Mailer struct {
	// Manager is plugin.manager.mail.
	Manager *mail.MailManager
	// Templates are the user.mail configuration, by key; Notify is user.settings notify.
	Templates map[string]MailTemplate
	Notify    map[string]bool
	// Site returns system.site.
	Site func(ctx context.Context) SiteConfig
	// URL is Url::fromRoute($name, $parameters, ['absolute' => TRUE])->toString().
	URL func(ctx context.Context, route string, parameters *phparray.Array) (string, error)
	// HashSalt is Settings::getHashSalt().
	HashSalt string
	// Now is the time service's current time.
	Now func() time.Time
	// Logger is the "user" logger channel.
	Logger logger.Logger
}

// NotifyAccount is _user_mail_notify($op, $account): the result of sending the operation's
// email to the account (nil when no email was sent).
func (m *Mailer) NotifyAccount(ctx context.Context, op string, account *Account) (*bool, error) {
	if !m.Notify[op] {
		return nil, nil
	}
	params := map[string]any{"account": account}
	// Get the custom site notification email to use as the from email address if it has
	// been set.
	site := m.Site(ctx)
	siteMail := site.MailNotification
	// If the custom site notification email has not been set, we use the site default
	// for this.
	if siteMail == "" {
		siteMail = site.Mail
	}
	var message *mail.Message
	if account.Mail != "" {
		var err error
		// adapt: the account's preferred language is the site's, English.
		if message, err = m.Manager.Mail(ctx, "user", op, account.Mail, "en", params, siteMail, true); err != nil {
			return nil, err
		}
	} else if m.Logger != nil {
		m.Logger.Log(ctx, logger.Info, `The User module could not send an email for the operation "%op" because the user account %account does not have an email address.`,
			phparray.Of("%op", op, "%account", account.DisplayName()))
	}
	if op == "register_pending_approval" {
		// If a user registered requiring admin approval, notify the admin, too. We use the
		// site default language for this.
		if _, err := m.Manager.Mail(ctx, "user", "register_pending_approval_admin", siteMail, "en", params, "", true); err != nil {
			return nil, err
		}
	}
	if message == nil {
		return nil, nil
	}
	return message.Result, nil
}

// HookMail is UserHooks::mail(), the user module's hook_mail(): the subject and body of
// the user.mail template key with its tokens replaced.
func (m *Mailer) HookMail(ctx context.Context, key string, message *mail.Message, params map[string]any) error {
	account, _ := params["account"].(*Account)
	template := m.Templates[key]
	subject, err := m.replaceTokens(ctx, template.Subject, account, true)
	if err != nil {
		return err
	}
	body, err := m.replaceTokens(ctx, template.Body, account, false)
	if err != nil {
		return err
	}
	message.Subject += mail.PlainText(subject)
	message.Body = append(message.Body, body)
	return nil
}

// tokenPattern is Token::scan()'s pattern: [type:name], the name possibly with colons.
var tokenPattern = regexp.MustCompile(`\[([^\s\[\]:]+):([^\[\]]+)\]`)

// replaceTokens is $token_service->replace() (html) or replacePlain() of text for the
// account, with 'clear' => TRUE (tokens without a value are removed).
//
// adapt: the token service is not ported. These are the user and site tokens the user.mail
// templates use (UserTokensHooks, SystemTokensHooks, OneTimeAuthentication::tokens()).
func (m *Mailer) replaceTokens(ctx context.Context, text string, account *Account, html bool) (string, error) {
	var firstErr error
	out := tokenPattern.ReplaceAllStringFunc(text, func(token string) string {
		parts := tokenPattern.FindStringSubmatch(token)
		value, err := m.tokenValue(ctx, parts[1], parts[2], account)
		if err != nil && firstErr == nil {
			firstErr = err
		}
		if html {
			value = utility.Escape(value)
		}
		return value
	})
	return out, firstErr
}

// tokenValue is the value of the token type:name ("" for a token without one).
func (m *Mailer) tokenValue(ctx context.Context, typ, name string, account *Account) (string, error) {
	absolute := func(route string, parameters *phparray.Array) (string, error) { return m.URL(ctx, route, parameters) }
	switch typ {
	case "site":
		site := m.Site(ctx)
		switch name {
		case "name":
			return site.Name, nil
		case "mail":
			return site.Mail, nil
		case "url":
			return absolute("<front>", nil)
		case "url-brief":
			u, err := absolute("<front>", nil)
			u = strings.TrimPrefix(strings.TrimPrefix(u, "http://"), "https://")
			return strings.TrimSuffix(u, "/"), err
		case "login-url":
			return absolute("user.page", nil)
		}
	case "user":
		if account == nil {
			return "", nil
		}
		switch name {
		case "uid":
			return strconv.FormatInt(account.UID, 10), nil
		case "display-name":
			return account.DisplayName(), nil
		case "name", "account-name":
			return account.Name, nil
		case "mail":
			return account.Mail, nil
		case "url":
			return absolute("entity.user.canonical", phparray.Of("user", account.UID))
		case "edit-url":
			return absolute("entity.user.edit_form", phparray.Of("user", account.UID))
		case "one-time-login-url":
			return m.OneTimeLoginURL(ctx, account, false)
		case "cancel-url":
			return m.CancelConfirmURL(ctx, account)
		}
	}
	return "", nil
}

// GenerateHmac is OneTimeAuthentication::generateHmac().
func (m *Mailer) GenerateHmac(account *Account, timestamp int64) string {
	data := strconv.FormatInt(timestamp, 10)
	data += ":" + strconv.FormatInt(account.Login, 10)
	data += ":" + strconv.FormatInt(account.UID, 10)
	data += ":" + account.Mail
	return utility.HmacBase64(data, m.HashSalt+account.Pass)
}

// OneTimeLoginURL is OneTimeAuthentication::generateOneTimeLoginUrl()->toString(): the
// absolute user.reset (or, immediate, user.reset.login) URL.
func (m *Mailer) OneTimeLoginURL(ctx context.Context, account *Account, immediate bool) (string, error) {
	timestamp := m.Now().Unix()
	route := "user.reset"
	if immediate {
		route = "user.reset.login"
	}
	return m.URL(ctx, route, phparray.Of(
		"uid", account.UID,
		"timestamp", timestamp,
		"hash", m.GenerateHmac(account, timestamp),
	))
}

// CancelConfirmURL is OneTimeAuthentication::generateCancelConfirmUrl()->toString().
func (m *Mailer) CancelConfirmURL(ctx context.Context, account *Account) (string, error) {
	timestamp := m.Now().Unix()
	return m.URL(ctx, "user.cancel_confirm", phparray.Of(
		"user", account.UID,
		"timestamp", timestamp,
		"hashed_pass", m.GenerateHmac(account, timestamp),
	))
}
