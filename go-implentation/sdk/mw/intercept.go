package mw

import (
	"bufio"
	"io"
	"net"
	"net/http"
)

// Hooks are the response interception points of Intercept (doc 13 §2).
type Hooks struct {
	// BeforeHeader is the last chance to change the status and headers; it returns the
	// status to send.
	BeforeHeader func(status int, h http.Header) int
	// OnWrite transforms (compression) or tees (cache) the body as it is sent to the
	// wrapped writer: after buffering, so a buffered body reaches it once it is released.
	OnWrite func(p []byte) ([]byte, error)
	// OnFlush runs when the handler flushes, before the underlying writer is flushed.
	OnFlush func()
	// Buffer, when set, holds the response (header included) up to a cap, so the
	// middleware can look at the whole body after next returns (Buffered).
	Buffer *Buffering
}

// Buffering is opt-in, capped response buffering.
type Buffering struct{ max int }

// BufferUpTo buffers up to n body bytes. A response that exceeds n or flushes (BigPipe)
// streams through, and Buffered reports it incomplete: uncacheable.
func BufferUpTo(n int) *Buffering { return &Buffering{max: n} }

// Intercepted is the writer Intercept returns. Its dynamic type implements exactly the
// optional interfaces (http.Flusher, http.Hijacker, io.ReaderFrom) the wrapped writer
// implements, like felixge/httpsnoop, so streaming and upgrades keep working.
type Intercepted interface {
	http.ResponseWriter
	// Status is the status sent or to be sent (0 before WriteHeader or Write).
	Status() int
	// Written is the number of body bytes the handler wrote.
	Written() int64
	// Buffered is the held body; complete is false once the response overflowed the cap
	// or was flushed, and so streamed through.
	Buffered() (body []byte, complete bool)
	// Finish sends what is still held (the header, a buffered body). Call it after the
	// next handler returns; it is a no-op when everything was sent.
	Finish() error
	// Unwrap is the wrapped writer, for http.ResponseController.
	Unwrap() http.ResponseWriter
}

type interceptor struct {
	w           http.ResponseWriter
	hooks       Hooks
	status      int
	headerSent  bool
	hijacked    bool
	written     int64
	buf         []byte
	overflowed  bool
	bufferWrite bool
}

// Intercept wraps w with hooks.
func Intercept(w http.ResponseWriter, hooks Hooks) Intercepted {
	i := &interceptor{w: w, hooks: hooks, bufferWrite: hooks.Buffer != nil}
	_, fl := w.(http.Flusher)
	_, hj := w.(http.Hijacker)
	_, rf := w.(io.ReaderFrom)
	switch {
	case fl && hj && rf:
		return struct {
			*interceptor
			flusherPart
			hijackerPart
			readerFromPart
		}{i, flusherPart{i}, hijackerPart{i}, readerFromPart{i}}
	case fl && hj:
		return struct {
			*interceptor
			flusherPart
			hijackerPart
		}{i, flusherPart{i}, hijackerPart{i}}
	case fl && rf:
		return struct {
			*interceptor
			flusherPart
			readerFromPart
		}{i, flusherPart{i}, readerFromPart{i}}
	case hj && rf:
		return struct {
			*interceptor
			hijackerPart
			readerFromPart
		}{i, hijackerPart{i}, readerFromPart{i}}
	case fl:
		return struct {
			*interceptor
			flusherPart
		}{i, flusherPart{i}}
	case hj:
		return struct {
			*interceptor
			hijackerPart
		}{i, hijackerPart{i}}
	case rf:
		return struct {
			*interceptor
			readerFromPart
		}{i, readerFromPart{i}}
	}
	return i
}

func (i *interceptor) Header() http.Header         { return i.w.Header() }
func (i *interceptor) Unwrap() http.ResponseWriter { return i.w }
func (i *interceptor) Status() int                 { return i.status }
func (i *interceptor) Written() int64              { return i.written }

