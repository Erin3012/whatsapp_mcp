# whatsapp-claude

Puente entre un **número de WhatsApp dedicado** y **Claude Code**. Le escribes al número
desde tu WhatsApp personal y Claude Code te responde. Además expone herramientas MCP
(listar chats, leer, buscar y enviar mensajes).

Usa [whatsmeow](https://github.com/tulir/whatsmeow) (cliente no oficial de WhatsApp Web,
como un "dispositivo vinculado"). Aviso: WhatsApp puede bloquear números con uso
automatizado agresivo; por eso se recomienda un número aparte y no enviar mensajes masivos.

## Piezas

- `whatsapp-claude login`: vincula el número escaneando un QR.
- `whatsapp-claude run`: daemon. Solo atiende mensajes directos de los números en
  `WA_ALLOWED`; cada mensaje se envía a `claude -p` (la conversación se mantiene con
  `--resume`) y la respuesta vuelve por WhatsApp. Escribe `/nuevo` para reiniciar la conversación.
- `whatsapp-claude mcp`: servidor MCP por stdio que habla con el daemon por una API local
  (127.0.0.1) y le da a Claude las herramientas `list_chats`, `get_messages`,
  `search_messages` y `send_message`.

## Instalación en el VPS

Requisitos: Go, git y Claude Code con la sesión ya iniciada (`claude`).

```
git clone https://github.com/Erin3012/whatsapp_mcp && cd whatsapp_mcp
WA_ALLOWED=56912345678 ./deploy/install.sh     # tu número personal, sin +
whatsapp-claude login                          # escanea el QR con el número del servidor
claude mcp add whatsapp -- /usr/local/bin/whatsapp-claude mcp
sudo systemctl enable --now whatsapp-claude
journalctl -u whatsapp-claude -f               # logs
```

## Configuración (variables de entorno)

| Variable | Por defecto | Uso |
|---|---|---|
| `WA_ALLOWED` | (obligatoria) | Números autorizados, separados por coma |
| `WA_DATA_DIR` | `~/.whatsapp-claude` | Sesión de WhatsApp e historial |
| `WA_WORK_DIR` | `<data>/workspace` | Carpeta de trabajo de Claude (vacía) |
| `CLAUDE_BIN` | `claude` | Ruta a Claude Code |
| `CLAUDE_ALLOWED_TOOLS` | `mcp__whatsapp,WebSearch,WebFetch` | Herramientas permitidas sin preguntar |
| `WA_API_ADDR` | `127.0.0.1:8765` | API local daemon ↔ MCP |

## Seguridad

- Solo los números en `WA_ALLOWED` pueden hablar con Claude; el resto se ignora.
- En modo no interactivo Claude solo puede usar las herramientas de `CLAUDE_ALLOWED_TOOLS`;
  no tiene acceso a shell ni a edición de archivos. Amplíalo con cuidado: quien tenga tu
  teléfono podría escribirle.
- `~/.whatsapp-claude` contiene la sesión de WhatsApp: protégela (permisos 0700).
