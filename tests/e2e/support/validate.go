// Package support holds helpers shared by the Gherkin step definitions:
// spec validation of every response (TST-4) and run-unique test data (TST-6).
package support

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// Spec is one loaded OpenAPI document with a router for finding operations.
type Spec struct {
	name   string
	router routers.Router
}

// LoadSpec loads and validates the OpenAPI document at path.
func LoadSpec(ctx context.Context, path string) (*Spec, error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	if err := doc.Validate(ctx); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	// Servers are relative ("/"); match on path only, whatever host the tests target.
	doc.Servers = nil
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("router %s: %w", path, err)
	}
	return &Spec{name: path, router: router}, nil
}

// HTTPClient returns a client whose every response is checked against the
// spec; a response that does not match is returned as an error, failing the step.
func (s *Spec) HTTPClient() *http.Client {
	return &http.Client{Transport: &validatingTransport{spec: s, next: http.DefaultTransport}}
}

type validatingTransport struct {
	spec *Spec
	next http.RoundTripper
}

func (t *validatingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if err := t.spec.ValidateResponse(req, resp); err != nil {
		_ = resp.Body.Close()
		return nil, err
	}
	return resp, nil
}

// ValidateResponse checks resp (status, headers, body) against the operation
// matching req. The body is buffered and restored so callers can still read it.
func (s *Spec) ValidateResponse(req *http.Request, resp *http.Response) error {
	route, pathParams, err := s.router.FindRoute(req)
	if err != nil {
		return fmt.Errorf("%s: no operation for %s %s: %w", s.name, req.Method, req.URL.Path, err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	in := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    req,
			PathParams: pathParams,
			Route:      route,
		},
		Status:  resp.StatusCode,
		Header:  resp.Header,
		Body:    io.NopCloser(bytes.NewReader(body)),
		Options: &openapi3filter.Options{IncludeResponseStatus: true}, // an undocumented status is a mismatch
	}
	if err := openapi3filter.ValidateResponse(req.Context(), in); err != nil {
		return fmt.Errorf("response to %s %s does not match %s: %w", req.Method, req.URL.Path, s.name, err)
	}
	return nil
}
