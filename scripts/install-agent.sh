#!/usr/bin/env bash
set -e
sudo mkdir -p /opt/cluster/bin
sudo cp bin/agent /opt/cluster/bin/
sudo cp bin/payload /opt/cluster/bin/

cat <<'EOF' | sudo tee /etc/systemd/system/agent.service
[Unit]
Description=Cluster Agent
After=network.target

[Service]
User=root
ExecStart=/opt/cluster/bin/agent
Restart=always
RestartSec=2
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable agent
sudo systemctl start agent
