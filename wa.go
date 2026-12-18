package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

type WA struct {
	cfg    Config
	Client *whatsmeow.Client
	Store  *Store
	onMsg  func(Message)
}

func NewWA(ctx context.Context, cfg Config) (*WA, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, err
	}
	st, err := OpenStore(filepath.Join(cfg.DataDir, "messages.db"))
	if err != nil {
		return nil, err
	}
	container, err := sqlstore.New(ctx, "sqlite",
		"file:"+filepath.Join(cfg.DataDir, "session.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
		waLog.Stdout("DB", "WARN", true))
	if err != nil {
		return nil, err
	}
	dev, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, err
	}
	w := &WA{cfg: cfg, Store: st}
	w.Client = whatsmeow.NewClient(dev, waLog.Stdout("WA", "WARN", true))
	w.Client.AddEventHandler(w.handle)
	return w, nil
}

// Login vincula este servidor al número de WhatsApp escaneando un QR.
func (w *WA) Login(ctx context.Context) error {
	if w.Client.Store.ID != nil {
		fmt.Println("Ya está vinculado como", w.Client.Store.ID)
		return nil
	}
	qrChan, _ := w.Client.GetQRChannel(ctx)
	if err := w.Client.Connect(); err != nil {
		return err
	}
	for evt := range qrChan {
		switch evt.Event {
		case "code":
			fmt.Println("\nEscanea este QR en WhatsApp > Dispositivos vinculados > Vincular un dispositivo:")
			qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
		case "success":
			fmt.Println("Vinculado correctamente.")
			time.Sleep(3 * time.Second) // deja terminar la sincronización inicial
			w.Client.Disconnect()
			return nil
		default:
			if evt.Error != nil {
				return evt.Error
			}
			fmt.Println("Evento QR:", evt.Event)
		}
	}
	return fmt.Errorf("el QR expiró, vuelve a ejecutar login")
}

func (w *WA) Connect() error {
	if w.Client.Store.ID == nil {
		return fmt.Errorf("no vinculado: ejecuta primero `whatsapp-claude login`")
	}
	return w.Client.Connect()
}

func (w *WA) handle(evt any) {
	switch v := evt.(type) {
	case *events.Message:
		text := v.Message.GetConversation()
		if text == "" {
			text = v.Message.GetExtendedTextMessage().GetText()
		}
		if text == "" {
			return
		}
		m := Message{
			ID:        v.Info.ID,
			Chat:      v.Info.Chat.ToNonAD().String(),
			Sender:    v.Info.Sender.ToNonAD().String(),
			Text:      text,
			FromMe:    v.Info.IsFromMe,
			Timestamp: v.Info.Timestamp,
		}
		if err := w.Store.Save(m); err != nil {
			fmt.Fprintln(os.Stderr, "error guardando mensaje:", err)
		}
		if w.onMsg != nil && !m.FromMe && !v.Info.IsGroup {
			go w.onMsg(m)
		}
	}
}

// ParseJID acepta un número (+56912345678) o un JID completo.
func ParseJID(s string) (types.JID, error) {
	if strings.Contains(s, "@") {
		return types.ParseJID(s)
	}
	return types.NewJID(strings.TrimPrefix(strings.TrimSpace(s), "+"), types.DefaultUserServer), nil
}

func (w *WA) SendText(ctx context.Context, to, text string) error {
	jid, err := ParseJID(to)
	if err != nil {
		return err
	}
	resp, err := w.Client.SendMessage(ctx, jid, &waE2E.Message{Conversation: proto.String(text)})
	if err != nil {
		return err
	}
	return w.Store.Save(Message{ID: resp.ID, Chat: jid.String(), Sender: w.Client.Store.ID.ToNonAD().String(),
		Text: text, FromMe: true, Timestamp: resp.Timestamp})
}
