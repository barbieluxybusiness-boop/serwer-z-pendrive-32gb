#!/usr/bin/env bash
set -Eeuo pipefail

if [[ ${EUID} -ne 0 ]]; then
  echo "Uruchom instalator jako root: sudo ./scripts/install.sh" >&2
  exit 1
fi

install -d -m 0755 /opt/serwer
install -d -m 0750 /var/lib/serwer
install -d -m 0750 /var/lib/serwer/data
install -d -m 0750 /var/lib/serwer/backups
install -d -m 0755 /etc/serwer

if ! getent group serwer >/dev/null; then
  groupadd --system serwer
fi
if ! id serwer >/dev/null 2>&1; then
  useradd --system --gid serwer --home-dir /var/lib/serwer --shell /usr/sbin/nologin serwer
fi

install -m 0755 serwer /opt/serwer/serwer
install -m 0644 systemd/serwer.service /etc/systemd/system/serwer.service
if [[ ! -f /etc/serwer/server.env ]]; then
  install -m 0640 config/server.env.example /etc/serwer/server.env
fi
chown -R serwer:serwer /var/lib/serwer

systemctl daemon-reload
systemctl enable --now serwer.service
systemctl status serwer.service --no-pager