func (i *interceptor) Buffered() ([]byte, bool) {
	return i.buf, i.hooks.Buffer != nil && !i.overflowed
}

func (i *interceptor) WriteHeader(code int) {
	if i.hijacked || i.status != 0 {
		return
	}
	if code >= 100 && code < 200 && code != http.StatusSwitchingProtocols {
		i.w.WriteHeader(code) // informational (103 Early Hints): passed on, not final
		return
	}
	i.status = code
	if !i.bufferWrite {
		i.sendHeader()
	}
}

func (i *interceptor) sendHeader() {
	if i.headerSent {
		return
	}
	i.headerSent = true
	if i.status == 0 {
		i.status = http.StatusOK
	}
	if i.hooks.BeforeHeader != nil {
		i.status = i.hooks.BeforeHeader(i.status, i.w.Header())
	}
	i.w.WriteHeader(i.status)
}

// stream ends buffering: the header and the held body go out.
func (i *interceptor) stream() error {
	if i.bufferWrite {
		i.bufferWrite = false
		i.overflowed = true
	}
	i.sendHeader()
	if len(i.buf) > 0 {
		b := i.buf
		i.buf = nil
		return i.emit(b)
	}
	return nil
}

// emit sends body bytes through OnWrite to the wrapped writer.
func (i *interceptor) emit(p []byte) error {
	if i.hooks.OnWrite != nil {
		var err error
		if p, err = i.hooks.OnWrite(p); err != nil {
			return err
		}
	}
	if len(p) == 0 {
		return nil
	}
	_, err := i.w.Write(p)
	return err
}

func (i *interceptor) Write(p []byte) (int, error) {
	if i.hijacked {
		return 0, http.ErrHijacked
	}
	if i.status == 0 {
		i.WriteHeader(http.StatusOK)
	}
	n := len(p)
	i.written += int64(n)
	if i.bufferWrite {
		if len(i.buf)+len(p) <= i.hooks.Buffer.max {
			i.buf = append(i.buf, p...)
			return n, nil
		}
		if err := i.stream(); err != nil {
			return 0, err
		}
	}
	i.sendHeader()
	if err := i.emit(p); err != nil {
		return 0, err
	}
	return n, nil
}

func (i *interceptor) Finish() error {
	if i.hijacked {
		return nil
	}
	if i.bufferWrite {
		// The response is complete: it stays reported as buffered.
		i.bufferWrite = false
		i.sendHeader()
		if len(i.buf) > 0 {
			return i.emit(i.buf)
		}
		return nil
	}
	if i.status != 0 {
		i.sendHeader()
	}
	return nil
}

type flusherPart struct{ i *interceptor }

// Flush ends buffering (the response streams through), runs OnFlush and flushes.
func (p flusherPart) Flush() {
	i := p.i
	if i.hijacked {
		return
	}
	if i.status == 0 {
		i.WriteHeader(http.StatusOK)
	}
	if i.stream() != nil {
		return
	}
	if i.hooks.OnFlush != nil {
		i.hooks.OnFlush()
	}
	i.w.(http.Flusher).Flush()
}

type hijackerPart struct{ i *interceptor }

// Hijack hands the connection over; nothing more is written through the interceptor.
func (p hijackerPart) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	c, rw, err := p.i.w.(http.Hijacker).Hijack()
	if err == nil {
		p.i.hijacked = true
	}
	return c, rw, err
}

type readerFromPart struct{ i *interceptor }

// ReadFrom keeps the underlying writer's sendfile path when no hook needs the bytes.
func (p readerFromPart) ReadFrom(src io.Reader) (int64, error) {
	i := p.i
	if i.hooks.OnWrite != nil || i.bufferWrite || i.hijacked {
		return io.Copy(writerOnly{i}, src)
	}
	if i.status == 0 {
		i.WriteHeader(http.StatusOK)
	}
	i.sendHeader()
	n, err := i.w.(io.ReaderFrom).ReadFrom(src)
	i.written += n
	return n, err
}

type writerOnly struct{ io.Writer }
