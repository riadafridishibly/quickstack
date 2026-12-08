package web

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLimitBody(t *testing.T) {
	t.Parallel()
	read := func(allow int64) error {
		h := LimitBody(10)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if allow > 0 {
				AllowBody(w, r, allow)
			}
			_, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			}
		}))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("x", 20))))
		if w.Code != http.StatusOK {
			return errors.New(w.Body.String())
		}
		return nil
	}
	if read(0) == nil {
		t.Error("a body over the cap was read whole")
	}
	if err := read(30); err != nil {
		t.Errorf("AllowBody didn't raise the cap: %v", err)
	}
	if read(15) == nil {
		t.Error("AllowBody's own cap doesn't apply")
	}
}
