package web

import (
	"io"
	"net/http"
)

// MaxBody is the largest request body LimitBody lets through: more than any
// form needs, and far less than ParseMultipartForm would hold in memory.
const MaxBody = 1 << 20

// LimitBody caps every request body at n bytes. A handler that takes more,
// such as an upload, calls AllowBody before it reads the body.
func LimitBody(n int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = &limitedBody{ReadCloser: http.MaxBytesReader(w, r.Body, n), orig: r.Body}
			next.ServeHTTP(w, r)
		})
	}
}

type limitedBody struct {
	io.ReadCloser
	orig io.ReadCloser
}

// AllowBody lets the handler read up to n bytes of the request body in place
// of the cap LimitBody set.
func AllowBody(w http.ResponseWriter, r *http.Request, n int64) {
	body := r.Body
	if lb, ok := body.(*limitedBody); ok {
		body = lb.orig
	}
	r.Body = http.MaxBytesReader(w, body, n)
}
