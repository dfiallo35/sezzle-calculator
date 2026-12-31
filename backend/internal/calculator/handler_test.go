package calculator_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/calculator"
)

func TestCalculatorHTTP(t *testing.T) {
	t.Parallel()

	handler := calculator.NewHandler()
	tests := []struct {
		name, method, contentType, body string
		status                          int
		response                        string
	}{
		{"divide", http.MethodPost, "application/json", `{"operation":"divide","a":7,"b":2}`,
			http.StatusOK, `{"result":3.5}`},
		{"division by zero", http.MethodPost, "application/json", `{"operation":"divide","a":7,"b":0}`,
			http.StatusUnprocessableEntity, `{"error":{"code":"division_by_zero","message":"Cannot divide by zero."}}`},
		{"unknown operation", http.MethodPost, "application/json", `{"operation":"square","a":7,"b":0}`,
			http.StatusUnprocessableEntity, `{"error":{"code":"unsupported_operation","message":"Unsupported operation."}}`},
		{"overflow", http.MethodPost, "application/json", `{"operation":"multiply","a":1e300,"b":1e300}`,
			http.StatusUnprocessableEntity, `{"error":{"code":"non_finite_result","message":"The result is outside the finite numeric range."}}`},
		{"invalid square root", http.MethodPost, "application/json", `{"operation":"sqrt","a":-1}`,
			http.StatusUnprocessableEntity, `{"error":{"code":"invalid_operation_domain","message":"The operation is undefined for these operands."}}`},
		{"invalid input", http.MethodPost, "application/json", `{"operation":"add","a":2}`,
			http.StatusBadRequest, `{"error":{"code":"invalid_request","message":"Provide an operation and the required numeric operands."}}`},
		{"wrong method", http.MethodGet, "application/json", "",
			http.StatusMethodNotAllowed, `{"error":{"code":"method_not_allowed","message":"Use POST for calculations."}}`},
		{"wrong media type", http.MethodPost, "text/plain", "",
			http.StatusUnsupportedMediaType, `{"error":{"code":"unsupported_media_type","message":"Send the request as application/json."}}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/calculate", strings.NewReader(test.body))
			request.Header.Set("Content-Type", test.contentType)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.status || response.Body.String() != test.response+"\n" {
				t.Fatalf("got status %d and body %s, want status %d and body %s",
					response.Code, response.Body.String(), test.status, test.response)
			}
			if got := response.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if test.status == http.StatusMethodNotAllowed && response.Header().Get("Allow") != http.MethodPost {
				t.Errorf("Allow = %q, want POST", response.Header().Get("Allow"))
			}
		})
	}
}
