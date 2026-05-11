# passgen

Cryptographically secure password generator. Written in Go.

## Installation
```bash
curl -LO https://github.com/javimosch/passgen/releases/latest/download/passgen-linux-amd64
chmod +x passgen-linux-amd64
sudo mv passgen-linux-amd64 /usr/local/bin/passgen
```

## Usage
```bash
passgen            # 24-char with special chars
passgen 32         # 32-char with special chars
passgen 16 -n      # 16-char alphanumeric only
```
MIT

---

This tool is a plugin for [supercli](https://github.com/javimosch/supercli) — an AI-friendly, config-driven dynamic CLI platform.
