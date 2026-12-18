#!/usr/bin/env bash
# Instala whatsapp-claude en el VPS: compila, instala el binario y crea el servicio systemd.
# Uso: WA_ALLOWED=56912345678 ./deploy/install.sh
set -euo pipefail

[ -n "${WA_ALLOWED:-}" ] || { echo "Define WA_ALLOWED con tu número (solo dígitos, con código de país)"; exit 1; }
cd "$(dirname "$0")/.."
# Si hay un binario precompilado (dist/), se usa; compilar en un VPS de 1 GB es muy lento.
if [ -f dist/whatsapp-claude-linux-amd64 ] && [ "${BUILD:-0}" != 1 ]; then
  BIN=dist/whatsapp-claude-linux-amd64
else
  go build -o whatsapp-claude . && BIN=whatsapp-claude
fi
sudo install -m 0755 "$BIN" /usr/local/bin/whatsapp-claude

CLAUDE_PATH="$(command -v claude)"
sudo tee /etc/systemd/system/whatsapp-claude.service >/dev/null <<UNIT
[Unit]
Description=WhatsApp <-> Claude Code
After=network-online.target
Wants=network-online.target

[Service]
User=$USER
Environment=HOME=$HOME
Environment=WA_ALLOWED=$WA_ALLOWED
Environment=CLAUDE_BIN=$CLAUDE_PATH
Environment=PATH=$(dirname "$CLAUDE_PATH"):/usr/local/bin:/usr/bin:/bin
ExecStart=/usr/local/bin/whatsapp-claude run
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
UNIT
sudo systemctl daemon-reload
echo "Instalado. Siguientes pasos:"
echo "  1) whatsapp-claude login            # escanea el QR con el número del servidor"
echo "  2) claude mcp add whatsapp -- /usr/local/bin/whatsapp-claude mcp"
echo "  3) sudo systemctl enable --now whatsapp-claude"
