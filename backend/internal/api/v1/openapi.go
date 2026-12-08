package v1

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
)

// The API document is generated from Gin's live route table, so it cannot
// drift away from the handlers. It describes methods, paths, path parameters
// and the envelope every response uses; detailed request bodies stay in the
// handlers, which remain the source of truth for those shapes.

type openAPIParameter struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
	Schema   struct {
		Type string `json:"type"`
	} `json:"schema"`
}

type openAPIOperation struct {
	OperationID string             `json:"operationId"`
	Summary     string             `json:"summary"`
	Tags        []string           `json:"tags"`
	Parameters  []openAPIParameter `json:"parameters,omitempty"`
	Responses   map[string]any     `json:"responses"`
	Security    []map[string]any   `json:"security,omitempty"`
}

type openAPIDocument struct {
	OpenAPI    string                    `json:"openapi"`
	Info       map[string]string         `json:"info"`
	Paths      map[string]map[string]any `json:"paths"`
	Components map[string]map[string]any `json:"components"`
}

var pathParamPattern = regexp.MustCompile(`:[A-Za-z0-9_]+`)

// openAPIPath converts Gin's :param and *wildcard syntax to OpenAPI templates.
func openAPIPath(path string) string {
	path = pathParamPattern.ReplaceAllStringFunc(path, func(m string) string {
		return "{" + strings.TrimPrefix(m, ":") + "}"
	})
	// A catch-all is a single path parameter named "path".
	if i := strings.Index(path, "/*"); i >= 0 {
		path = path[:i] + "/{path}"
	}
	return path
}

// operationIDFromHandler turns a Gin handler name into a stable, readable id.
func operationIDFromHandler(handler string) string {
	name := handler
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSuffix(name, "-fm")
	var b strings.Builder
	upper := false
	for _, r := range name {
		if r == '_' || r == '-' {
			upper = true
			continue
		}
		if upper {
			b.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "operation"
	}
	return strings.ToLower(b.String()[:1]) + b.String()[1:]
}

func openAPITag(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for _, p := range parts {
		if p == "" || p == "api" || p == "v1" || strings.HasPrefix(p, ":") {
			continue
		}
		return p
	}
	return "meta"
}

func openAPISecurity(method, path string) []map[string]any {
	if strings.HasSuffix(path, "/health") || path == "/health" || path == "/metrics" ||
		(method == "GET" && (strings.HasPrefix(path, "/api/v1/challenges") ||
			strings.HasPrefix(path, "/api/v1/competitions") ||
			strings.HasPrefix(path, "/api/v1/community") ||
			strings.HasPrefix(path, "/api/v1/announcements") ||
			strings.HasPrefix(path, "/api/v1/settings"))) {
		return nil
	}
	return []map[string]any{{"cookieAuth": []any{}}, {"bearerAuth": []any{}}}
}

func BuildOpenAPI(routes []gin.RouteInfo) openAPIDocument {
	doc := openAPIDocument{
		OpenAPI: "3.0.3",
		Info: map[string]string{
			"title":       "CTF-OJ API",
			"version":     "1.0.0",
			"description": "Generated from the Gin route table at runtime; handlers are the source of truth.",
		},
		Paths: make(map[string]map[string]any),
		Components: map[string]map[string]any{
			"securitySchemes": {
				"cookieAuth": map[string]any{"type": "apiKey", "in": "cookie", "name": "ctf_oj_access"},
				"bearerAuth": map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"},
			},
			"schemas": {
				"ApiResponse": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"code":    map[string]any{"type": "integer", "description": "0 means success, otherwise a business error code"},
						"data":    map[string]any{"description": "endpoint payload"},
						"message": map[string]any{"type": "string"},
					},
				},
			},
		},
	}

	responseRef := map[string]any{"$ref": "#/components/schemas/ApiResponse"}
	for _, route := range routes {
		path := openAPIPath(route.Path)
		method := strings.ToLower(route.Method)
		if method == "head" || method == "options" {
			continue
		}
		tag := openAPITag(route.Path)
		op := openAPIOperation{
			OperationID: operationIDFromHandler(route.Handler),
			Summary:     route.Handler + " — " + route.Method + " " + path,
			Tags:        []string{tag},
			Responses: map[string]any{
				"200": map[string]any{"description": "ok", "content": map[string]any{
					"application/json": map[string]any{"schema": responseRef},
				}},
				"400": map[string]any{"description": "invalid argument"},
				"401": map[string]any{"description": "unauthorized"},
				"403": map[string]any{"description": "forbidden"},
				"404": map[string]any{"description": "not found"},
				"409": map[string]any{"description": "conflict"},
				"429": map[string]any{"description": "rate limited"},
			},
			Security: openAPISecurity(route.Method, path),
		}
		// Path parameters are read from the converted template, not the raw
		// Gin route, so wildcards and named params are treated uniformly.
		for _, segment := range strings.Split(path, "/") {
			if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
				name := strings.TrimSuffix(strings.TrimPrefix(segment, "{"), "}")
				p := openAPIParameter{Name: name, In: "path", Required: true}
				p.Schema.Type = "string"
				op.Parameters = append(op.Parameters, p)
			}
		}
		if doc.Paths[path] == nil {
			doc.Paths[path] = make(map[string]any)
		}
		doc.Paths[path][method] = op
	}
	return doc
}
