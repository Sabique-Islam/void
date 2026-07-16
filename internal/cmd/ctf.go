package cmd

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/Sabique-Islam/void/internal/ui"
)

var ctfCmd = &cobra.Command{
	Use:   "ctf",
	Short: "CTF and vulnerability helper commands",
	Long:  "Decode, analyze, recon — helpers for capture-the-flag and security testing.",
}

// ─── decode ───
var ctfDecodeCmd = &cobra.Command{
	Use:   "decode <string>",
	Short: "Try common CTF decodings on a string",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		input := args[0]
		ui.Title("Decode Attempts")
		fmt.Printf("Input: %s\n\n", input)

		tryBase64(input)
		tryHex(input)
		tryROT(input)
		tryURL(input)
		tryBinary(input)
	},
}

func tryBase64(s string) {
	for _, enc := range []struct {
		name string
		fn   func(string) ([]byte, error)
	}{
		{"base64 std", func(x string) ([]byte, error) { return base64.StdEncoding.DecodeString(x) }},
		{"base64 url", func(x string) ([]byte, error) { return base64.URLEncoding.DecodeString(x) }},
		{"base64 raw", func(x string) ([]byte, error) { return base64.RawStdEncoding.DecodeString(x) }},
	} {
		out, err := enc.fn(s)
		if err == nil && isPrintable(string(out)) {
			fmt.Printf("  %s✓ %s:%s %q\n", ui.Green, enc.name, ui.Reset, string(out))
		}
	}
}

func tryHex(s string) {
	clean := strings.ReplaceAll(s, " ", "")
	clean = strings.ReplaceAll(clean, "0x", "")
	if len(clean)%2 != 0 {
		return
	}
	out, err := hex.DecodeString(clean)
	if err == nil && isPrintable(string(out)) {
		fmt.Printf("  %s✓ hex:%s %q\n", ui.Green, ui.Reset, string(out))
	}
}

func tryROT(s string) {
	for rot := 1; rot <= 25; rot++ {
		out := rotN(s, rot)
		if looksLikeEnglish(out) {
			fmt.Printf("  %s? ROT%d:%s %q\n", ui.Yellow, rot, ui.Reset, out)
		}
	}
}

func rotN(s string, n int) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return 'a' + (r-'a'+rune(n))%26
		}
		if r >= 'A' && r <= 'Z' {
			return 'A' + (r-'A'+rune(n))%26
		}
		return r
	}, s)
}

func tryURL(s string) {
	if strings.Contains(s, "%") {
		out := urlDecode(s)
		if out != s {
			fmt.Printf("  %s✓ url-decode:%s %q\n", ui.Green, ui.Reset, out)
		}
	}
}

func urlDecode(s string) string {
	r := strings.NewReplacer("%20", " ", "%2F", "/", "%3D", "=", "%2B", "+")
	return r.Replace(s)
}

func tryBinary(s string) {
	bits := strings.ReplaceAll(s, " ", "")
	if !regexp.MustCompile(`^[01]+$`).MatchString(bits) {
		return
	}
	if len(bits)%8 != 0 {
		return
	}
	var out []byte
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b = b<<1 | (bits[i+j] - '0')
		}
		out = append(out, b)
	}
	if isPrintable(string(out)) {
		fmt.Printf("  %s✓ binary:%s %q\n", ui.Green, ui.Reset, string(out))
	}
}

func isPrintable(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		if !unicode.IsPrint(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}

func looksLikeEnglish(s string) bool {
	common := []string{"the", "flag", "and", "you", "hello", "ctf", "password", "secret"}
	lower := strings.ToLower(s)
	for _, w := range common {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// ─── hash ───
var ctfHashCmd = &cobra.Command{
	Use:   "hash [file]",
	Short: "Compute or identify hashes",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			ui.Info("Usage: void ctf hash <file>  OR  void ctf hash --identify <hash>")
			return
		}
		path := args[0]
		data, err := os.ReadFile(path)
		if err != nil {
			exitErr("read file", err)
		}
		ui.Title("Hashes: " + filepath.Base(path))
		fmt.Printf("  MD5:    %s\n", hex.EncodeToString(md5Sum(data)))
		fmt.Printf("  SHA1:   %s\n", hex.EncodeToString(sha1Sum(data)))
		fmt.Printf("  SHA256: %s\n", hex.EncodeToString(sha256Sum(data)))
	},
}

var ctfHashIdentifyCmd = &cobra.Command{
	Use:   "identify <hash>",
	Short: "Guess hash type by length and charset",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		h := args[0]
		ui.Title("Hash Identification")
		lengths := map[int][]string{
			32:  {"MD5", "NTLM", "MD4"},
			40:  {"SHA-1", "RIPEMD-160"},
			56:  {"SHA-224", "SHA3-224"},
			64:  {"SHA-256", "SHA3-256", "BLAKE2s"},
			96:  {"SHA-384", "SHA3-384"},
			128: {"SHA-512", "SHA3-512", "BLAKE2b"},
		}
		if types, ok := lengths[len(h)]; ok {
			for _, t := range types {
				fmt.Printf("  Possible: %s (length %d)\n", t, len(h))
			}
		} else {
			ui.Warn(fmt.Sprintf("Unusual length: %d — might be encoded, not hashed", len(h)))
		}
		ui.Info("Try: hashcat -m <mode> or john --format=<format>")
		ui.Info("Online: void resources open cyberchef")
	},
}

