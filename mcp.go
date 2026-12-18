package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var errBadRequest = errors.New("solicitud inválida")

// RunMCP sirve herramientas MCP por stdio y delega en el daemon vía HTTP local.
func RunMCP(cfg Config) error {
	base := "http://" + cfg.APIAddr
	call := func(method, path string, q url.Values, body any) (*mcp.CallToolResult, error) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, base+path+"?"+q.Encode(), rd)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultError("no se pudo contactar al daemon de WhatsApp (¿está corriendo `whatsapp-claude run`?): " + err.Error()), nil
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			return mcp.NewToolResultError(string(data)), nil
		}
		return mcp.NewToolResultText(string(data)), nil
	}
	lim := func(r mcp.CallToolRequest) url.Values {
		return url.Values{"limit": {fmt.Sprint(r.GetInt("limit", 30))}}
	}

	s := server.NewMCPServer("whatsapp", "0.1.0")
	s.AddTool(mcp.NewTool("list_chats",
		mcp.WithDescription("Lista los chats recientes del número de WhatsApp conectado."),
		mcp.WithNumber("limit", mcp.Description("Máximo de chats (por defecto 30)"))),
		func(_ context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return call("GET", "/chats", lim(r), nil)
		})
	s.AddTool(mcp.NewTool("get_messages",
		mcp.WithDescription("Devuelve los últimos mensajes de un chat."),
		mcp.WithString("chat", mcp.Required(), mcp.Description("Número con código de país o JID del chat")),
		mcp.WithNumber("limit", mcp.Description("Máximo de mensajes (por defecto 30)"))),
		func(_ context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chat, err := r.RequireString("chat")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			q := lim(r)
			q.Set("chat", chat)
			return call("GET", "/messages", q, nil)
		})
	s.AddTool(mcp.NewTool("search_messages",
		mcp.WithDescription("Busca texto en el historial guardado de mensajes."),
		mcp.WithString("query", mcp.Required()),
		mcp.WithNumber("limit")),
		func(_ context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			qs, err := r.RequireString("query")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			q := lim(r)
			q.Set("q", qs)
			return call("GET", "/search", q, nil)
		})
	s.AddTool(mcp.NewTool("send_message",
		mcp.WithDescription("Envía un mensaje de texto de WhatsApp desde el número conectado."),
		mcp.WithString("to", mcp.Required(), mcp.Description("Número con código de país o JID")),
		mcp.WithString("text", mcp.Required())),
		func(_ context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			to, err1 := r.RequireString("to")
			text, err2 := r.RequireString("text")
			if err := errors.Join(err1, err2); err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return call("POST", "/send", url.Values{}, map[string]string{"to": to, "text": text})
		})
	return server.ServeStdio(s)
}
