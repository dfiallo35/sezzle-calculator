package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/api"
	"github.com/dfiallo35/sezzle-calculator/backend/internal/calculator"
)

func TestPublicAPIWithCalculatorService(t *testing.T) {
	t.Parallel()

	upstream := httptest.NewServer(calculator.NewHandler())
	t.Cleanup(upstream.Close)
	handler := newHandler(t, upstream.URL, time.Second)

	tests := []struct {
		name, body string
		status     int
		want       string
	}{
		{"division", `{"operation":"divide","a":7,"b":2}`, http.StatusOK, `{"result":3.5}`},
		{"subtraction", `{"operation":"subtract","a":2,"b":7}`, http.StatusOK, `{"result":-5}`},
		{"valid zero result", `{"operation":"add","a":0,"b":0}`, http.StatusOK, `{"result":0}`},
		{"division by negative zero", `{"operation":"divide","a":7,"b":-0}`, http.StatusUnprocessableEntity, "division_by_zero"},
		{"unknown operation", `{"operation":"square","a":7,"b":2}`, http.StatusUnprocessableEntity, "unsupported_operation"},
		{"overflow", `{"operation":"multiply","a":1e300,"b":1e300}`, http.StatusUnprocessableEntity, "non_finite_result"},
		{"exponentiation", `{"operation":"power","a":2,"b":5}`, http.StatusOK, `{"result":32}`},
		{"square root", `{"operation":"sqrt","a":81}`, http.StatusOK, `{"result":9}`},
		{"percentage", `{"operation":"percentage","a":15,"b":200}`, http.StatusOK, `{"result":30}`},
		{"negative square root", `{"operation":"sqrt","a":-1}`, http.StatusUnprocessableEntity, "invalid_operation_domain"},
		{"fractional power of negative number", `{"operation":"power","a":-8,"b":0.5}`, http.StatusUnprocessableEntity, "invalid_operation_domain"},
		{"zero to a negative power", `{"operation":"power","a":0,"b":-1}`, http.StatusUnprocessableEntity, "invalid_operation_domain"},
		{"power overflow", `{"operation":"power","a":10,"b":309}`, http.StatusOK, `{"scientific_result":"1e+309"}`},
		{"large power", `{"operation":"power","a":2,"b":5000}`, http.StatusOK, `{"scientific_result":"1.41246703214e+1505"}`},
		{"negative large power", `{"operation":"power","a":-10,"b":309}`, http.StatusOK, `{"scientific_result":"-1e+309"}`},
		{"power underflow", `{"operation":"power","a":10,"b":-5000}`, http.StatusOK, `{"scientific_result":"1e-5000"}`},
		{"fractional large power", `{"operation":"power","a":100,"b":200.5}`, http.StatusOK, `{"scientific_result":"1e+401"}`},
		{"fractional power of a subnormal base", `{"operation":"power","a":5e-324,"b":1.002}`, http.StatusOK, `{"scientific_result":"1.11473651196e-324"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(t, handler, http.MethodPost, "application/json; charset=utf-8", test.body)
			assertResponse(t, response, test.status, test.want)
		})
	}
}

func TestPublicAPIRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid request reached the calculator service")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(upstream.Close)
	handler := newHandler(t, upstream.URL, time.Second)

	tests := []struct {
		name, body string
	}{
		{"empty", ""},
		{"null", "null"},
		{"array", `[{"operation":"add","a":1,"b":2}]`},
		{"malformed", `{"operation":"add","a":1,"b":2`},
		{"extra JSON value", `{"operation":"add","a":1,"b":2} {}`},
		{"unknown field", `{"operation":"add","a":1,"b":2,"c":0}`},
		{"wrong case", `{"operation":"add","A":1,"b":2}`},
		{"duplicate field", `{"operation":"add","a":0,"b":2,"a":1}`},
		{"missing operation", `{"a":1,"b":2}`},
		{"null operation", `{"operation":null,"a":1,"b":2}`},
		{"missing operand", `{"operation":"add","a":1}`},
		{"missing exponent", `{"operation":"power","a":1}`},
		{"missing percentage amount", `{"operation":"percentage","a":1}`},
		{"square root with missing operand", `{"operation":"sqrt"}`},
		{"square root with second operand", `{"operation":"sqrt","a":1,"b":0}`},
		{"square root with null second operand", `{"operation":"sqrt","a":1,"b":null}`},
		{"null operand", `{"operation":"add","a":null,"b":2}`},
		{"wrong operation type", `{"operation":42,"a":1,"b":2}`},
		{"wrong operand type", `{"operation":"add","a":"0","b":2}`},
		{"out-of-range operand", `{"operation":"add","a":1e309,"b":2}`},
		{"too large", `{"operation":"add","a":1,"b":2}` + strings.Repeat(" ", 4096)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(t, handler, http.MethodPost, "application/json", test.body)
			assertResponse(t, response, http.StatusBadRequest, "invalid_request")
		})
	}

	response := performRequest(t, handler, http.MethodGet, "application/json", "")
	assertResponse(t, response, http.StatusMethodNotAllowed, "method_not_allowed")
	if got := response.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want POST", got)
	}

	response = performRequest(t, handler, http.MethodPost, "text/plain", `{"operation":"add","a":1,"b":2}`)
	assertResponse(t, response, http.StatusUnsupportedMediaType, "unsupported_media_type")
}

func TestPublicAPIHandlesUnexpectedCalculatorResponses(t *testing.T) {
	t.Parallel()
	const request = `{"operation":"add","a":1,"b":2}`

	tests := []struct {
		name, mediaType, body string
		status                int
	}{
		{"upstream failure", "application/json", `{"result":3}`, http.StatusInternalServerError},
		{"wrong media type", "text/plain", `{"result":3}`, http.StatusOK},
		{"malformed JSON", "application/json", `{"result":`, http.StatusOK},
		{"missing result", "application/json", `{}`, http.StatusOK},
		{"null result", "application/json", `{"result":null}`, http.StatusOK},
		{"non-numeric result", "application/json", `{"result":"3"}`, http.StatusOK},
		{"scientific result for wrong operation", "application/json", `{"scientific_result":"1e+5000"}`, http.StatusOK},
		{"two results", "application/json", `{"result":3,"scientific_result":"1e+5000"}`, http.StatusOK},
		{"out-of-range result", "application/json", `{"result":1e309}`, http.StatusOK},
		{"multiple JSON values", "application/json", `{"result":3}{}`, http.StatusOK},
		{"unexpected field", "application/json", `{"result":3,"other":true}`, http.StatusOK},
		{"result and error", "application/json", `{"result":3,"error":{"code":"division_by_zero","message":"x"}}`, http.StatusOK},
		{"missing error message", "application/json", `{"error":{"code":"division_by_zero"}}`, http.StatusUnprocessableEntity},
		{"unknown code", "application/json", `{"error":{"code":"internal_failure","message":"secret"}}`, http.StatusUnprocessableEntity},
		{"known code on wrong status", "application/json", `{"error":{"code":"division_by_zero","message":"Cannot divide by zero."}}`, http.StatusOK},
		{"redirect", "application/json", `{"result":3}`, http.StatusFound},
		{"large reply", "application/json", `{"result":3}` + strings.Repeat(" ", 4096), http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", test.mediaType)
				if test.status == http.StatusFound {
					w.Header().Set("Location", "/elsewhere")
				}
				w.WriteHeader(test.status)
				w.Write([]byte(test.body))
			}))
			defer upstream.Close()
			response := performRequest(t, newHandler(t, upstream.URL, time.Second), http.MethodPost, "application/json", request)
			assertResponse(t, response, http.StatusBadGateway, "calculator_unavailable")
		})
	}

	t.Run("connection refused", func(t *testing.T) {
		upstream := httptest.NewServer(calculator.NewHandler())
		upstream.Close()
		response := performRequest(t, newHandler(t, upstream.URL, time.Second), http.MethodPost, "application/json", request)
		assertResponse(t, response, http.StatusBadGateway, "calculator_unavailable")
	})
}

func TestPublicAPIHandlesSlowCalculator(t *testing.T) {
	t.Parallel()
	const request = `{"operation":"add","a":1,"b":2}`

	for _, sendHeaders := range []bool{false, true} {
		name := "response headers"
		if sendHeaders {
			name = "response body"
		}
		t.Run(name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if sendHeaders {
					w.Header().Set("Content-Type", "application/json")
					http.NewResponseController(w).Flush()
				}
				time.Sleep(100 * time.Millisecond)
			}))
			defer upstream.Close()
			response := performRequest(t, newHandler(t, upstream.URL, 20*time.Millisecond), http.MethodPost, "application/json", request)
			assertResponse(t, response, http.StatusGatewayTimeout, "calculator_timeout")
		})
	}
}

func TestCalculatorClientRejectsInvalidBaseURL(t *testing.T) {
	t.Parallel()

	for _, badURL := range []string{"localhost:8081", "ftp://host", "http://", "http://user@host", "http://host?q=1", "http://host#x", "http://%"} {
		t.Run(badURL, func(t *testing.T) {
			if client, err := api.NewCalculatorClient(badURL, time.Second); err == nil || client != nil {
				t.Errorf("NewCalculatorClient(%q, ...) = (%v, %v), want a configuration error", badURL, client, err)
			}
		})
	}
}

func newHandler(t *testing.T, calculatorURL string, timeout time.Duration) http.Handler {
	t.Helper()
	client, err := api.NewCalculatorClient(calculatorURL, timeout)
	if err != nil {
		t.Fatalf("configure the calculator client: %v", err)
	}
	return api.NewHandler(client)
}

func performRequest(t *testing.T, handler http.Handler, method, contentType, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "/api/calculate", strings.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func assertResponse(t *testing.T, response *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d. Body: %s", response.Code, status, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if status == http.StatusOK {
		if got := strings.TrimSpace(response.Body.String()); got != want {
			t.Errorf("body = %s, want %s", got, want)
		}
		return
	}
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode API error: %v", err)
	}
	if payload.Error.Code != want || payload.Error.Message == "" {
		t.Errorf("error body = %s, want code %q and a message", response.Body.String(), want)
	}
}
