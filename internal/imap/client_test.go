package imap

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dmarcguardhq/parse-dmarc/internal/config"
	"github.com/rs/zerolog"
)

const feedbackXML = `<?xml version="1.0"?><feedback><report_metadata><report_id>1</report_id></report_metadata></feedback>`

func zipped(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("google.com!example.com!1!2.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(feedbackXML)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func gzipped(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(feedbackXML)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Fastmail sends its aggregate reports as an inline part carrying a filename,
// alongside a plain text body that must not be picked up as a report.
func TestCollectAttachmentsInlineDisposition(t *testing.T) {
	msg := "From: reports@fastmaildmarc.com\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=b\r\n\r\n" +
		"--b\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" +
		"This is an aggregate report for example.com.\r\n" +
		"--b\r\nContent-Type: application/gzip\r\n" +
		"Content-Disposition: inline; filename=\"fastmail.com!example.com!1!2.xml.gz\"\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n" +
		encodeB64(gzipped(t)) + "\r\n--b--\r\n"

	log := zerolog.Nop()
	c := &Client{log: &log}
	atts := c.collectAttachments(strings.NewReader(msg), 0)
	if len(atts) != 1 {
		t.Fatalf("want 1 attachment, got %d", len(atts))
	}
	if atts[0].Filename != "fastmail.com!example.com!1!2.xml.gz" {
		t.Fatalf("want filename from the inline part, got %q", atts[0].Filename)
	}
	if !bytes.HasPrefix(atts[0].Data, []byte{0x1f, 0x8b}) {
		t.Fatalf("want gzip payload, got %x", atts[0].Data)
	}
}

// A text/xml report carrying only a Content-Type name parameter and no
// Content-Disposition is an InlineHeader to go-message as well; the name
// fallback must still pick it up.
func TestCollectAttachmentsInlineNameOnly(t *testing.T) {
	msg := "From: reporter@example.com\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=b\r\n\r\n" +
		"--b\r\nContent-Type: text/xml; name=\"reporter.example!example.com!1!2.xml\"\r\n\r\n" +
		feedbackXML + "\r\n--b--\r\n"

	log := zerolog.Nop()
	c := &Client{log: &log}
	atts := c.collectAttachments(strings.NewReader(msg), 0)
	if len(atts) != 1 {
		t.Fatalf("want 1 attachment, got %d", len(atts))
	}
	if atts[0].Filename != "reporter.example!example.com!1!2.xml" {
		t.Fatalf("want filename from the Content-Type name parameter, got %q", atts[0].Filename)
	}
}

// An unnamed inline body is never a report, even when it quotes the
// "<feedback" element the content sniff looks for.
func TestCollectAttachmentsInlineBodyIsNotAReport(t *testing.T) {
	msg := "From: someone@example.com\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=b\r\n\r\n" +
		"--b\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" +
		"<p>The report's <feedback> element was empty.</p>\r\n--b--\r\n"

	log := zerolog.Nop()
	c := &Client{log: &log}
	if atts := c.collectAttachments(strings.NewReader(msg), 0); len(atts) != 0 {
		t.Fatalf("want 0 attachments from an HTML-only body, got %d", len(atts))
	}
}

// A Google report relayed as a message/rfc822 attachment (the ".msg" case).
func TestCollectAttachmentsNestedMessage(t *testing.T) {
	inner := "From: noreply-dmarc-support@google.com\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=in\r\n\r\n" +
		"--in\r\nContent-Type: application/zip\r\n" +
		"Content-Disposition: attachment; filename=\"report.zip\"\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n" +
		encodeB64(zipped(t)) + "\r\n--in--\r\n"

	outer := "From: relay@example.com\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=out\r\n\r\n" +
		"--out\r\nContent-Type: message/rfc822\r\n" +
		"Content-Disposition: attachment; filename=\"Report domain.msg\"\r\n\r\n" +
		inner + "\r\n--out--\r\n"

	log := zerolog.Nop()
	c := &Client{log: &log}
	atts := c.collectAttachments(strings.NewReader(outer), 0)
	if len(atts) != 1 {
		t.Fatalf("want 1 attachment, got %d", len(atts))
	}
	if !bytes.HasPrefix(atts[0].Data, []byte("PK\x03\x04")) {
		t.Fatalf("want zip payload, got %q", atts[0].Data[:4])
	}
}

func TestIsDMARCAttachmentSniff(t *testing.T) {
	if !isDMARCAttachment("opaque.bin", []byte(feedbackXML)) {
		t.Error("content sniff failed for raw feedback XML")
	}
	if isDMARCAttachment("logo.png", []byte("\x89PNG")) {
		t.Error("PNG should not be treated as a DMARC report")
	}
}

func encodeB64(b []byte) string {
	e := base64.StdEncoding.EncodeToString(b)
	var out []string
	for len(e) > 76 {
		out, e = append(out, e[:76]), e[76:]
	}
	return strings.Join(append(out, e), "\r\n")
}

func testCAPEM(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "internal-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestTLSConfig(t *testing.T) {
	log := zerolog.Nop()
	caFile := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caFile, testCAPEM(t), 0600); err != nil {
		t.Fatal(err)
	}
	junkFile := filepath.Join(t.TempDir(), "junk.pem")
	if err := os.WriteFile(junkFile, []byte("not a certificate"), 0600); err != nil {
		t.Fatal(err)
	}

	c := &Client{log: &log, config: &config.IMAPConfig{Host: "imap.internal"}}
	cfg, err := c.tlsConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ServerName != "imap.internal" || cfg.InsecureSkipVerify || cfg.RootCAs != nil {
		t.Fatalf("unexpected default tls config: %+v", cfg)
	}

	c.config = &config.IMAPConfig{Host: "imap.internal", TLSSkipVerify: true}
	if cfg, err = c.tlsConfig(); err != nil || !cfg.InsecureSkipVerify {
		t.Fatalf("skip verify not honored: %v %v", cfg, err)
	}

	c.config = &config.IMAPConfig{Host: "imap.internal", TLSCAFile: caFile}
	if cfg, err = c.tlsConfig(); err != nil || cfg.RootCAs == nil {
		t.Fatalf("CA file not loaded: %v %v", cfg, err)
	}

	c.config = &config.IMAPConfig{Host: "imap.internal", TLSCAFile: junkFile}
	if _, err = c.tlsConfig(); err == nil {
		t.Error("want error for a PEM file with no certificates")
	}

	c.config = &config.IMAPConfig{Host: "imap.internal", TLSCAFile: filepath.Join(t.TempDir(), "missing.pem")}
	if _, err = c.tlsConfig(); err == nil {
		t.Error("want error for a missing CA file")
	}
}

// firstClientBytes returns what the server sees from the client after the
// greeting, which tells implicit TLS from STARTTLS from plaintext.
func firstClientBytes(t *testing.T, cfg *config.IMAPConfig) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	got := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			got <- ""
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = conn.Write([]byte("* OK [CAPABILITY IMAP4rev1 STARTTLS] ready\r\n"))
		_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		buf := make([]byte, 64)
		n, _ := conn.Read(buf)
		got <- string(buf[:n])
	}()

	host, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Host = host
	cfg.Port, err = strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}

	log := zerolog.Nop()
	c := &Client{log: &log, config: cfg}
	// The server hangs up mid-handshake, so errors here are expected; the
	// assertion is on what the client sent, not on a successful connection.
	imapClient, conn, err := c.dial(ln.Addr().String(), &tls.Config{InsecureSkipVerify: true}) // #nosec G402 -- test
	first := <-got
	if err == nil {
		_ = imapClient.Logout()
		_ = conn.Close()
	}
	return first
}

