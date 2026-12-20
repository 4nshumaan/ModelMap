package detection

import (
	"net/http"
	"strings"
)

// The usual paths a GraphQL API is served on. We try each one.
var graphqlPaths = []string{"/graphql", "/v1/graphql", "/api/graphql", "/query", "/graphql/v1"}

// A GraphQL server is identified by sending it the smallest valid query there
// is: "{__typename}" asks for the name of the root query type. Every GraphQL
// server understands this; nothing else does. We send it as a POST with a JSON
// body, which is how GraphQL-over-HTTP works.
const graphqlProbe = `{"query":"{__typename}"}`

// ScanGraphQL checks one address (like "http://10.0.0.5:8080") and returns the
// paths that answer like a GraphQL endpoint. httpDo already sets the JSON
// Content-Type for us because we pass a JSON body.
func ScanGraphQL(client *http.Client, address string) []string {
	found := []string{}
	for _, path := range graphqlPaths {
		response := httpDo(client, "POST", address+path, nil, graphqlProbe)
		if response != nil && looksLikeGraphQL(response.body) {
			found = append(found, "GraphQL at "+path)
		}
	}
	return found
}

// looksLikeGraphQL is true only for the kind of JSON a GraphQL server returns
// to our probe. There are two valid shapes, and both are proof of GraphQL:
//
//	success:  {"data":{"__typename":"Query"}}
//	error:    {"errors":[{"message":"..."}]}
//
// A non-GraphQL server returns HTML, a plain error, or nothing, so it matches
// neither shape.
func looksLikeGraphQL(body string) bool {
	hasData := strings.Contains(body, `"data"`) && strings.Contains(body, "__typename")
	hasErrors := strings.Contains(body, `"errors"`) && strings.Contains(body, `"message"`)
	return hasData || hasErrors
}