func md5Sum(data []byte) []byte {
	h := md5.Sum(data)
	return h[:]
}
func sha1Sum(data []byte) []byte {
	h := sha1.Sum(data)
	return h[:]
}
func sha256Sum(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

// ─── web subcommands ───
var ctfWebCmd = &cobra.Command{
	Use:   "web",
	Short: "Web security helpers",
}

var ctfWebHeadersCmd = &cobra.Command{
	Use:   "headers <url>",
	Short: "Fetch and analyze HTTP response headers",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		if !strings.HasPrefix(url, "http") {
			url = "https://" + url
		}
		resp, err := http.Get(url)
		if err != nil {
			exitErr("fetch", err)
		}
		defer resp.Body.Close()
		ui.Title("HTTP Analysis: " + url)
		fmt.Printf("Status: %s\n\n", resp.Status)
		fmt.Printf("%sHeaders:%s\n", ui.Bold, ui.Reset)
		securityHeaders := map[string]bool{
			"strict-transport-security": true, "content-security-policy": true,
			"x-frame-options": true, "x-content-type-options": true,
			"permissions-policy": true, "referrer-policy": true,
		}
		for k, vals := range resp.Header {
			marker := ""
			if securityHeaders[strings.ToLower(k)] {
				marker = ui.Green + " [security]" + ui.Reset
			}
			fmt.Printf("  %s: %s%s\n", k, strings.Join(vals, ", "), marker)
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		if len(body) > 0 {
			fmt.Printf("\n%sBody preview (512 bytes):%s\n%s\n", ui.Dim, ui.Reset, string(body))
		}
	},
}

var ctfWebCookiesCmd = &cobra.Command{
	Use:   "cookies <url>",
	Short: "Show Set-Cookie headers from a URL",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		if !strings.HasPrefix(url, "http") {
			url = "https://" + url
		}
		resp, err := http.Get(url)
		if err != nil {
			exitErr("fetch", err)
		}
		defer resp.Body.Close()
		ui.Title("Cookies: " + url)
		cookies := resp.Header["Set-Cookie"]
		if len(cookies) == 0 {
			ui.Warn("No Set-Cookie headers found")
			return
		}
		for _, c := range cookies {
			fmt.Printf("  %s\n", c)
			if !strings.Contains(strings.ToLower(c), "httponly") {
				ui.Warn("  Missing HttpOnly flag")
			}
			if !strings.Contains(strings.ToLower(c), "secure") {
				ui.Warn("  Missing Secure flag")
			}
		}
	},
}

// ─── forensics subcommands ───
var ctfForensicsCmd = &cobra.Command{
	Use:   "forensics",
	Short: "Forensics and file analysis helpers",
}

var ctfForensicsFileCmd = &cobra.Command{
	Use:   "file <path>",
	Short: "Analyze a file (type, strings, metadata)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]
		ui.Title("Forensics: " + filepath.Base(path))

		runToolIfExists("file", []string{path})
		runToolIfExists("xxd", []string{"-l", "256", path})
		runToolIfExists("strings", []string{"-n", "6", path})
		runToolIfExists("exiftool", []string{path})
		runToolIfExists("binwalk", []string{path})

		data, err := os.ReadFile(path)
		if err == nil {
			fmt.Printf("\n%sEmbedded encodings in file:%s\n", ui.Bold, ui.Reset)
			// Look for base64-like strings
			re := regexp.MustCompile(`[A-Za-z0-9+/]{20,}={0,2}`)
			for _, m := range re.FindAllString(string(data), 5) {
				if out, err := base64.StdEncoding.DecodeString(m); err == nil && isPrintable(string(out)) {
					fmt.Printf("  base64 found → %q\n", string(out))
				}
			}
		}
	},
}

var ctfForensicsStegoCmd = &cobra.Command{
	Use:   "stego <image>",
	Short: "Run common steganography checks on an image",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]
		ui.Title("Stego Analysis: " + filepath.Base(path))
		runToolIfExists("exiftool", []string{path})
		runToolIfExists("steghide", []string{"info", path})
		runToolIfExists("binwalk", []string{"-e", path})
		runToolIfExists("strings", []string{path})
		ui.Info("Also try: zsteg, Aperi'Solve (void resources open aperisolve)")
	},
}

