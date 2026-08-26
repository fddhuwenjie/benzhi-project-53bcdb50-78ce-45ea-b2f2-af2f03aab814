package httpapi

import (
	"net/http"
	"sort"
	"strings"
)

type protocolMux struct {
	mux *http.ServeMux
}

var recognizedMethods = []string{
	http.MethodGet,
	http.MethodPost,
	http.MethodPut,
	http.MethodPatch,
	http.MethodDelete,
	http.MethodHead,
	http.MethodOptions,
}

func (p *protocolMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, pattern := p.mux.Handler(r)
	if pattern != "" {
		p.mux.ServeHTTP(w, r)
		return
	}
	allowed := p.allowedMethods(r)
	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		writeJSON(w, http.StatusMethodNotAllowed, errorEnvelope{Error: apiError{
			Code: "method_not_allowed", Message: "请求方法不适用于该 API 路由",
			Details: map[string]any{"allowed_methods": allowed},
		}})
		return
	}
	writeJSON(w, http.StatusNotFound, errorEnvelope{Error: apiError{
		Code: "route_not_found", Message: "未找到请求的 API 路由",
	}})
}

func (p *protocolMux) allowedMethods(r *http.Request) []string {
	allowed := make([]string, 0, 2)
	for _, method := range recognizedMethods {
		clone := r.Clone(r.Context())
		clone.Method = method
		_, pattern := p.mux.Handler(clone)
		if pattern != "" {
			allowed = append(allowed, method)
		}
	}
	sort.Strings(allowed)
	return allowed
}
