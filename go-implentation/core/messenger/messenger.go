// Package messenger is Drupal\Core\Messenger: status, warning and error messages shown to the
// user on the next page they see.
//
// Messages live in a Bag carried by the request context; the HTTP layer loads the bag from
// the session before handling a request and saves what is left of it afterwards (Drupal keeps
// them in the session's flash bag).
package messenger

import (
	"context"
	"sync"
)

// Types, in the order Drupal shows them when added in that order.
const (
	TypeStatus  = "status"
	TypeWarning = "warning"
	TypeError   = "error"
)

// Message is one message: markup (a render.Markup) or plain text.
type Message struct {
	Type string
	Text any
}

// Bag holds a request's messages in the order they were added.
type Bag struct {
	mu       sync.Mutex
	messages []Message
}

type bagKey struct{}

// WithBag returns ctx carrying bag.
func WithBag(ctx context.Context, bag *Bag) context.Context {
	return context.WithValue(ctx, bagKey{}, bag)
}

// FromContext is the request's bag, or nil.
func FromContext(ctx context.Context) *Bag {
	b, _ := ctx.Value(bagKey{}).(*Bag)
	return b
}

// Messages are the messages in the bag.
func (b *Bag) Messages() []Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]Message(nil), b.messages...)
}

// Messenger is the messenger service, working on the request's bag.
type Messenger struct{}

// AddMessage is addMessage($message, $type, $repeat = FALSE): a message equal to one already
// there is not added again.
func (Messenger) AddMessage(ctx context.Context, message any, typ string) {
	b := FromContext(ctx)
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	text := stringOf(message)
	for _, m := range b.messages {
		if m.Type == typ && stringOf(m.Text) == text {
			return
		}
	}
	b.messages = append(b.messages, Message{Type: typ, Text: message})
}

// DeleteAll is deleteAll(): the messages grouped by type, types in first-added order, and
// the bag emptied.
func (Messenger) DeleteAll(ctx context.Context) (types []string, byType map[string][]any) {
	b := FromContext(ctx)
	byType = map[string][]any{}
	if b == nil {
		return nil, byType
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, m := range b.messages {
		if _, seen := byType[m.Type]; !seen {
			types = append(types, m.Type)
		}
		byType[m.Type] = append(byType[m.Type], m.Text)
	}
	b.messages = nil
	return types, byType
}

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