func TestDialTransportSelection(t *testing.T) {
	// UseTLS defaults to true, so STARTTLS must take precedence over it.
	if got := firstClientBytes(t, &config.IMAPConfig{UseTLS: true, StartTLS: true}); !strings.Contains(strings.ToUpper(got), "STARTTLS") {
		t.Errorf("starttls: want a STARTTLS command, got %q", got)
	}
	if got := firstClientBytes(t, &config.IMAPConfig{UseTLS: true}); !strings.HasPrefix(got, "\x16") {
		t.Errorf("implicit tls: want a TLS handshake record, got %q", got)
	}
	if got := firstClientBytes(t, &config.IMAPConfig{}); got != "" {
		t.Errorf("plaintext: want no unsolicited client traffic, got %q", got)
	}
}

// fakeServer answers the commands a fetch cycle sends, on one connection.
// greeting is the first line; fetch writes the FETCH response, so a test can
// stream it slowly or stop halfway.
type fakeServer struct {
	greeting string
	fetch    func(conn net.Conn)
}

func (s fakeServer) start(t *testing.T) *config.IMAPConfig {
	t.Helper()
	return listen(t, func(conn net.Conn) {
		_, _ = io.WriteString(conn, s.greeting+"\r\n")
		s.serve(conn)
	})
}

func (s fakeServer) serve(conn net.Conn) {
	lines := bufio.NewReader(conn)
	for {
		line, err := lines.ReadString('\n')
		if err != nil {
			return
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return
		}
		tag, command := fields[0], strings.ToUpper(fields[1])
		switch command {
		case "CAPABILITY":
			// Never answer: a server that stalls on the probe go-imap
			// sends when the greeting carries no capabilities.
			_, _ = io.Copy(io.Discard, lines)
			return
		case "SELECT":
			_, _ = io.WriteString(conn, "* 1 EXISTS\r\n"+tag+" OK [READ-WRITE] done\r\n")
		case "SEARCH":
			_, _ = io.WriteString(conn, "* SEARCH 1\r\n"+tag+" OK done\r\n")
		case "FETCH":
			s.fetch(conn)
			_, _ = io.WriteString(conn, tag+" OK done\r\n")
		case "LOGOUT":
			_, _ = io.WriteString(conn, "* BYE\r\n"+tag+" OK done\r\n")
			return
		default:
			_, _ = io.WriteString(conn, tag+" OK done\r\n")
		}
	}
}

