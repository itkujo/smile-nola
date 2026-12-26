package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"

	"github.com/itkujo/smile-nola/api/internal/contract"
	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/store"
)

// JSON-RPC error codes. The last two are ours.
const (
	rpcParse        = -32700
	rpcInvalid      = -32600
	rpcNoMethod     = -32601
	rpcBadParams    = -32602
	rpcInternal     = -32603
	rpcAPI          = -32000
	rpcMissingScope = -32003
)

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *rpcError) Error() string { return e.Message }

var protocols = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// mcp is the Model Context Protocol endpoint for AI agents: one JSON-RPC
// message in, one JSON answer out, access tokens only.
func (s *Server) mcp(w http.ResponseWriter, r *http.Request) {
	id := store.NewUUID()
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Request-Id", id)
	if err := s.mcpMessage(w, r, id); err != nil {
		writeError(w, r, id, err)
	}
}

func (s *Server) mcpMessage(w http.ResponseWriter, r *http.Request, requestID string) error {
	if r.Method != http.MethodPost {
		e := fail("method_not_allowed", "%s is not allowed on %s/mcp. Allowed: POST.", r.Method, prefix)
		e.header = map[string]string{"Allow": "POST"}
		return e
	}
	if from, sent := r.Header["Origin"]; sent { // a page on another site may not call this
		u, err := url.Parse(from[0])
		if err != nil || u.Scheme+"://"+u.Host != origin(r) {
			return fail("forbidden", "This endpoint does not accept requests from another origin.")
		}
	}
	who, err := s.identify(r)
	if err != nil {
		return err
	}
	if who.token == nil {
		return fail("unauthorized", "Send Authorization: Bearer <token>.")
	}
	if err := s.count(w.Header(), "token:"+jsonNumber(who.token.ID)); err != nil {
		return err
	}

	refuse := func(code int, message string) error {
		return write(w, http.StatusBadRequest, map[string]any{"jsonrpc": "2.0", "id": nil, "error": rpcError{Code: code, Message: message}})
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil || !json.Valid(body) {
		return refuse(rpcParse, "Body is not valid JSON.")
	}
	var msg map[string]json.RawMessage
	if json.Unmarshal(body, &msg) != nil || string(msg["jsonrpc"]) != `"2.0"` {
		return refuse(rpcInvalid, "Send one JSON-RPC 2.0 message per request (no batches).")
	}
	var method string
	if json.Unmarshal(msg["method"], &method) != nil || msg["id"] == nil {
		if method == "" && msg["result"] == nil && msg["error"] == nil {
			return refuse(rpcInvalid, "Not a JSON-RPC request, notification or response.")
		}
		h := w.Header()
		h.Del("Content-Type")
		w.WriteHeader(http.StatusAccepted) // a notification: nothing to answer
		return nil
	}
	if c := msg["id"][0]; c == '{' || c == '[' || c == 't' || c == 'f' {
		return refuse(rpcInvalid, "Bad request id.")
	}

	answer := map[string]any{"jsonrpc": "2.0", "id": msg["id"]}
	result, err := s.dispatch(method, msg["params"], who, r)
	var rpc *rpcError
	var refused *Error
	switch {
	case err == nil:
		answer["result"] = result
	case errors.As(err, &rpc):
		answer["error"] = rpc
	case errors.As(err, &refused):
		slog.Warn("tool refused", "id", requestID, "code", refused.Code, "message", refused.Message)
		answer["error"] = rpcError{rpcAPI, refused.Message, map[string]any{"code": refused.Code, "status": refused.status()}}
	default:
		slog.Error("tool failed", "id", requestID, "method", method, "err", err)
		answer["error"] = rpcError{Code: rpcInternal, Message: internal(requestID).Message}
	}
	return write(w, http.StatusOK, answer)
}

func jsonNumber(n int64) string { b, _ := json.Marshal(n); return string(b) }

func toolOp(name string) *contract.Op {
	for i := range contract.Ops {
		if contract.Ops[i].ID == name && contract.Ops[i].Agent {
			return &contract.Ops[i]
		}
	}
	return nil
}

func (s *Server) dispatch(method string, params json.RawMessage, who caller, r *http.Request) (any, error) {
	switch method {
	case "initialize":
		var p struct {
			Version string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(params, &p)
		if !slices.Contains(protocols, p.Version) {
			p.Version = protocols[0]
		}
		return map[string]any{
			"protocolVersion": p.Version,
			"capabilities":    map[string]any{"tools": map[string]bool{"listChanged": false}},
			"serverInfo":      map[string]string{"name": "smilenola", "title": "Smile NOLA", "version": "1.0.0"},
			"instructions":    "Smile NOLA's studio data. Tools shown here are the ones this token's scopes allow; a read-only token can look but not change anything.",
		}, nil
	case "ping":
		return struct{}{}, nil
	case "tools/list":
		tools := []contract.Tool{}
		for _, t := range contract.Tools {
			if op := toolOp(t.Name); op != nil && who.can(op.Scope) {
				tools = append(tools, t)
			}
		}
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		return s.callTool(params, who, r)
	}
	return nil, &rpcError{Code: rpcNoMethod, Message: "Method not found: " + method + "."}
}

func (s *Server) callTool(params json.RawMessage, who caller, r *http.Request) (any, error) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if json.Unmarshal(params, &p) != nil || p.Name == "" {
		return nil, &rpcError{Code: rpcBadParams, Message: "tools/call needs a tool name."}
	}
	op := toolOp(p.Name)
	if op == nil {
		return nil, &rpcError{Code: rpcBadParams, Message: "Unknown tool: " + p.Name + "."}
	}
	if !who.can(op.Scope) {
		return nil, &rpcError{rpcMissingScope, lacks(op.Scope).Message, map[string]string{"code": "insufficient_scope", "scope": op.Scope}}
	}
	args := map[string]any{}
	if len(p.Arguments) > 0 && string(p.Arguments) != "null" && json.Unmarshal(p.Arguments, &args) != nil {
		return nil, &rpcError{Code: rpcBadParams, Message: "arguments must be an object."}
	}
	code := s.ops[op.ID]
	if _, issue := code.input(args); issue != nil {
		return nil, &rpcError{rpcBadParams, issue.Message("arguments"), map[string]string{"code": "bad_request"}}
	}
	out, err := code.answer(&call{raw: args, caller: who, r: r, addr: address(r), header: http.Header{}}, "arguments")
	if err != nil {
		return nil, err
	}
	text, err := jsonx.Marshal(out)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"content":           []map[string]string{{"type": "text", "text": string(text)}},
		"structuredContent": out,
		"isError":           false,
	}, nil
}
