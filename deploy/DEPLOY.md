# Deployment Guide — Reddit Karma Bot

## Prerequisites

Before deploying, have these ready:

| Credential | Where to get it |
|---|---|
| `REDDIT_SESSION_COOKIE` | Browser DevTools → reddit.com cookies → `reddit_session` value |
| `GROQ_API_KEY` | console.groq.com → API Keys → Create Key |
| `TELEGRAM_BOT_TOKEN` | Telegram → @BotFather → /newbot |
| `TELEGRAM_CHAT_ID` | Telegram → @userinfobot → send any message → copy `Id` |

---

## Fresh Deployment on Oracle Cloud Free Tier

### Step 1 — Create Oracle Cloud Account

1. Go to cloud.oracle.com → Sign Up
2. Choose **Always Free** tier
3. A credit card is required for verification but **you will not be charged**

### Step 2 — Create a VM Instance

1. Go to **Compute → Instances → Create Instance**
2. Click **Edit** next to Image and shape:
   - Image: **Ubuntu 22.04**
   - Shape: **Ampere → VM.Standard.A1.Flex** → 1 OCPU, 6 GB RAM
3. Under **Add SSH keys**:
   - Upload your existing public key (`~/.ssh/id_rsa.pub`) or download the generated one
4. Click **Create**
5. Wait ~2 minutes for the instance to become **Running**
6. Copy the **Public IP address** from the instance details page

### Step 3 — SSH into the VM

```bash
ssh ubuntu@<your-vm-public-ip>
```

If you downloaded the Oracle-generated key:
```bash
ssh -i /path/to/downloaded-key.key ubuntu@<your-vm-public-ip>
```

### Step 4 — Clone the repo and build

```bash
# Install dependencies
sudo apt-get update -y
sudo apt-get install -y git wget

# Install Go
wget -q https://go.dev/dl/go1.22.3.linux-arm64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.3.linux-arm64.tar.gz
rm go1.22.3.linux-arm64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
export PATH=$PATH:/usr/local/go/bin

# Clone and build
git clone https://github.com/krisalay/reddit-karma-bot.git ~/reddit-karma-bot
cd ~/reddit-karma-bot
go build -o karma-agent ./cmd/agent/main.go
```

### Step 5 — Create the .env file

```bash
cp ~/reddit-karma-bot/.env.example ~/reddit-karma-bot/.env
nano ~/reddit-karma-bot/.env
```

Fill in all 4 values:
```
REDDIT_SESSION_COOKIE=your_reddit_session_cookie_here
GROQ_API_KEY=your_groq_api_key_here
TELEGRAM_BOT_TOKEN=your_telegram_bot_token_here
TELEGRAM_CHAT_ID=your_telegram_chat_id_here
```

Save and exit: `Ctrl+X` → `Y` → `Enter`

Alternatively, copy the `.env` from your local machine:
```bash
# Run this on your LOCAL machine, not the server
scp reddit-karma-bot/.env ubuntu@<your-vm-ip>:~/reddit-karma-bot/.env
```

### Step 6 — Install and start the systemd service

```bash
cd ~/reddit-karma-bot
sudo cp deploy/reddit-karma-agent.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable reddit-karma-agent   # auto-start on reboot
sudo systemctl start reddit-karma-agent
```

### Step 7 — Verify it's running

```bash
sudo journalctl -u reddit-karma-agent -f
```

You should see:
```
[bot] authorised as your_bot_name
[bot] polling for updates
```

Send `/help` to your Telegram bot to confirm it responds.

---

## Updating the Bot

### Code changes (new features, bug fixes)

On your **local machine**:
```bash
# Make your changes, then:
git add .
git commit -m "your change description"
git push
```

On the **server**:
```bash
cd ~/reddit-karma-bot
git pull
go build -o karma-agent ./cmd/agent/main.go
sudo systemctl restart reddit-karma-agent
sudo journalctl -u reddit-karma-agent -f
```

### Updating the Reddit session cookie (every ~6 months)

When the bot stops responding or logs show auth errors:

1. Open reddit.com in your browser → make sure you're logged in
2. Open DevTools (`F12`) → Application → Cookies → `https://www.reddit.com`
3. Find `reddit_session` → copy the Value

On the **server**:
```bash
nano ~/reddit-karma-bot/.env
# Update REDDIT_SESSION_COOKIE= with the new value
# Save: Ctrl+X → Y → Enter

sudo systemctl restart reddit-karma-agent
```

### Updating environment variables

```bash
nano ~/reddit-karma-bot/.env
# Make your changes
sudo systemctl restart reddit-karma-agent
```

---

## Useful Commands

```bash
# Check service status
sudo systemctl status reddit-karma-agent

# View live logs
sudo journalctl -u reddit-karma-agent -f

# View last 100 log lines
sudo journalctl -u reddit-karma-agent -n 100

# Restart the bot
sudo systemctl restart reddit-karma-agent

# Stop the bot
sudo systemctl stop reddit-karma-agent

# Start the bot
sudo systemctl start reddit-karma-agent

# Check if bot auto-starts on reboot
sudo systemctl is-enabled reddit-karma-agent
```

---

## Troubleshooting

**Bot not responding on Telegram**
```bash
sudo journalctl -u reddit-karma-agent -n 50
```
Look for errors. Common causes:
- Invalid `TELEGRAM_BOT_TOKEN` → regenerate via @BotFather
- Network issue on VM → check Oracle Cloud firewall rules

**Reddit auth errors / karma not updating**
- `reddit_session` cookie has expired → follow "Updating the Reddit session cookie" above

**Groq API errors**
- Check your API key at console.groq.com
- Free tier rate limits: `llama-3.1-8b-instant` (14,400 RPD), `llama-3.3-70b-versatile` (1,000 RPD)

**Bot crashes on startup**
```bash
sudo journalctl -u reddit-karma-agent -n 20
```
Usually a missing or malformed `.env` value.

**After a VM reboot, bot not running**
```bash
sudo systemctl enable reddit-karma-agent   # ensure auto-start is on
sudo systemctl start reddit-karma-agent
```

---

## Monthly Maintenance Checklist

- [ ] Check logs for any recurring errors: `sudo journalctl -u reddit-karma-agent -n 100`
- [ ] Verify bot responds to `/track` in Telegram
- [ ] Every 6 months: refresh `reddit_session` cookie
