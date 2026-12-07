package ban

import (
	"context"

	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// URLGenerator generates a route's URL (Url::fromRoute($name)->toString()).
type URLGenerator func(ctx context.Context, route string) (string, error)

// Help is BanHooks::help(), hook_help(): the help text of a route (a string of HTML), or nil.
func Help(ctx context.Context, routeName string, url URLGenerator) (any, error) {
	switch routeName {
	case "help.page.ban":
		bans, err := url(ctx, "ban.admin_page")
		if err != nil {
			return nil, err
		}
		output := ""
		output += "<h2>" + t("About", nil).String() + "</h2>"
		output += "<p>" + t(`The Ban module allows administrators to ban visits to their site from individual IP addresses. For more information, see the <a href=":url">online documentation for the Ban module</a>.`, crender.Args{":url": "https://www.drupal.org/documentation/modules/ban"}).String() + "</p>"
		output += "<h2>" + t("Uses", nil).String() + "</h2>"
		output += "<dl>"
		output += "<dt>" + t("Banning IP addresses", nil).String() + "</dt>"
		output += "<dd>" + t(`Administrators can enter IP addresses to ban on the <a href=":bans">IP address bans</a> page.`, crender.Args{":bans": bans}).String() + "</dd>"
		output += "</dl>"
		return output, nil
	case "ban.admin_page":
		return "<p>" + t("IP addresses listed here are banned from your site. Banned addresses are completely forbidden from accessing the site and instead see a brief message explaining the situation.", nil).String() + "</p>", nil
	}
	return nil, nil
}
