package eventsubscriber

import (
	"context"
	"errors"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ajax"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// ExceptionEvent is Symfony's ExceptionEvent (KernelEvents::EXCEPTION): the error a request
// ended with, which a subscriber may turn into a response.
type ExceptionEvent struct {
	request     *http.Request
	throwable   error
	response    form.Response
	allowCustom bool
}

// NewExceptionEvent is new ExceptionEvent($kernel, $request, MAIN_REQUEST, $e).
func NewExceptionEvent(request *http.Request, err error) *ExceptionEvent {
	return &ExceptionEvent{request: request, throwable: err}
}

// Request is getRequest().
func (e *ExceptionEvent) Request() *http.Request { return e.request }

// Throwable is getThrowable().
func (e *ExceptionEvent) Throwable() error { return e.throwable }

// SetThrowable is setThrowable().
func (e *ExceptionEvent) SetThrowable(err error) { e.throwable = err }

// Response is getResponse(): nil until a subscriber sets one.
func (e *ExceptionEvent) Response() form.Response { return e.response }

// SetResponse is setResponse().
func (e *ExceptionEvent) SetResponse(r form.Response) { e.response = r }

// AllowCustomResponseCode is allowCustomResponseCode(): the response's status is kept
// instead of the error's.
func (e *ExceptionEvent) AllowCustomResponseCode() { e.allowCustom = true }

// IsAllowingCustomResponseCode is isAllowingCustomResponseCode().
func (e *ExceptionEvent) IsAllowingCustomResponseCode() bool { return e.allowCustom }

// FormAjaxSubscriber is Drupal\Core\Form\EventSubscriber\FormAjaxSubscriber: it turns the
// errors of Ajax form submissions into Ajax responses.
type FormAjaxSubscriber struct {
	ResponseBuilder   form.AjaxResponseBuilderInterface
	StringTranslation stringtranslation.Translation
	Messenger         form.Messenger
	// Renderer renders the status messages of a broken POST request (PHP's
	// PrependCommand takes the renderer from the container).
	Renderer ajax.Renderer
}

// NewFormAjaxSubscriber is new FormAjaxSubscriber($builder, $string_translation, $messenger).
func NewFormAjaxSubscriber(builder form.AjaxResponseBuilderInterface, t stringtranslation.Translation, messenger form.Messenger) *FormAjaxSubscriber {
	return &FormAjaxSubscriber{ResponseBuilder: builder, StringTranslation: t, Messenger: messenger}
}

// OnView is onView(): an Ajax form submission is answered as an HTML page, so that a form
// in a block is built (and throws its AjaxException).
func (s *FormAjaxSubscriber) OnView(request *http.Request) {
	q := request.URL.Query()
	if q.Has(form.AjaxFormRequest) {
		q.Set("_wrapper_format", "html")
		request.URL.RawQuery = q.Encode()
	}
}

// OnException is onException().
func (s *FormAjaxSubscriber) OnException(ctx context.Context, event *ExceptionEvent) error {
	exception := event.Throwable()
	request := event.Request()

	if broken, ok := exception.(*form.BrokenPostRequestException); ok && request.URL.Query().Has(form.AjaxFormRequest) {
		message := stringtranslation.NewTranslatableMarkup(
			"An unrecoverable error occurred. The uploaded file likely exceeded the maximum file size (@size) that this server supports.",
			map[string]any{"@size": stringtranslation.ByteSize(float64(broken.Size), "", s.StringTranslation)},
			nil, s.StringTranslation)
		s.Messenger.AddMessage(ctx, message, "error")
		response := ajax.NewResponse(http.StatusOK)
		statusMessages := phparray.Of("#type", "status_messages")
		if err := response.AddCommand(ctx, ajax.NewPrependCommand(nil, statusMessages, nil, s.Renderer), false); err != nil {
			return err
		}
		event.AllowCustomResponseCode()
		event.SetResponse(response)
		return nil
	}

	if ajaxException := getFormAjaxException(exception); ajaxException != nil {
		f := ajaxException.Form.Copy()
		state := ajaxException.State
		var old any
		if request != nil {
			if request.PostForm == nil {
				_ = request.ParseForm()
			}
			if v, ok := request.PostForm["form_build_id"]; ok && len(v) > 0 {
				old = v[0]
			}
		}
		f.Set("#build_id_old", old)
		response, err := s.ResponseBuilder.BuildResponse(ctx, request, f, state, []ajax.Command{})
		if err != nil {
			event.SetThrowable(err)
			return nil
		}
		response.SetStatusCode(http.StatusOK)
		event.AllowCustomResponseCode()
		event.SetResponse(response)
	}
	return nil
}

// getFormAjaxException is getFormAjaxException(): the AjaxException in err's chain.
func getFormAjaxException(err error) *form.AjaxException {
	var e *form.AjaxException
	if errors.As(err, &e) {
		return e
	}
	return nil
}
