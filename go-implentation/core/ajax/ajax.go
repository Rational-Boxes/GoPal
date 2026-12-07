// Package ajax is Drupal\Core\Ajax: Ajax responses and the commands they carry. Ported so
// far: AjaxResponse and the commands the Form API uses (alert, update_build_id, insert and
// prepend).
package ajax

import (
	"context"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// Command is CommandInterface: render() gives the command's array for the client.
type Command interface {
	Render(ctx context.Context) (*phparray.Array, error)
}

// CommandWithAttachedAssets is CommandWithAttachedAssetsInterface: after Render(), the
// libraries and drupalSettings its content attached (AttachedAssets as
// ['library' => ..., 'drupalSettings' => ...]).
type CommandWithAttachedAssets interface {
	Command
	AttachedAssets() *phparray.Array
}

// Renderer is the renderer service's renderRoot(), which commands with render array content
// use (CommandWithAttachedAssetsTrait::getRenderedContent()).
type Renderer interface {
	RenderRoot(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// Response is AjaxResponse: a JSON response carrying a list of commands and the attachments
// they need.
type Response struct {
	commands    *phparray.Array
	attachments *phparray.Array
	status      int
}

// NewResponse is new AjaxResponse(NULL, $status). A status of 0 is 200.
func NewResponse(status int) *Response {
	if status == 0 {
		status = http.StatusOK
	}
	return &Response{commands: phparray.New(), attachments: phparray.New(), status: status}
}

// AddCommand is addCommand(): the command is rendered now and appended, or put first when
// prepend is true. Its attached assets are merged into the response's attachments.
func (r *Response) AddCommand(ctx context.Context, command Command, prepend bool) error {
	rendered, err := command.Render(ctx)
	if err != nil {
		return err
	}
	if prepend {
		list := phparray.List(rendered)
		for _, c := range r.commands.Values() {
			list.Append(c)
		}
		r.commands = list
	} else {
		r.commands.Append(rendered)
	}
	if c, ok := command.(CommandWithAttachedAssets); ok {
		assets := c.AttachedAssets()
		attachments := phparray.Of(
			"library", valueOr(assets, "library"),
			"drupalSettings", valueOr(assets, "drupalSettings"),
		)
		r.attachments = render.MergeAttachments(r.attachments, attachments)
	}
	return nil
}

func valueOr(a *phparray.Array, key string) any {
	if a != nil {
		if v, ok := a.Value(key).(*phparray.Array); ok {
			return v
		}
	}
	return phparray.New()
}

// MergeWith is mergeWith(): other's commands are appended and its attachments merged.
func (r *Response) MergeWith(other *Response) *Response {
	for _, c := range other.commands.Values() {
		r.commands.Append(c)
	}
	r.attachments = render.MergeAttachments(r.attachments, other.attachments)
	return r
}

// Commands is getCommands(): the rendered commands, in order.
func (r *Response) Commands() *phparray.Array { return r.commands }

// Attachments is getAttachments().
func (r *Response) Attachments() *phparray.Array { return r.attachments }

// SetAttachments is setAttachments().
func (r *Response) SetAttachments(a *phparray.Array) { r.attachments = a }

// StatusCode is getStatusCode().
func (r *Response) StatusCode() int { return r.status }

// SetStatusCode is setStatusCode().
func (r *Response) SetStatusCode(status int) { r.status = status }

// AlertCommand is AlertCommand: an alert() box.
type AlertCommand struct{ Text any }

// NewAlertCommand is new AlertCommand($text).
func NewAlertCommand(text any) *AlertCommand { return &AlertCommand{Text: text} }

// Render is render().
func (c *AlertCommand) Render(ctx context.Context) (*phparray.Array, error) {
	return phparray.Of("command", "alert", "text", c.Text), nil
}

// UpdateBuildIDCommand is UpdateBuildIdCommand: the client replaces the form build ID old
// with new.
type UpdateBuildIDCommand struct{ Old, New any }

// NewUpdateBuildIDCommand is new UpdateBuildIdCommand($old, $new).
func NewUpdateBuildIDCommand(old, new any) *UpdateBuildIDCommand {
	return &UpdateBuildIDCommand{Old: old, New: new}
}

// Render is render().
func (c *UpdateBuildIDCommand) Render(ctx context.Context) (*phparray.Array, error) {
	return phparray.Of("command", "update_build_id", "old", c.Old, "new", c.New), nil
}

// InsertCommand is InsertCommand: content inserted at selector by jQuery's method (nil:
// the client's default). Selector and Settings nil are PHP's NULL. Content is a string or a
// render array, which Renderer renders.
type InsertCommand struct {
	Selector any
	Content  any
	Settings *phparray.Array
	// Renderer renders render array content; PHP takes it from the container.
	Renderer Renderer
	method   any
	assets   *phparray.Array
}

// NewInsertCommand is new InsertCommand($selector, $content, $settings).
func NewInsertCommand(selector, content any, settings *phparray.Array, r Renderer) *InsertCommand {
	return &InsertCommand{Selector: selector, Content: content, Settings: settings, Renderer: r}
}

// NewPrependCommand is new PrependCommand($selector, $content, $settings).
func NewPrependCommand(selector, content any, settings *phparray.Array, r Renderer) *InsertCommand {
	c := NewInsertCommand(selector, content, settings, r)
	c.method = "prepend"
	return c
}

// Render is render().
func (c *InsertCommand) Render(ctx context.Context) (*phparray.Array, error) {
	data, err := c.renderedContent(ctx)
	if err != nil {
		return nil, err
	}
	var settings any
	if c.Settings != nil {
		settings = c.Settings
	}
	return phparray.Of(
		"command", "insert",
		"method", c.method,
		"selector", c.Selector,
		"data", data,
		"settings", settings,
	), nil
}

// AttachedAssets is getAttachedAssets().
func (c *InsertCommand) AttachedAssets() *phparray.Array { return c.assets }

// renderedContent is CommandWithAttachedAssetsTrait::getRenderedContent(). Rendered
// markup is kept as its string, which is what the JSON response carries.
func (c *InsertCommand) renderedContent(ctx context.Context) (any, error) {
	c.assets = phparray.Of("library", phparray.New(), "drupalSettings", phparray.New())
	content, ok := c.Content.(*phparray.Array)
	if !ok {
		return c.Content, nil
	}
	if content.Len() == 0 {
		return "", nil
	}
	html, err := c.Renderer.RenderRoot(ctx, content)
	if err != nil {
		return nil, err
	}
	if attached, ok := content.Value("#attached").(*phparray.Array); ok {
		if l, ok := attached.Value("library").(*phparray.Array); ok {
			c.assets.Set("library", l)
		}
		if s, ok := attached.Value("drupalSettings").(*phparray.Array); ok {
			c.assets.Set("drupalSettings", s)
		}
	}
	if html == nil {
		return "", nil
	}
	return html.String(), nil
}
