package v1

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestOpenAPIPath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"/api/v1/challenges/:id", "/api/v1/challenges/{id}"},
		{"/api/v1/challenges/:id/sources/*path", "/api/v1/challenges/{id}/sources/{path}"},
		{"/api/v1/challenges", "/api/v1/challenges"},
	}
	for _, tc := range cases {
		if got := openAPIPath(tc.in); got != tc.want {
			t.Errorf("openAPIPath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestOperationIDFromHandler(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"github.com/ctf-oj/backend/internal/api/v1.(*ChallengeHandler).List-fm", "list"},
		{"main.Handler", "handler"},
		{"", "operation"},
	}
	for _, tc := range cases {
		if got := operationIDFromHandler(tc.in); got != tc.want {
			t.Errorf("operationIDFromHandler(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildOpenAPIFromRouteTable(t *testing.T) {
	routes := []gin.RouteInfo{
		{Method: "GET", Path: "/api/v1/challenges/:id", Handler: "v1.(*ChallengeHandler).Get-fm"},
		{Method: "POST", Path: "/api/v1/challenges/:id/submit", Handler: "v1.(*ChallengeHandler).Submit-fm"},
		{Method: "OPTIONS", Path: "/api/v1/challenges", Handler: "cors"},
	}
	doc := BuildOpenAPI(routes)
	if doc.OpenAPI != "3.0.3" {
		t.Fatalf("openapi version = %q", doc.OpenAPI)
	}
	if len(doc.Paths) != 2 {
		t.Fatalf("paths = %d, want 2 (OPTIONS must be skipped)", len(doc.Paths))
	}
	ops, ok := doc.Paths["/api/v1/challenges/{id}"]
	if !ok {
		t.Fatal("converted path missing from document")
	}
	op, ok := ops["get"].(openAPIOperation)
	if !ok {
		t.Fatal("operation is not an openAPIOperation")
	}
	if op.OperationID != "get" {
		t.Errorf("operationId = %q", op.OperationID)
	}
	if len(op.Parameters) != 1 || op.Parameters[0].Name != "id" || op.Parameters[0].In != "path" {
		t.Errorf("path parameters = %+v", op.Parameters)
	}
	if len(op.Tags) == 0 || op.Tags[0] != "challenges" {
		t.Errorf("tags = %+v", op.Tags)
	}
	if _, ok := op.Responses["200"]; !ok {
		t.Error("200 response missing")
	}
	if _, ok := doc.Components["securitySchemes"]["bearerAuth"]; !ok {
		t.Error("bearerAuth security scheme missing")
	}
}
