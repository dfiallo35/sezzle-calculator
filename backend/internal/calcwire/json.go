package calcwire

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const MaxBodyBytes = 4096

const CodeInvalidOperationDomain = "invalid_operation_domain"

type Request struct {
	Operation string   `json:"operation"`
	A         float64  `json:"a"`
	B         *float64 `json:"b,omitempty"`
}

type Problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Response struct {
	Result           *float64 `json:"result,omitempty"`
	ScientificResult string   `json:"scientific_result,omitempty"`
	Error            *Problem `json:"error,omitempty"`
}

func IsJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/json"
}

func DecodeRequest(reader io.Reader) (Request, error) {
	decoder := json.NewDecoder(reader)
	first, err := decoder.Token()
	if err != nil || first != json.Delim('{') {
		return Request{}, errors.New("expected a JSON object")
	}

	var operation *string
	var a, b *float64
	seen := make(map[string]bool, 3)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return Request{}, err
		}
		key, ok := token.(string)
		if !ok || seen[key] {
			return Request{}, errors.New("invalid or repeated request field")
		}
		seen[key] = true

		switch key {
		case "operation":
			err = decoder.Decode(&operation)
		case "a":
			err = decoder.Decode(&a)
		case "b":
			err = decoder.Decode(&b)
		default:
			return Request{}, errors.New("unknown request field")
		}
		if err != nil {
			return Request{}, err
		}
	}
	if _, err := decoder.Token(); err != nil {
		return Request{}, err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return Request{}, errors.New("expected exactly one JSON object")
	}
	if operation == nil || a == nil {
		return Request{}, errors.New("operation and first operand are required")
	}
	if *operation == "sqrt" {
		if seen["b"] {
			return Request{}, errors.New("square root takes one operand")
		}
	} else if b == nil {
		return Request{}, errors.New("second operand is required")
	}
	return Request{Operation: *operation, A: *a, B: b}, nil
}

func WriteResult(w http.ResponseWriter, result Response) {
	write(w, http.StatusOK, result)
}

func WriteProblem(w http.ResponseWriter, status int, code, message string) {
	write(w, status, Response{Error: &Problem{Code: code, Message: message}})
}

func write(w http.ResponseWriter, status int, response Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}
