// whatsapp-claude: puente entre un número de WhatsApp y Claude Code.
//
//	whatsapp-claude login   vincula el número escaneando un QR
//	whatsapp-claude run     daemon: recibe mensajes, consulta a Claude y responde
//	whatsapp-claude mcp     servidor MCP (stdio) para Claude Code
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: whatsapp-claude login|run|mcp")
		os.Exit(2)
	}
	cfg := LoadConfig()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "login":
		err = login(ctx, cfg)
	case "run":
		err = run(ctx, cfg)
	case "mcp":
		err = RunMCP(cfg)
	default:
		err = fmt.Errorf("comando desconocido: %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func login(ctx context.Context, cfg Config) error {
	wa, err := NewWA(ctx, cfg)
	if err != nil {
		return err
	}
	return wa.Login(ctx)
}

func run(ctx context.Context, cfg Config) error {
	if len(cfg.Allowed) == 0 {
		return fmt.Errorf("define WA_ALLOWED con tu número (ej. 56912345678) para aceptar mensajes")
	}
	wa, err := NewWA(ctx, cfg)
	if err != nil {
		return err
	}
	wa.onMsg = (&Bridge{cfg: cfg, wa: wa}).Handle
	if err := wa.Connect(); err != nil {
		return err
	}
	defer wa.Client.Disconnect()
	srv := &http.Server{Addr: cfg.APIAddr, Handler: apiHandler(wa)}
	go func() { <-ctx.Done(); _ = srv.Close() }()
	fmt.Println("whatsapp-claude activo; API en", cfg.APIAddr, "; autorizados:", cfg.Allowed)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}
