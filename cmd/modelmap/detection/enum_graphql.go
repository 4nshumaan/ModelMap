package detection

import (
	"encoding/json"
	"net/http"
)

// A GraphQL "introspection" query asks the server to describe its own schema:
// the names of every query and mutation it supports. If the server answers,
// introspection is enabled and we learn the whole attack surface for free.
// Queries read data; mutations change it, so mutations matter most.
const graphqlIntrospection = `{"query":"{__schema{queryType{name fields{name}} mutationType{name fields{name}}}}"}`

// EnumerateGraphQL finds the GraphQL endpoint under base (trying the usual
// paths) and, if introspection is on, lists its queries and mutations.
func EnumerateGraphQL(client *http.Client, base string) Finding {
	var f Finding
	f.Service = "GraphQL"
	f.Base = base

	// Find the endpoint the same way ScanGraphQL does.
	endpoint := ""
	for _, path := range graphqlPaths {
		probe := httpDo(client, "POST", base+path, nil, graphqlProbe)
		if probe != nil && looksLikeGraphQL(probe.body) {
			endpoint = base + path
			break
		}
	}
	if endpoint == "" {
		f.Notes = append(f.Notes, "no GraphQL endpoint answered")
		return f
	}
	f.Base = endpoint

	// Ask the endpoint to describe itself.
	response := httpDo(client, "POST", endpoint, nil, graphqlIntrospection)
	if response == nil {
		f.Notes = append(f.Notes, "no response to the introspection query")
		return f
	}

	var parsed struct {
		Data struct {
			Schema struct {
				QueryType    graphqlType `json:"queryType"`
				MutationType graphqlType `json:"mutationType"`
			} `json:"__schema"`
		} `json:"data"`
		Errors json.RawMessage `json:"errors"`
	}
	if json.Unmarshal([]byte(response.body), &parsed) != nil {
		f.Notes = append(f.Notes, "introspection response was not JSON")
		return f
	}

	queries := parsed.Data.Schema.QueryType.Fields
	mutations := parsed.Data.Schema.MutationType.Fields
	if len(queries) == 0 && len(mutations) == 0 {
		f.Notes = append(f.Notes, "introspection appears disabled (no schema returned)")
		if len(parsed.Errors) > 0 {
			f.Notes = append(f.Notes, "server errors: "+string(parsed.Errors))
		}
		return f
	}

	f.Compromise = append(f.Compromise, "introspection is enabled: the full schema (every query and mutation) is readable")
	for _, q := range queries {
		f.addItem("query "+q.Name, endpoint)
	}
	for _, m := range mutations {
		// Mutations change state, so they're the interesting write surface.
		f.addItem("mutation "+m.Name+" (write)", endpoint)
	}
	return f
}

// graphqlType is one side of the schema (the query type or the mutation type)
// with the list of operation names it exposes.
type graphqlType struct {
	Name   string `json:"name"`
	Fields []struct {
		Name string `json:"name"`
	} `json:"fields"`
}
