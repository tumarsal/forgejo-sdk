// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package forgejo

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError carries the HTTP status and raw response body for failed API calls.
type APIError struct {
	StatusCode int
	Body       []byte
	Err        error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("API error %d", e.StatusCode)
}

func (e *APIError) Unwrap() error {
	return e.Err
}

type validationErrorItem struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func newAPIError(statusCode int, body []byte, err error) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Body:       body,
		Err:        err,
	}
}

func parseAPIErrorBody(statusCode int, data []byte, resp *Response) error {
	if len(data) == 0 {
		return newAPIError(statusCode, data, fmt.Errorf("%s", resp.Status))
	}

	var validation []validationErrorItem
	if err := json.Unmarshal(data, &validation); err == nil && len(validation) > 0 && validation[0].Message != "" {
		msgs := make([]string, 0, len(validation))
		for _, item := range validation {
			if item.Field != "" {
				msgs = append(msgs, fmt.Sprintf("%s: %s", item.Field, item.Message))
				continue
			}
			msgs = append(msgs, item.Message)
		}
		return newAPIError(statusCode, data, fmt.Errorf("%s", strings.Join(msgs, "; ")))
	}

	errMap := make(map[string]interface{})
	if err := json.Unmarshal(data, &errMap); err != nil {
		path := resp.Request.URL.Path
		method := resp.Request.Method
		return newAPIError(statusCode, data, fmt.Errorf(
			"unknown API Error: %d\nRequest: '%s' with '%s' method and '%s' body",
			statusCode, path, method, string(data),
		))
	}

	if msg, ok := errMap["message"]; ok {
		return newAPIError(statusCode, data, fmt.Errorf("%v", msg))
	}

	return newAPIError(statusCode, data, fmt.Errorf("%s: %s", resp.Status, string(data)))
}
