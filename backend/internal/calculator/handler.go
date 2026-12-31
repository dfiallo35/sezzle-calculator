package calculator

import (
	"net/http"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/calcwire"
)

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/calculate", handleCalculation)
	return mux
}

func handleCalculation(w http.ResponseWriter, r *http.Request) {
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

	var b float64
	if request.B != nil {
		b = *request.B
	}
	result, scientific, err := calculateForDisplay(request.Operation, request.A, b)
	switch err {
	case nil:
		if scientific != "" {
			calcwire.WriteResult(w, calcwire.Response{ScientificResult: scientific})
			return
		}
		calcwire.WriteResult(w, calcwire.Response{Result: &result})
	case ErrUnsupportedOperation:
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, "unsupported_operation", err.Error())
	case ErrDivisionByZero:
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, "division_by_zero", err.Error())
	case ErrInvalidOperationDomain:
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, calcwire.CodeInvalidOperationDomain, err.Error())
	case ErrNonFiniteResult:
		calcwire.WriteProblem(w, http.StatusUnprocessableEntity, "non_finite_result", err.Error())
	default:
		calcwire.WriteProblem(w, http.StatusInternalServerError, "internal_error", "The calculation could not be completed.")
	}
}
