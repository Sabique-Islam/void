# Void CLI Tools Reference

`void tools list` | `void tools doctor` | `void tools install <id>`

## Categories

**recon:** nmap, masscan, rustscan, subfinder, amass, httpx, nuclei, katana, theHarvester, sherlock

**web:** ffuf, gobuster, feroxbuster, sqlmap, nikto, wpscan, dalfox, arjun, curl, jq, mitmproxy, testssl.sh, wafw00f, commix

**passwords:** hashcat, john, hydra

**network:** wireshark, tcpdump, nc, socat, sslscan

**forensics:** binwalk, exiftool, steghide, foremost, strings, file, xxd, volatility

**reversing:** r2, objdump

**pwn:** gdb, checksec, ropper, one_gadget, pwntools

**crypto:** openssl, sage, RsaCtfTool

**ad:** impacket, enum4linux, smbclient, nxc, bloodhound, Responder

**general:** python3, go, git, docker, tmux

## Install patterns

| OS | Command |
|----|---------|
| macOS | brew install \<tool\> |
| Debian | sudo apt install \<tool\> |
| Arch | sudo pacman -S \<tool\> |
| Go | go install github.com/.../@latest |
| Python | pip install \<tool\> |

## Bootstrap

```bash
void tools setup-script
make setup
scripts/setup-tools.sh
scripts/check-tool.sh nmap
```

## ProjectDiscovery stack

```bash
go install github.com/projectdiscovery/httpx/cmd/httpx@latest
go install github.com/projectdiscovery/nuclei/v3/cmd/nuclei@latest
go install github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest
go install github.com/ffuf/ffuf/v2@latest
```

## Scripts

| Script | Purpose |
|--------|---------|
| scripts/ctf-decode.sh | Multi-format decode |
| scripts/web-recon.sh | Web recon wrapper |
| scripts/check-tool.sh | Install guidance |
| scripts/setup-tools.sh | Toolchain bootstrap |
