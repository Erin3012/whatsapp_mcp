package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Bridge recibe mensajes de números autorizados, se los pasa a Claude Code
// en modo no interactivo (`claude -p`) y responde por WhatsApp.
type Bridge struct {
	cfg Config
	wa  *WA
	mu  sync.Map // un chat a la vez: chat -> *sync.Mutex
}

type claudeResult struct {
	Result    string `json:"result"`
	SessionID string `json:"session_id"`
	IsError   bool   `json:"is_error"`
}

func (b *Bridge) lock(chat string) *sync.Mutex {
	m, _ := b.mu.LoadOrStore(chat, &sync.Mutex{})
	return m.(*sync.Mutex)
}

func (b *Bridge) Handle(m Message) {
	number := strings.SplitN(m.Sender, "@", 2)[0]
	if !b.cfg.IsAllowed(number) {
		return // se ignora a cualquiera que no esté en la lista blanca
	}
	l := b.lock(m.Chat)
	l.Lock()
	defer l.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if strings.EqualFold(strings.TrimSpace(m.Text), "/nuevo") {
		_ = b.wa.Store.ResetSession(m.Chat)
		_ = b.wa.SendText(ctx, m.Chat, "Conversación reiniciada.")
		return
	}

	reply, err := b.askClaude(ctx, m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error de Claude:", err)
		reply = "Hubo un error al consultar a Claude. Revisa los logs del servidor."
	}
	if err := b.wa.SendText(ctx, m.Chat, reply); err != nil {
		fmt.Fprintln(os.Stderr, "error enviando respuesta:", err)
	}
}

func (b *Bridge) askClaude(ctx context.Context, m Message) (string, error) {
	if err := os.MkdirAll(b.cfg.WorkDir, 0o700); err != nil {
		return "", err
	}
	args := []string{"-p", m.Text, "--output-format", "json", "--allowedTools", b.cfg.ClaudeTools}
	if id := b.wa.Store.SessionID(m.Chat); id != "" {
		args = append(args, "--resume", id)
	}
	cmd := exec.CommandContext(ctx, b.cfg.ClaudeBin, args...)
	cmd.Dir = b.cfg.WorkDir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(errb.String()))
	}
	var res claudeResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		return "", fmt.Errorf("respuesta no válida: %w", err)
	}
	if res.SessionID != "" {
		_ = b.wa.Store.SetSessionID(m.Chat, res.SessionID)
	}
	if res.IsError || strings.TrimSpace(res.Result) == "" {
		return "", fmt.Errorf("Claude devolvió un error o respuesta vacía")
	}
	return res.Result, nil
}
