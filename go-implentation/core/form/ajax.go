package form

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ajax"
)

// AjaxFormRequest is FormBuilderInterface::AJAX_FORM_REQUEST: the query argument of Ajax
// form submissions.
const AjaxFormRequest = "ajax_form"

// HTMXRequest is FormBuilderInterface::HTMX_REQUEST: the header of HTMX requests.
const HTMXRequest = "HX-Request"

// Response is a response a form or an Ajax callback produced (Symfony's Response, as far
// as the Form API uses it).
type Response interface {
	StatusCode() int
	SetStatusCode(status int)
}

// HTTPException is Symfony's HttpException: an error answered with an HTTP status.
type HTTPException struct {
	Status   int
	Message  string
	Previous error
}

func (e *HTTPException) Error() string {
	if e.Message == "" {
		return http.StatusText(e.Status)
	}
	return e.Message
}

// StatusCode is getStatusCode().
func (e *HTTPException) StatusCode() int { return e.Status }

// Unwrap is getPrevious().
func (e *HTTPException) Unwrap() error { return e.Previous }

// AjaxException is FormAjaxException: thrown by BuildForm() for an Ajax submission, with
// the processed form and its state, so that the Ajax subscriber can build the response.
type AjaxException struct {
	Form  *phparray.Array
	State *State
}

func (e *AjaxException) Error() string { return "form: Ajax form submission" }

// BrokenPostRequestException is Exception\BrokenPostRequestException, a
// BadRequestHttpException: an Ajax POST whose data did not arrive, most likely because it
// exceeded the upload limit.
type BrokenPostRequestException struct {
	// Size is the maximum upload size, in bytes.
	Size int64
}

func (e *BrokenPostRequestException) Error() string {
	return fmt.Sprintf("form: broken POST request (maximum upload size %d bytes)", e.Size)
}

// StatusCode is 400 Bad Request.
func (e *BrokenPostRequestException) StatusCode() int { return http.StatusBadRequest }

// AjaxCallback is an #ajax callback: it returns a render array to replace the wrapper with,
// or an *ajax.Response (any Response).
type AjaxCallback func(ctx context.Context, form *phparray.Array, state *State, request *http.Request) (any, error)

// MainContentRenderer is MainContentRendererInterface for the Ajax renderer: the response
// for a render array.
type MainContentRenderer interface {
	RenderResponse(ctx context.Context, mainContent *phparray.Array, request *http.Request, routeMatch any) (*ajax.Response, error)
}

// AjaxResponseBuilderInterface is FormAjaxResponseBuilderInterface.
type AjaxResponseBuilderInterface interface {
	BuildResponse(ctx context.Context, request *http.Request, form *phparray.Array, state *State, commands []ajax.Command) (Response, error)
}

// AjaxResponseBuilder is FormAjaxResponseBuilder.
type AjaxResponseBuilder struct {
	Renderer   MainContentRenderer
	RouteMatch any
	// Callbacks resolves callbacks named by strings (CallableResolver).
	Callbacks map[string]any
}

var _ AjaxResponseBuilderInterface = (*AjaxResponseBuilder)(nil)

var errNotCallable = errors.New("form: not callable")

// BuildResponse is buildResponse().
func (b *AjaxResponseBuilder) BuildResponse(ctx context.Context, request *http.Request, form *phparray.Array, state *State, commands []ajax.Command) (Response, error) {
	if isset(form, "#build_id_old") && !phparray.Identical(form.Value("#build_id_old"), form.Value("#build_id")) {
		commands = append(commands, ajax.NewUpdateBuildIDCommand(form.Value("#build_id_old"), form.Value("#build_id")))
	}
	var callback any
	if te := state.TriggeringElement(); te != nil && te.Len() > 0 {
		if a, ok := te.Value("#ajax").(*phparray.Array); ok && isset(a, "callback") {
			callback = a.Value("callback")
		}
	}
	if isEmptyCallback(callback) {
		return nil, &HTTPException{Status: http.StatusInternalServerError, Message: "The specified #ajax callback is empty or not callable."}
	}
	fn, err := b.resolve(callback, state)
	if err != nil {
		return nil, &HTTPException{Status: http.StatusInternalServerError, Message: "The specified #ajax callback is empty or not callable.", Previous: err}
	}
	result, err := fn(ctx, form, state, request)
	if err != nil {
		return nil, err
	}
	var response Response
	if r, ok := result.(*ajax.Response); ok {
		response = r
	} else {
		element, _ := result.(*phparray.Array)
		if element == nil {
			element = phparray.New()
		}
		if phparray.ToBool(element.Value("#group")) {
			element.Delete("#group")
		}
		r, err := b.Renderer.RenderResponse(ctx, element, request, b.RouteMatch)
		if err != nil {
			return nil, err
		}
		response = r
	}
	if r, ok := response.(*ajax.Response); ok {
		for _, command := range commands {
			if err := r.AddCommand(ctx, command, true); err != nil {
				return nil, err
			}
		}
	}
	return response, nil
}

// resolve is FormState::prepareCallback() and CallableResolver::getCallableFromDefinition()
// for an #ajax callback.
func (b *AjaxResponseBuilder) resolve(callback any, state *State) (AjaxCallback, error) {
	if name, ok := callback.(string); ok && strings.HasPrefix(name, "::") {
		if hp, ok := state.FormObject().(interface {
			AjaxCallbacks() map[string]AjaxCallback
		}); ok {
			if fn, ok := hp.AjaxCallbacks()[name[2:]]; ok {
				return fn, nil
			}
		}
		return nil, errNotCallable
	}
	if arr, ok := callback.(*phparray.Array); ok && arr.Len() == 2 {
		class, cok := arr.Value(int64(0)).(string)
		method, mok := arr.Value(int64(1)).(string)
		if cok && mok {
			callback = class + "::" + method
		}
	}
	if name, ok := callback.(string); ok {
		callback = b.Callbacks[name]
	}
	switch fn := callback.(type) {
	case AjaxCallback:
		return fn, nil
	case func(context.Context, *phparray.Array, *State, *http.Request) (any, error):
		return fn, nil
	}
	return nil, errNotCallable
}

// isEmptyCallback is PHP's empty() for a callback.
func isEmptyCallback(v any) bool {
	switch v.(type) {
	case nil:
		return true
	case AjaxCallback, func(context.Context, *phparray.Array, *State, *http.Request) (any, error):
		return false
	}
	return !phparray.ToBool(v)
}
