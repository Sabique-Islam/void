# Void

**Curiosity-driven offensive security toolkit.** The anti-roadmap.

Browse curated security resources, check your hacking toolchain, run CTF helpers, and use the Cursor skill plugin with Claude Code / Copilot.

> There is no roadmap. Open something. Look at it. Wonder about it.

## Quick start

```bash
# Build
make build

# Where to begin
./bin/void start

# Check your tools (install guidance when missing)
./bin/void tools doctor

# Browse resources
./bin/void resources list --starred
./bin/void resources search web
./bin/void resources open portswigger-academy

# CTF helpers
./bin/void ctf decode "SGVsbG8gV29ybGQ="
./bin/void ctf forensics file challenge.png
./bin/void ctf web headers https://example.com
./bin/void ctf hash identify d41d8cd98f00b204e9800998ecf8427e
```

## Install

```bash
make build
make install   # puts void in $GOPATH/bin or /usr/local/bin

# Bootstrap security tools interactively
make setup
```

## CLI commands

| Command | Description |
|---------|-------------|
| `void start` | Learning path overview |
| `void resources list [category]` | Resource catalog |
| `void resources search <q>` | Search resources |
| `void resources info <id>` | Resource details |
| `void resources open <id>` | Open in browser |
| `void tools doctor` | Check all security CLI tools |
| `void tools check <tool>` | Check one tool + install guide |
| `void tools install <tool>` | Show install instructions |
| `void tools setup-script` | Interactive bootstrap |
| `void ctf decode <s>` | Try common CTF decodings |
| `void ctf hash <file>` | Compute MD5/SHA1/SHA256 |
| `void ctf hash identify <h>` | Guess hash type |
| `void ctf web headers\|cookies <url>` | HTTP analysis |
| `void ctf forensics file\|stego <path>` | File/stego analysis |
| `void ctf crypto xor\|freq` | Crypto helpers |
| `void ctf osint dns\|username` | OSINT helpers |
| `void ctf pwn checksec <bin>` | Binary mitigations |
| `void skill guide` | Agent integration reference |
| `void skill doctor` | Verify Cursor skill installed |

## Cursor / Claude Code / Copilot

The skill lives at `.cursor/skills/void/SKILL.md`.

**Invoke in chat:**
- "use the void skill"
- `/void help with this CTF`
- "void tools doctor"

**Verify:**
```bash
void skill doctor
```

Agents should read the skill and run CLI commands rather than guessing tool names.

## Bash scripts

```bash
chmod +x scripts/*.sh

scripts/check-tool.sh nmap      # check + install guide
scripts/setup-tools.sh          # interactive toolchain setup
scripts/ctf-decode.sh "..."     # decode wrapper
scripts/web-recon.sh https://target  # web recon
```

Missing tools print a boxed message with OS-specific install commands.
