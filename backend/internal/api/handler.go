package api

import (
	"net/http"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/calcwire"
)

func NewHandler(client *CalculatorClient) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/calculate", func(w http.ResponseWriter, r *http.Request) {
		handleCalculation(w, r, client)
	})
	return mux
}

func handleCalculation(w http.ResponseWriter, r *http.Request, client *CalculatorClient) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		calcwire.WriteProblem(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for calculations.")
		return
	}
	if !calcwire.IsJSON(r.Header.Get("Content-Type")) {
		calcwire.WriteProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Send the request as application/json.")
		return
	}

	request, err := calcwire.DecodeRequest(http.MaxBytesReader(w, r.Body, calcwire.MaxBodyBytes))
	if err != nil {
		calcwire.WriteProblem(w, http.StatusBadRequest, "invalid_request", "Provide an operation and the required numeric operands.")
		return
	}

	result, err := client.calculate(r.Context(), request)
	switch err {
	case nil:
		calcwire.WriteResult(w, result)
	case calculationError("unsupported_operation"):
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, "unsupported_operation", "Unsupported operation.")
	case calculationError("division_by_zero"):
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, "division_by_zero", "Cannot divide by zero.")
	case calculationError(calcwire.CodeInvalidOperationDomain):
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, calcwire.CodeInvalidOperationDomain, "The operation is undefined for these operands.")
	case calculationError("non_finite_result"):
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, "non_finite_result", "The result is outside the finite numeric range.")
	case errCalculatorTimeout:
		calcwire.WriteProblem(w, http.StatusGatewayTimeout, "calculator_timeout", "The calculator service did not respond in time.")
	default:
		calcwire.WriteProblem(w, http.StatusBadGateway, "calculator_unavailable", "The calculator service is unavailable.")
	}
}
