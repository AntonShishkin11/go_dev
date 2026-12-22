package api

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		}()
		next.ServeHTTP(w, r)
	})
}

const DefaultRequestTimeout = 2 * time.Second

// Ответ буферизуется до завершения обработчика: при отмене не отправляем частичный JSON.
type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *bufferedResponse) Header() http.Header {
	return w.header
}

func (w *bufferedResponse) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *bufferedResponse) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(data)
}

func timeoutMiddleware(next http.Handler, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		buffer := &bufferedResponse{header: make(http.Header)}
		if ctx.Err() == nil {
			next.ServeHTTP(buffer, r.WithContext(ctx))
		}
		if err := ctx.Err(); err != nil {
			log.Printf("request canceled: %s %s: %v", r.Method, r.URL.Path, err)
			writeError(w, http.StatusGatewayTimeout, "request timeout")
			return
		}

		for key, values := range buffer.header {
			w.Header()[key] = values
		}
		if buffer.status == 0 {
			buffer.status = http.StatusOK
		}
		w.WriteHeader(buffer.status)
		_, _ = w.Write(buffer.body.Bytes())
	})
}
