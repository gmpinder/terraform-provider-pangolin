package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type apiResponse struct {
	Data    json.RawMessage `json:"data"`
	Success bool            `json:"success"`
	Error   bool            `json:"error"`
	Message string          `json:"message"`
}

// NotFoundError is what the transport returns when the API reports the object
// is gone. It is a distinct type so callers can branch on "not found" instead
// of matching diagnostic text.
type NotFoundError struct {
	// Status is the HTTP status when the API reported the miss, or 0 when a
	// client-side scan came up empty and no request was made.
	Status int
	// Body is the raw response body, or the client's own description of the miss.
	Body string
}

func (e *NotFoundError) Error() string {
	if e.Status == 0 {
		return e.Body
	}
	return fmt.Sprintf("API error (%d): %s", e.Status, e.Body)
}

// IsNotFound reports whether err is, or wraps, a NotFoundError.
func IsNotFound(err error) bool {
	var notFound *NotFoundError
	return errors.As(err, &notFound)
}

// Pagination is the {total,pageSize,page} block every paged list response
// carries (e.g. GET /org/{orgId}/ai-providers).
type Pagination struct {
	Total    int `json:"total"`
	PageSize int `json:"pageSize"`
	Page     int `json:"page"`
}

// ListOptions are the query parameters shared by the paged list endpoints:
// page is 1-based and pageSize defaults to 20 server-side, so a paged caller
// must iterate. Query is a free-text filter; endpoints without a query
// parameter (e.g. GET /org/{orgId}/ai-budgets) ignore it.
type ListOptions struct {
	Page     int
	PageSize int
	Query    string
}

// query renders opts as a "?a=b" suffix, or "" when nothing is set.
func (opts *ListOptions) query() string {
	if opts == nil {
		return ""
	}
	v := pageValues(opts.Page, opts.PageSize)
	if opts.Query != "" {
		v.Set("query", opts.Query)
	}
	return encodeQuery(v)
}

// pageValues returns a query parameter set carrying the shared page/pageSize
// pair every paged list endpoint accepts; a zero is left out so the server
// default applies. Callers add their endpoint-specific filters and finish with
// encodeQuery.
func pageValues(page, pageSize int) url.Values {
	v := url.Values{}
	if page != 0 {
		v.Set("page", strconv.Itoa(page))
	}
	if pageSize != 0 {
		v.Set("pageSize", strconv.Itoa(pageSize))
	}
	return v
}

// encodeQuery renders v as a "?a=b" suffix, or "" when nothing is set.
func encodeQuery(v url.Values) string {
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

// Nullable marks an update-body field as an explicit JSON null. Leave the
// *Nullable field nil to omit the key entirely (server: "field unchanged");
// set &Nullable[T]{Null: true} to clear the field server-side, which the
// budgets and virtual-key update bodies require (openapi.yaml:18543-18571,
// 18793-18811: those fields are nullable and null clears them).
type Nullable[T any] struct {
	Value T
	Null  bool
}

// MarshalJSON renders "null" when Null is set, the contained value otherwise.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.Null {
		return []byte("null"), nil
	}
	return json.Marshal(n.Value)
}

// NullableList marks an update-body list field as an explicit JSON array. Leave
// the *NullableList field nil to omit the key entirely (server: "field
// unchanged"); set &NullableList[T]{} to send [] and clear the list
// server-side, which []int `json:"...,omitempty"` cannot express because
// omitempty drops the empty slice along with the nil one. &NullableList[T]{Null:
// true} sends null instead, for the fields the spec marks nullable (see
// NewNullableList and ClearNullableList).
type NullableList[T any] struct {
	Value []T
	// Null renders "null"; only valid where the request schema is nullable.
	Null bool
}

// MarshalJSON renders "null" when Null is set, and the list otherwise, with a
// nil Value rendered as the empty array "[]" rather than as null.
func (l NullableList[T]) MarshalJSON() ([]byte, error) {
	if l.Null {
		return []byte("null"), nil
	}
	if l.Value == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(l.Value)
}

// NewNullableList wraps v for an update that replaces the list with v.
func NewNullableList[T any](v []T) *NullableList[T] {
	return &NullableList[T]{Value: v}
}

// ClearNullableList sends "[]" so the server empties the list.
func ClearNullableList[T any]() *NullableList[T] {
	return &NullableList[T]{}
}

// NullNullableList sends "null", for list fields the request schema marks
// nullable (e.g. the AI provider headers body, openapi.yaml:17679-17692).
func NullNullableList[T any]() *NullableList[T] {
	return &NullableList[T]{Null: true}
}

func (c *Client) doRequest(ctx context.Context, method, path string, body any) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == 404 {
		return nil, &NotFoundError{Status: resp.StatusCode, Body: string(respBody)}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, string(respBody))
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, err
	}

	if !apiResp.Success || apiResp.Error {
		return nil, fmt.Errorf("API failure: %s", apiResp.Message)
	}

	return apiResp.Data, nil
}
