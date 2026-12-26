// Package contract is the public API as documented: openapi.json and the MCP
// tool list. The server builds its routes from these files, so what is
// documented and what runs cannot drift apart.
package contract

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

//go:embed openapi.json
var openAPI []byte

//go:embed tools.json
var tools []byte

const placeholder = `"https://SITE/api/v1"`

// Op is one documented operation.
type Op struct {
	ID, Method, Path string
	Scope            string // "" is public, "any" is any credential
	Status           int
	ContentType      string // of a successful answer
	Multipart        bool
	Agent            bool // offered to AI agents over MCP
}

// Tool is an operation as an MCP client sees it.
type Tool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations json.RawMessage `json:"annotations"`
}

// Ops lists every operation; Tools every MCP tool; Scopes every token scope in display order.
var (
	Ops    = loadOps()
	Tools  = decode[[]Tool](tools)
	Scopes = loadScopes()
)

func decode[T any](b []byte) (v T) {
	if err := json.Unmarshal(b, &v); err != nil {
		panic("API contract: " + err.Error())
	}
	return v
}

func loadOps() []Op {
	type content = map[string]json.RawMessage
	doc := decode[struct {
		Paths map[string]map[string]struct {
			ID      string `json:"operationId"`
			Scope   string `json:"x-scope"`
			Agent   bool   `json:"x-agent"`
			Request struct {
				Content content `json:"content"`
			} `json:"requestBody"`
			Responses map[string]struct {
				Content content `json:"content"`
			} `json:"responses"`
		} `json:"paths"`
	}](openAPI)
	ops := []Op{}
	for path, methods := range doc.Paths {
		for method, o := range methods {
			op := Op{ID: o.ID, Method: strings.ToUpper(method), Path: path, Scope: o.Scope, Agent: o.Agent}
			_, op.Multipart = o.Request.Content["multipart/form-data"]
			for code, r := range o.Responses {
				if n, _ := strconv.Atoi(code); n >= 200 && n < 300 {
					op.Status = n
					for ct := range r.Content {
						op.ContentType = ct
					}
				}
			}
			ops = append(ops, op)
		}
	}
	slices.SortFunc(ops, func(a, b Op) int { return strings.Compare(a.ID, b.ID) })
	return ops
}

func loadScopes() []string {
	// Token-decoded because display order matters.
	doc := decode[struct {
		Components struct {
			Schemes map[string]struct {
				Scopes json.RawMessage `json:"x-scopes"`
			} `json:"securitySchemes"`
		} `json:"components"`
	}](openAPI)
	dec := json.NewDecoder(bytes.NewReader(doc.Components.Schemes["bearerAuth"].Scopes))
	out := []string{}
	for i := 0; ; i++ {
		t, err := dec.Token()
		if err != nil {
			return out
		}
		if s, ok := t.(string); ok && i%2 == 1 {
			out = append(out, s)
		}
	}
}

// OpenAPI is the document with this site's address filled in.
func OpenAPI(server string) json.RawMessage {
	url, _ := json.Marshal(server)
	var b bytes.Buffer
	if err := json.Compact(&b, bytes.Replace(openAPI, []byte(placeholder), url, 1)); err != nil {
		panic("API contract: " + err.Error())
	}
	return b.Bytes()
}
