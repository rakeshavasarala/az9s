package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type APIError struct {
	Status  int
	Method  string
	Path    string
	Message string
	Code    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s %s: %d %s", e.Method, e.Path, e.Status, e.Message)
	}
	return fmt.Sprintf("%s %s: %d", e.Method, e.Path, e.Status)
}

func parseAPIError(method, path string, status int, body []byte) *APIError {
	err := &APIError{Status: status, Method: method, Path: path}
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &envelope) == nil {
		err.Code = envelope.Error.Code
		err.Message = envelope.Error.Message
		if err.Message == "" {
			err.Message = envelope.Message
		}
	}
	if err.Message == "" {
		err.Message = strings.TrimSpace(string(body))
		if len(err.Message) > 240 {
			err.Message = err.Message[:240]
		}
	}
	return err
}

func UserMessage(err error) string {
	var api *APIError
	if AsAPIError(err, &api) {
		switch api.Status {
		case http.StatusUnauthorized:
			return "unauthorized; run `az login` or `az login --tenant <id>`"
		case http.StatusForbidden:
			if api.Message != "" {
				return api.Message
			}
			return "not permitted"
		case http.StatusNotFound:
			return "not found"
		case http.StatusTooManyRequests:
			return "throttled by Azure; retry after the wait window"
		}
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

func AsAPIError(err error, target **APIError) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*APIError); ok {
		*target = e
		return true
	}
	return false
}
