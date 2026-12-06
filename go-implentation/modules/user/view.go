package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Callables are UserThemeHooks's initial preprocess callbacks by their PHP names. Ported so
// far: user.
func Callables() map[string]theme.PreprocessFunc {
	return map[string]theme.PreprocessFunc{
		`Drupal\user\Hook\UserThemeHooks:preprocessUser`: preprocessUser,
	}
}

// preprocessUser is UserThemeHooks::preprocessUser().
func preprocessUser(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	elements, _ := variables.Value("elements").(*phparray.Array)
	if elements == nil {
		return nil
	}
	variables.Set("user", elements.Value("#user"))
	children, err := render.Children(elements, false)
	if err != nil {
		return err
	}
	content, _ := variables.Value("content").(*phparray.Array)
	for _, key := range children {
		if content == nil {
			content = phparray.New()
			variables.Set("content", content)
		}
		content.Set(key, elements.Value(key))
	}
	return nil
}

// View is the user entity's full view (EntityViewBuilder with the default display, whose only
// component is member_for, added by UserHooks::userView()). now is the request time.
func View(account *Account, now int64) *phparray.Array {
	build := phparray.Of(
		"#theme", "user",
		"#user", account,
		"#view_mode", "full",
		"#cache", phparray.Of("tags", phparray.List("user:"+itoa(account.UID)), "contexts", phparray.New(), "max-age", int64(-1)),
	)
	if account.IsAuthenticated() {
		build.Set("member_for", phparray.Of(
			"#type", "item",
			"#markup", `<h4 class="label">`+crender.NewFormattableMarkup("Member for", nil).String()+`</h4> `+datetime.FormatDiff(account.Created, now),
		))
	}
	return build
}

func itoa(n int64) string { return phparray.ScalarString(n) }
