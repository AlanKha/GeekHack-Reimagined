package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// spec is docs/openapi.yaml, plus which of its operations the tests have used.
var spec = loadSpec("../../../docs/openapi.yaml")

type apiSpec struct {
	doc    *openapi3.T
	router routers.Router

	mu     sync.Mutex
	tested map[string]bool // operationId, once it has succeeded
}

func loadSpec(path string) *apiSpec {
	doc, err := openapi3.NewLoader().LoadFromFile(path)
	if err != nil {
		panic(err)
	}
	doc.Servers = nil // match paths on any host
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		panic(err)
	}
	return &apiSpec{doc: doc, router: router, tested: map[string]bool{}}
}

// validate checks a response against the operation it came from. Requests that
// match no operation must still get the documented Error shape.
func (s *apiSpec) validate(t *testing.T, req *http.Request, res response) {
	t.Helper()
	if len(res.body) > 0 {
		assert.Equal(t, "application/json; charset=utf-8", res.header.Get("Content-Type"))
	}
	route, params, err := s.router.FindRoute(req)
	if err != nil {
		assert.GreaterOrEqual(t, res.status, 400)
		s.validateBody(t, s.doc.Components.Schemas["Error"].Value, res.body)
		return
	}
	err = openapi3filter.ValidateResponse(t.Context(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route},
		Status:                 res.status,
		Header:                 res.header,
		Body:                   io.NopCloser(bytes.NewReader(res.body)),
	})
	assert.NoError(t, err, "%s %s does not match the spec", req.Method, req.URL)

	declared := route.Operation.Responses.Status(res.status)
	if declared == nil {
		require.GreaterOrEqual(t, res.status, 400, "%s %s: undocumented status", req.Method, req.URL)
		declared = route.Operation.Responses.Default()
	}
	if media := declared.Value.Content.Get("application/json"); media != nil {
		s.validateBody(t, media.Schema.Value, res.body)
	} else {
		assert.Empty(t, res.body)
	}
	if res.status < 300 {
		s.mu.Lock()
		s.tested[route.Operation.OperationID] = true
		s.mu.Unlock()
	}
}

func (s *apiSpec) validateBody(t *testing.T, schema *openapi3.Schema, body []byte) {
	t.Helper()
	var v any
	require.NoError(t, json.Unmarshal(body, &v), "body: %s", body)
	assert.NoError(t, schema.VisitJSON(v))
	assert.Empty(t, undeclared(schema, v, "$"), "properties the spec does not mention")
}

// undeclared lists properties the spec does not mention. JSON Schema allows
// those by default, but here they would be drift, or a leak.
func undeclared(schema *openapi3.Schema, v any, path string) (found []string) {
	switch v := v.(type) {
	case []any:
		for _, item := range v {
			found = append(found, undeclared(schema.Items.Value, item, path+"[]")...)
		}
	case map[string]any:
		if schema.AdditionalProperties.Schema != nil {
			return nil
		}
		declared := properties(schema)
		for name, value := range v {
			if p, ok := declared[name]; ok {
				found = append(found, undeclared(p.Value, value, path+"."+name)...)
			} else {
				found = append(found, path+"."+name)
			}
		}
	}
	return found
}

func properties(schema *openapi3.Schema) openapi3.Schemas {
	all := openapi3.Schemas{}
	for name, p := range schema.Properties {
		all[name] = p
	}
	for _, part := range schema.AllOf {
		for name, p := range properties(part.Value) {
			all[name] = p
		}
	}
	return all
}

// untested lists the operations no test has had a success response from. TestMain
// calls it after the whole suite has run.
func (s *apiSpec) untested() []string {
	var missing []string
	for _, path := range s.doc.Paths.Map() {
		for _, op := range path.Operations() {
			if !s.tested[op.OperationID] {
				missing = append(missing, op.OperationID)
			}
		}
	}
	slices.Sort(missing)
	return missing
}

func TestRoutesMatchSpec(t *testing.T) {
	var documented, served []string
	for path, item := range spec.doc.Paths.Map() {
		for method := range item.Operations() {
			documented = append(documented, method+" "+path)
		}
	}
	params := regexp.MustCompile(`:(\w+)`)
	for _, r := range newEnvOn(t, nil, idleStore{}).srv.router.Routes() {
		if len(r.Path) > 5 && r.Path[:5] == "/api/" {
			served = append(served, r.Method+" "+params.ReplaceAllString(r.Path, "{$1}"))
		}
	}
	assert.ElementsMatch(t, documented, served)
}

func TestUndeclaredPropertiesAreFound(t *testing.T) {
	page := spec.doc.Components.Schemas["ThreadPage"].Value
	body := map[string]any{"page": 1, "data": []any{map[string]any{"id": 1, "author": map[string]any{"username": "ann", "email": "x"}}}}
	assert.Equal(t, []string{"$.data[].author.email"}, undeclared(page, body, "$"))
}
