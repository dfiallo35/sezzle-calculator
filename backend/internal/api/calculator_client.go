package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/calcwire"
)

type CalculatorClient struct {
	endpoint string
	http     *http.Client
}

func NewCalculatorClient(baseURL string, timeout time.Duration) (*CalculatorClient, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse calculator service URL: %w", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return nil, errors.New("calculator service URL must be an absolute HTTP or HTTPS base URL without credentials, query, or fragment")
	}
	return &CalculatorClient{
		endpoint: parsed.JoinPath("calculate").String(),
		http: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

var (
	errCalculatorUnavailable = errors.New("calculator is unavailable")
	errCalculatorTimeout     = errors.New("calculator timed out")
	scientificNotation       = regexp.MustCompile(`^-?[1-9](\.[0-9]{1,11})?e[+-][1-9][0-9]*$`)
)

type calculationError string

func (err calculationError) Error() string {
	return string(err)
}

func (client *CalculatorClient) calculate(ctx context.Context, calculation calcwire.Request) (calcwire.Response, error) {
	body, err := json.Marshal(calculation)
	if err != nil {
		return calcwire.Response{}, errCalculatorUnavailable
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.endpoint, bytes.NewReader(body))
	if err != nil {
		return calcwire.Response{}, errCalculatorUnavailable
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.http.Do(request)
	if err != nil {
		log.Printf("Calculator service request failed: %v", err)
		return calcwire.Response{}, calculatorTransportError(err)
	}
	defer response.Body.Close()

	if !calcwire.IsJSON(response.Header.Get("Content-Type")) {
		log.Printf("Calculator service returned HTTP %d without JSON", response.StatusCode)
		return calcwire.Response{}, errCalculatorUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, calcwire.MaxBodyBytes+1))
	if err != nil {
		return calcwire.Response{}, calculatorTransportError(err)
	}
	if len(data) > calcwire.MaxBodyBytes {
		return calcwire.Response{}, errCalculatorUnavailable
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var payload calcwire.Response
	if err := decoder.Decode(&payload); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return calcwire.Response{}, errCalculatorUnavailable
	}
	switch {
	case response.StatusCode == http.StatusOK && payload.Error == nil:
		if payload.Result != nil && payload.ScientificResult == "" {
			return payload, nil
		}
		if payload.Result == nil && calculation.Operation == "power" && scientificNotation.MatchString(payload.ScientificResult) {
			return payload, nil
		}
	case response.StatusCode == http.StatusUnprocessableEntity && payload.Error != nil && payload.Error.Message != "" && payload.Result == nil && payload.ScientificResult == "":
		switch payload.Error.Code {
		case "unsupported_operation", "division_by_zero", calcwire.CodeInvalidOperationDomain, "non_finite_result":
			return calcwire.Response{}, calculationError(payload.Error.Code)
		}
	}
	return calcwire.Response{}, errCalculatorUnavailable
}

func calculatorTransportError(err error) error {
	var networkError net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkError) && networkError.Timeout()) {
		return errCalculatorTimeout
	}
	return errCalculatorUnavailable
}
