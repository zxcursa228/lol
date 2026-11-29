package handlers

import (
	"bytes"
	"net/http"
)

type probeWriter struct {
	h      http.Header
	status int
	body   bytes.Buffer
}

func (p *probeWriter) Header() http.Header { return p.h }

func (p *probeWriter) WriteHeader(code int) {
	if p.status == 0 {
		p.status = code
	}
}

func (p *probeWriter) Write(b []byte) (int, error) {
	if p.status == 0 {
		p.status = http.StatusOK
	}
	return p.body.Write(b)
}

func (a *App) WithErrorPages(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		p := &probeWriter{h: http.Header{}}
		mux.ServeHTTP(p, r)
		if p.status == http.StatusNotFound {
			a.notFound(w, r)
			return
		}
		
		for k, v := range p.h {
			w.Header()[k] = v
		}
		if p.status == 0 {
			p.status = http.StatusOK
		}
		w.WriteHeader(p.status)
		w.Write(p.body.Bytes())
	})
}
