package site

import (
	"context"
	"fmt"
	"io/fs"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/mail"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// buildMail wires plugin.manager.mail and the user module's mail. The configuration is the
// user module's default configuration (user.mail and user.settings notify, read from the
// Drupal checkout) and system.site from Config.
//
// adapt: Gopal has no mail transport yet. The backend is mail.LogMail: each message is
// logged to the "mail" channel and counts as sent; nothing leaves the server. Setting
// Mail.Backend to another mail.MailInterface sends real email.
func (s *Site) buildMail() error {
	templates, notify, err := s.userMailConfig()
	if err != nil {
		return err
	}
	s.Mail = &mail.MailManager{
		Site: func(context.Context) mail.Site {
			return mail.Site{Mail: s.cfg.SiteMail, Name: s.cfg.SiteName}
		},
		Hooks:     map[string]mail.Hook{},
		Backend:   &mail.LogMail{Logger: s.logger("mail")},
		Logger:    s.logger("mail"),
		Messenger: messenger.Messenger{},
		Renderer:  s.Renderer,
	}
	s.UserMail = &user.Mailer{
		Manager:   s.Mail,
		Templates: templates,
		Notify:    notify,
		Site: func(context.Context) user.SiteConfig {
			return user.SiteConfig{Name: s.cfg.SiteName, Mail: s.cfg.SiteMail}
		},
		URL: func(ctx context.Context, route string, parameters *phparray.Array) (string, error) {
			return s.URLs.GenerateFromRoute(ctx, route, parameters, phparray.Of("absolute", true))
		},
		HashSalt: s.cfg.HashSalt,
		Now:      time.Now,
		Logger:   s.logger("user"),
	}
	s.Mail.Hooks["user"] = s.UserMail.HookMail
	return nil
}

// userMailConfig reads user.mail and user.settings notify from the user module's
// config/install.
func (s *Site) userMailConfig() (map[string]user.MailTemplate, map[string]bool, error) {
	read := func(name string) (*phparray.Array, error) {
		data, err := fs.ReadFile(s.root, user.Path+"/config/install/"+name+".yml")
		if err != nil {
			return nil, err
		}
		v, err := serialization.YAMLDecode(string(data))
		if err != nil {
			return nil, err
		}
		a, ok := v.(*phparray.Array)
		if !ok {
			return nil, fmt.Errorf("site: %s is not a mapping", name)
		}
		return a, nil
	}
	mails, err := read("user.mail")
	if err != nil {
		return nil, nil, err
	}
	templates := map[string]user.MailTemplate{}
	for k, v := range mails.All() {
		if entry, ok := v.(*phparray.Array); ok {
			templates[phparray.ScalarString(k)] = user.MailTemplate{
				Subject: phparray.ScalarString(entry.Value("subject")),
				Body:    phparray.ScalarString(entry.Value("body")),
			}
		}
	}
	settings, err := read("user.settings")
	if err != nil {
		return nil, nil, err
	}
	notify := map[string]bool{}
	if n, ok := settings.Value("notify").(*phparray.Array); ok {
		for k, v := range n.All() {
			notify[phparray.ScalarString(k)] = phparray.ToBool(v)
		}
	}
	return templates, notify, nil
}
