package proxy

import (
	"io"
	"net/http"
	"strings"
)

func Forward(targetBase string) http.HandlerFunc {
	base := strings.TrimRight(targetBase, "/")
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		if rq := r.URL.RawQuery; rq != "" {
			path += "?" + rq
		}
		url := base + path
		req, err := http.NewRequestWithContext(r.Context(), r.Method, url, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		copyHeaders(req, r)
		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer res.Body.Close()
		copyResponseHeaders(w, res)
		w.WriteHeader(res.StatusCode)
		_, _ = io.Copy(w, res.Body)
	}
}

func copyHeaders(dst *http.Request, src *http.Request) {
	for k, vals := range src.Header {
		for _, v := range vals {
			dst.Header.Add(k, v)
		}
	}
	if ct := src.Header.Get("Content-Type"); ct != "" {
		dst.Header.Set("Content-Type", ct)
	}
}

func copyResponseHeaders(w http.ResponseWriter, res *http.Response) {
	for k, vals := range res.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
}
