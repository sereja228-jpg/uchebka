#!/usr/bin/env bash
set -e
sudo mkdir -p /opt/cluster/bin /var/lib/controller /etc/controller
sudo cp bin/controller /opt/cluster/bin/
sudo cp examples/nodes.json /etc/controller/nodes.json

cat <<'EOF' | sudo tee /etc/systemd/system/controller.service
[Unit]
Description=Cluster Controller
After=network.target

[Service]
User=root
ExecStart=/opt/cluster/bin/controller
Environment=NODES_FILE=/etc/controller/nodes.json
Environment=STATE_FILE=/var/lib/controller/state.json
Restart=always
RestartSec=2

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable controller
sudo systemctl start controller
