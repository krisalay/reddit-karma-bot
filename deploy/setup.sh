#!/bin/bash
# Run this script on a fresh Oracle Cloud Ubuntu 22.04 ARM instance
# Usage: bash setup.sh

set -e

echo "==> Updating system..."
sudo apt-get update -y && sudo apt-get upgrade -y

echo "==> Installing Go 1.22..."
wget -q https://go.dev/dl/go1.22.3.linux-arm64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.3.linux-arm64.tar.gz
rm go1.22.3.linux-arm64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
export PATH=$PATH:/usr/local/go/bin

echo "==> Installing git..."
sudo apt-get install -y git

echo "==> Cloning repo..."
git clone https://github.com/yourusername/reddit-karma-agent.git ~/reddit-karma-agent
cd ~/reddit-karma-agent

echo "==> Building binary..."
go build -o karma-agent ./cmd/agent/main.go

echo "==> Installing systemd service..."
sudo cp deploy/reddit-karma-agent.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable reddit-karma-agent

echo ""
echo "✅ Setup complete!"
echo ""
echo "Next steps:"
echo "  1. Copy your .env file:  scp .env user@<server-ip>:~/reddit-karma-agent/.env"
echo "  2. Start the service:    sudo systemctl start reddit-karma-agent"
echo "  3. Check logs:           sudo journalctl -u reddit-karma-agent -f"
