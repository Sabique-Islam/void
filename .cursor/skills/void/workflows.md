# Void Workflows — Detailed Playbooks

## Web: IDOR / Broken Access Control

1. Map endpoints in DevTools Network tab
2. Note IDs in URLs, JSON bodies, cookies, sessionStorage
3. Change `?id=1` → `?id=2` — same session, different object?
4. `void ctf web headers <api-endpoint>`
5. Read JS bundle for hardcoded answers / client-side auth
6. Reference: owasp-top10, portswigger-academy, hackerone-hacktivity

## Web: SQL Injection

1. `void tools check sqlmap`
2. Test inputs: `'`, `"`, `' OR '1'='1`, time delays
3. sqlmap with authorization only
4. Understand: unsanitized input → query concatenation
5. Reference: portswigger-academy, payloads-all-the-things

## Web: XSS

1. Find reflection points in params, headers, paths
2. `<script>alert(1)</script>`, event handlers, SVG payloads
3. `void tools check dalfox`
4. Reference: portswigger-academy, hacktricks

## Forensics: Unknown file

```bash
void ctf forensics file challenge.bin
file challenge.bin
xxd -l 256 challenge.bin
strings -n 6 challenge.bin
exiftool challenge.bin
binwalk challenge.bin
foremost -i challenge.bin
void ctf decode "<suspicious_string>"
```

## Stego: Image challenge

```bash
void ctf forensics stego image.png
exiftool image.png
steghide info image.png
zsteg image.png
binwalk -e image.png
void resources open aperisolve
```

## Crypto: Unknown cipher

1. `void ctf crypto freq "<text>"`
2. `void ctf decode "<encoded>"`
3. RSA, XOR, AES modes, classic ciphers
4. `void resources open cryptohack`
5. SageMath: `void tools check sage`

## Pwn: Basic buffer overflow

1. `void ctf pwn checksec ./vuln`
2. `void tools check gdb pwntools`
3. Crash → offset → control EIP/RIP → shellcode/ROP
4. Reference: exploit-education, nightmare-pwn, pwn-college

## Reversing: Unknown binary

1. `file`, `strings`, `checksec`
2. Ghidra or r2
3. crackmes.one for practice

## OSINT: Username

```bash
void ctf osint username targetuser
void resources open osint-framework
```

## Hash cracking

```bash
void ctf hash identify <hash>
hashcat -m <mode> hash.txt wordlist.txt
john --wordlist=rockyou.txt hash.txt
```

## Agent-assisted recon (authorized)

1. Agent maps endpoints, reads JS (breadth)
2. Human validates, tests auth (depth)
3. `void tools check nuclei httpx katana`

## Writeup template

```markdown
## Summary
## Root cause (developer assumption that was wrong)
## Steps to reproduce
## Fix (server-side check needed)
```