func runToolIfExists(name string, args []string) {
	if _, err := exec.LookPath(name); err != nil {
		ui.Warn(fmt.Sprintf("%s not installed — void tools install %s", name, name))
		return
	}
	fmt.Printf("\n%s$ %s %s%s\n", ui.Cyan, name, strings.Join(args, " "), ui.Reset)
	c := exec.Command(name, args...)
	out, _ := c.CombinedOutput()
	fmt.Print(string(out))
}

// ─── crypto subcommands ───
var ctfCryptoCmd = &cobra.Command{
	Use:   "crypto",
	Short: "Cryptography helpers for CTFs",
}

var ctfCryptoXorCmd = &cobra.Command{
	Use:   "xor <hex-ciphertext> <hex-key>",
	Short: "XOR decrypt hex strings",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		ct, _ := hex.DecodeString(strings.ReplaceAll(args[0], " ", ""))
		key, _ := hex.DecodeString(strings.ReplaceAll(args[1], " ", ""))
		out := make([]byte, len(ct))
		for i := range ct {
			out[i] = ct[i] ^ key[i%len(key)]
		}
		fmt.Printf("Result: %q\n", string(out))
		fmt.Printf("Hex:    %s\n", hex.EncodeToString(out))
	},
}

var ctfCryptoFreqCmd = &cobra.Command{
	Use:   "freq <ciphertext>",
	Short: "Letter frequency analysis (Caesar/substitution)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		text := strings.ToUpper(args[0])
		freq := map[rune]int{}
		total := 0
		for _, r := range text {
			if r >= 'A' && r <= 'Z' {
				freq[r]++
				total++
			}
		}
		ui.Title("Letter Frequency")
		order := "ETAOINSHRDLCUMWFGYPBVKJXQZ"
		for _, r := range order {
			if c, ok := freq[r]; ok {
				pct := float64(c) / float64(total) * 100
				bar := strings.Repeat("█", int(pct*2))
				fmt.Printf("  %c: %3d (%5.1f%%) %s\n", r, c, pct, bar)
			}
		}
	},
}

// ─── osint subcommands ───
var ctfOsintCmd = &cobra.Command{
	Use:   "osint",
	Short: "OSINT helpers",
}

var ctfOsintUsernameCmd = &cobra.Command{
	Use:   "username <name>",
	Short: "Enumerate username across platforms (requires sherlock)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := exec.LookPath("sherlock"); err != nil {
			ui.MissingTool("sherlock", "Username enumeration across social networks", map[string]string{
				"pip": "pip install sherlock-project",
			})
			os.Exit(1)
		}
		runDirect("sherlock", []string{args[0]})
	},
}

var ctfOsintDNSCmd = &cobra.Command{
	Use:   "dns <domain>",
	Short: "DNS lookup with dig",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := exec.LookPath("dig"); err != nil {
			ui.Warn("dig not found — try: void ctf osint dns with nslookup or install bind-tools")
		}
		runToolIfExists("dig", []string{args[0], "ANY", "+noall", "+answer"})
		runToolIfExists("dig", []string{args[0], "MX", "+short"})
		runToolIfExists("dig", []string{args[0], "TXT", "+short"})
	},
}

// ─── pwn helpers ───
var ctfPwnCmd = &cobra.Command{
	Use:   "pwn",
	Short: "Binary exploitation helpers",
}

var ctfPwnChecksecCmd = &cobra.Command{
	Use:   "checksec <binary>",
	Short: "Check binary security mitigations",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runToolIfExists("checksec", []string{"--file=" + args[0]})
		if _, err := exec.LookPath("checksec"); err != nil {
			runToolIfExists("readelf", []string{"-h", args[0]})
			ui.Info("Install checksec: pip install pwntools")
		}
	},
}

func init() {
	rootCmd.AddCommand(ctfCmd)
	ctfCmd.AddCommand(ctfDecodeCmd, ctfHashCmd, ctfWebCmd, ctfForensicsCmd, ctfCryptoCmd, ctfOsintCmd, ctfPwnCmd)

	ctfHashCmd.AddCommand(ctfHashIdentifyCmd)

	ctfWebCmd.AddCommand(ctfWebHeadersCmd, ctfWebCookiesCmd)
	ctfForensicsCmd.AddCommand(ctfForensicsFileCmd, ctfForensicsStegoCmd)
	ctfCryptoCmd.AddCommand(ctfCryptoXorCmd, ctfCryptoFreqCmd)
	ctfOsintCmd.AddCommand(ctfOsintUsernameCmd, ctfOsintDNSCmd)
	ctfPwnCmd.AddCommand(ctfPwnChecksecCmd)
}
