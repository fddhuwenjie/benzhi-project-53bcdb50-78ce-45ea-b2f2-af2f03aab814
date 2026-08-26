package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"collation-sealer/internal/service"
	"collation-sealer/internal/store"
)

func TestStrictJSONAndUnifiedError(t *testing.T) {
	repository, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(service.New(repository)).Routes()
	body := `{"request_id":"r1","expected_revision":0,"title":"书","edition_note":"本","page_start":1,"page_end":1,"owner":"甲","unknown":true}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/batches", strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("状态码 = %d, body=%s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"code":"invalid_json"`) {
		t.Fatalf("错误结构不统一: %s", response.Body.String())
	}
}

func TestReadinessUsesRepositoryVerification(t *testing.T) {
	repository, _ := store.Open(t.TempDir())
	handler := NewHandler(service.New(repository)).Routes()
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("状态码 = %d", response.Code)
	}
}

func TestRoutingErrorsUseJSONProtocol(t *testing.T) {
	repository, _ := store.Open(t.TempDir())
	handler := NewHandler(service.New(repository)).Routes()
	tests := []struct {
		method string
		path   string
		status int
		code   string
	}{
		{method: http.MethodGet, path: "/missing", status: http.StatusNotFound, code: "route_not_found"},
		{method: http.MethodDelete, path: "/api/v1/batches", status: http.StatusMethodNotAllowed, code: "method_not_allowed"},
	}
	for _, test := range tests {
		request := httptest.NewRequest(test.method, test.path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.status || !strings.Contains(response.Body.String(), `"code":"`+test.code+`"`) {
			t.Fatalf("%s %s: status=%d body=%s", test.method, test.path, response.Code, response.Body.String())
		}
	}
}
