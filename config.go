package main

import (
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	DataDir     string   // sesión de WhatsApp, historial
	WorkDir     string   // directorio de trabajo de Claude (vacío por seguridad)
	Allowed     []string // números autorizados (solo dígitos, con código de país)
	ClaudeBin   string
	ClaudeTools string // herramientas permitidas en modo no interactivo
	APIAddr     string // API local entre el daemon y el servidor MCP
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func LoadConfig() Config {
	home, _ := os.UserHomeDir()
	data := getenv("WA_DATA_DIR", filepath.Join(home, ".whatsapp-claude"))
	var allowed []string
	for _, n := range strings.Split(os.Getenv("WA_ALLOWED"), ",") {
		n = strings.TrimPrefix(strings.TrimSpace(n), "+")
		if n != "" {
			allowed = append(allowed, n)
		}
	}
	return Config{
		DataDir:     data,
		WorkDir:     getenv("WA_WORK_DIR", filepath.Join(data, "workspace")),
		Allowed:     allowed,
		ClaudeBin:   getenv("CLAUDE_BIN", "claude"),
		ClaudeTools: getenv("CLAUDE_ALLOWED_TOOLS", "mcp__whatsapp,WebSearch,WebFetch"),
		APIAddr:     getenv("WA_API_ADDR", "127.0.0.1:8765"),
	}
}

func (c Config) IsAllowed(number string) bool {
	for _, a := range c.Allowed {
		if a == number {
			return true
		}
	}
	return false
}
