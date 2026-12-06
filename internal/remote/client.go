package remote

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"se-software-design-hw-3/internal/api"
)

type Client struct {
	baseURL string
	service string
	http    *http.Client
}

func New(baseURL, service string, client *http.Client) Client {
	return Client{baseURL: strings.TrimRight(baseURL, "/"), service: service, http: client}
}

type Failure struct {
	Status  int
	Problem api.Problem
	Cause   error
}

func (f *Failure) Write(w http.ResponseWriter, r *http.Request) {
	if f.Cause != nil {
		slog.WarnContext(r.Context(), "upstream request failed", "service", f.Problem.Service, "error", f.Cause)
	}
	api.WriteProblem(w, f.Status, f.Problem)
}

func (c Client) Open(ctx context.Context, method, path, contentType string, body io.Reader) (*http.Response, *Failure) {
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, c.InvalidResponse(err)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, c.TransportFailure(err)
	}
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return response, nil
	}
	defer response.Body.Close()
	return nil, c.rejected(response)
}

func (c Client) JSON(ctx context.Context, method, path string, input, output any) *Failure {
	var body io.Reader
	var contentType string
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return c.InvalidResponse(err)
		}
		body = bytes.NewReader(data)
		contentType = "application/json"
	}
	response, failure := c.Open(ctx, method, path, contentType, body)
	if failure != nil {
		return failure
	}
	defer response.Body.Close()
	if err := json.UnmarshalRead(response.Body, output); err != nil {
		return c.InvalidResponse(err)
	}
	return nil
}

func (c Client) rejected(response *http.Response) *Failure {
	var payload api.ErrorResponse
	err := json.UnmarshalRead(io.LimitReader(response.Body, 4096), &payload)
	if err != nil && timedOut(err) {
		return c.TransportFailure(err)
	}
	switch response.StatusCode {
	case http.StatusNotFound, http.StatusRequestEntityTooLarge:
		if err == nil && payload.Error.Code != "" && payload.Error.Message != "" {
			payload.Error.Service = c.service
			return &Failure{Status: response.StatusCode, Problem: payload.Error}
		}
	case http.StatusBadGateway, http.StatusGatewayTimeout:
		if c.service == "analyze" && err == nil && payload.Error.Service == "store" &&
			payload.Error.Code != "" && payload.Error.Message != "" {
			return &Failure{Status: response.StatusCode, Problem: payload.Error}
		}
		if response.StatusCode == http.StatusGatewayTimeout {
			return c.TransportFailure(context.DeadlineExceeded)
		}
	}
	return c.failure(http.StatusBadGateway, "upstream_unavailable", "could not complete the request",
		fmt.Errorf("unexpected HTTP status %d", response.StatusCode))
}

func (c Client) TransportFailure(err error) *Failure {
	if timedOut(err) {
		return c.failure(http.StatusGatewayTimeout, "upstream_timeout", "did not respond in time", err)
	}
	return c.failure(http.StatusBadGateway, "upstream_unavailable", "could not be reached", err)
}

func (c Client) InvalidResponse(err error) *Failure {
	if timedOut(err) {
		return c.TransportFailure(err)
	}
	return c.failure(http.StatusBadGateway, "upstream_invalid_response", "returned an invalid response", err)
}

func timedOut(err error) bool {
	timeout, ok := errors.AsType[net.Error](err)
	return errors.Is(err, context.DeadlineExceeded) || ok && timeout.Timeout()
}

func (c Client) failure(status int, code, message string, cause error) *Failure {
	return &Failure{
		Status: status,
		Problem: api.Problem{
			Code:    code,
			Message: fmt.Sprintf("Service %s %s.", c.service, message),
			Service: c.service,
		},
		Cause: cause,
	}
}