// listen serves one connection with handle and returns a client
// configuration pointed at it, with the shortest timeout the setting allows.
func listen(t *testing.T, handle func(conn net.Conn)) *config.IMAPConfig {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		handle(conn)
	}()

	addr := ln.Addr().(*net.TCPAddr)
	return &config.IMAPConfig{
		Host:           addr.IP.String(),
		Port:           addr.Port,
		Username:       "u",
		Password:       "p",
		Mailbox:        "INBOX",
		MarkAsSeen:     true,
		TimeoutSeconds: 1,
	}
}

// streamMessage writes a FETCH response whose body arrives in chunks, pause
// apart. With stopAfter > 0 the server goes silent after that many chunks
// and stays so until the client hangs up.
func streamMessage(chunks int, pause time.Duration, stopAfter int) func(conn net.Conn) {
	return func(conn net.Conn) {
		header := "Subject: slow\r\n\r\n"
		chunk := strings.Repeat("x", 100) + "\r\n"
		size := len(header) + chunks*len(chunk)
		_, _ = io.WriteString(conn, `* 1 FETCH (UID 7 FLAGS () ENVELOPE (NIL "slow" NIL NIL NIL NIL NIL NIL NIL "<slow@example.com>") BODY[] {`+strconv.Itoa(size)+"}\r\n"+header)
		for i := range chunks {
			if stopAfter > 0 && i == stopAfter {
				_, _ = io.Copy(io.Discard, conn)
				return
			}
			time.Sleep(pause)
			_, _ = io.WriteString(conn, chunk)
		}
		_, _ = io.WriteString(conn, ")\r\n")
	}
}

// A server that accepts the connection and never greets must not hang the
// fetch.
func TestConnectTimesOutWithoutGreeting(t *testing.T) {
	cfg := listen(t, func(conn net.Conn) {
		_, _ = io.Copy(io.Discard, conn)
	})

	log := zerolog.Nop()
	start := time.Now()
	if err := NewClient(cfg, &log).Connect(); err == nil {
		t.Fatal("want an error from a server that never greets")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("connect took %v, want about the 1s timeout", elapsed)
	}
}

// A greeting without capabilities makes go-imap ask for them before Dial
// returns; a server that stalls there must not hang the fetch either.
func TestConnectTimesOutOnCapabilityProbe(t *testing.T) {
	cfg := fakeServer{greeting: "* OK ready"}.start(t)

	log := zerolog.Nop()
	start := time.Now()
	if err := NewClient(cfg, &log).Connect(); err == nil {
		t.Fatal("want an error from a server that never answers CAPABILITY")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("connect took %v, want about the 1s timeout", elapsed)
	}
}

// The timeout is on silence, not on the whole command: a backlog that keeps
// arriving takes as long as it takes.
func TestFetchOutlastsTimeoutWhileDataArrives(t *testing.T) {
	cfg := fakeServer{
		greeting: "* OK [CAPABILITY IMAP4rev1] ready",
		fetch:    streamMessage(10, 300*time.Millisecond, 0),
	}.start(t)

	log := zerolog.Nop()
	c := NewClient(cfg, &log)
	if err := c.Connect(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Disconnect() }()

	start := time.Now()
	result, err := c.FetchDMARCReports()
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 2*time.Second {
		t.Fatalf("fetch took %v; the test needs it to run past the 1s timeout", elapsed)
	}
	if len(result.MessageIDs) != 1 {
		t.Fatalf("want 1 message, got %v", result.MessageIDs)
	}
}

func TestFetchTimesOutWhenServerStopsMidMessage(t *testing.T) {
	cfg := fakeServer{
		greeting: "* OK [CAPABILITY IMAP4rev1] ready",
		fetch:    streamMessage(10, 100*time.Millisecond, 3),
	}.start(t)

	log := zerolog.Nop()
	c := NewClient(cfg, &log)
	if err := c.Connect(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Disconnect() }()

	start := time.Now()
	if _, err := c.FetchDMARCReports(); err == nil {
		t.Fatal("want an error when the server stops sending mid-message")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("fetch took %v, want about the 1s timeout", elapsed)
	}
}

// Parsing and storing a batch happens with the connection open and the server
// owing nothing; that pause must not cost the mark-as-seen that follows.
func TestConnectionSurvivesPauseBetweenCommands(t *testing.T) {
	cfg := fakeServer{
		greeting: "* OK [CAPABILITY IMAP4rev1] ready",
		fetch:    streamMessage(1, 0, 0),
	}.start(t)

	log := zerolog.Nop()
	c := NewClient(cfg, &log)
	if err := c.Connect(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Disconnect() }()

	result, err := c.FetchDMARCReports()
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	time.Sleep(2 * time.Second)
	if err := c.MarkAsSeen(result.MessageIDs); err != nil {
		t.Fatalf("mark as seen after a pause: %v", err)
	}
}
