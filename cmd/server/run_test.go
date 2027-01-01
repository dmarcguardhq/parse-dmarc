package server

import (
	"bytes"
	"compress/gzip"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	goimap "github.com/emersion/go-imap"
	"github.com/emersion/go-imap/backend/memory"
	imapserver "github.com/emersion/go-imap/server"

	"github.com/dmarcguardhq/parse-dmarc/internal/config"
	"github.com/dmarcguardhq/parse-dmarc/internal/logger"
	"github.com/dmarcguardhq/parse-dmarc/internal/parser"
	"github.com/dmarcguardhq/parse-dmarc/internal/storage"
)

const goodReportXML = `<?xml version="1.0"?><feedback><report_metadata><org_name>google.com</org_name>` +
	`<report_id>1</report_id><date_range><begin>1609459200</begin><end>1609545600</end></date_range>` +
	`</report_metadata><policy_published><domain>example.com</domain><p>none</p></policy_published>` +
	`<record><row><source_ip>192.0.2.1</source_ip><count>1</count><policy_evaluated><disposition>none</disposition>` +
	`</policy_evaluated></row><identifiers><header_from>example.com</header_from></identifiers></record></feedback>`

// maildirMessage builds a MIME message with a text body and optional attachments.
func maildirMessage(name string, contents ...string) string {
	msg := "From: noreply-dmarc-support@google.com\r\n" +
		"Subject: Report Domain: example.com\r\n" +
		"Message-ID: <" + name + "@google.com>\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=\"b\"\r\n\r\n" +
		"--b\r\nContent-Type: text/plain; charset=\"UTF-8\"\r\n\r\nReport attached.\r\n"
	for _, content := range contents {
		msg += "--b\r\nContent-Type: application/xml; name=\"" + name + "\"\r\n" +
			"Content-Disposition: attachment; filename=\"" + name + "\"\r\n\r\n" + content + "\r\n"
	}
	msg += "--b--\r\n"
	return msg
}

// reportXMLLargerThan returns a report of more than size bytes, made of
// copies of goodReportXML's record.
func reportXMLLargerThan(size int) string {
	const record = `<record><row><source_ip>192.0.2.1</source_ip><count>1</count><policy_evaluated>` +
		`<disposition>none</disposition></policy_evaluated></row><identifiers><header_from>example.com` +
		`</header_from></identifiers></record>` + "\r\n"
	var report strings.Builder
	report.WriteString(`<?xml version="1.0"?><feedback><report_metadata><org_name>google.com</org_name>` +
		`<report_id>1</report_id><date_range><begin>1609459200</begin><end>1609545600</end></date_range>` +
		`</report_metadata><policy_published><domain>example.com</domain><p>none</p></policy_published>` + "\r\n")
	for report.Len() <= size {
		report.WriteString(record)
	}
	report.WriteString(`</feedback>`)
	xml := report.String()
	return xml
}

func newTestMaildir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"cur", "new", "tmp"} {
		subdir := filepath.Join(dir, sub)
		err := os.MkdirAll(subdir, 0o700)
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		path := filepath.Join(dir, "new", name)
		err := os.WriteFile(path, []byte(content), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A message no report can be read from — no attachment, or an attachment that
// does not parse — ends up in the deadletter mailbox, while a good report is
// done with in cur/ and in the store.
func TestFetchMaildirReportsDeadlettersUnreadableMessage(t *testing.T) {
	log = logger.NewLogger("error", false)

	dir := newTestMaildir(t, map[string]string{
		"1.report":   maildirMessage("google.com!example.com!1609459200.xml", goodReportXML),
		"2.broken":   maildirMessage("broken.xml", "<not-a-dmarc-report/>"),
		"3.chatter":  maildirMessage(""),
		"4.also-bad": maildirMessage("truncated.gz", "PK not a report"),
	})

	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	cfg := &config.Config{Maildir: config.MaildirConfig{Path: dir, DeadletterMailbox: "DEADLETTER"}}
	err = fetchMaildirReports(cfg, store, nil)
	if err != nil {
		t.Fatal(err)
	}

	newLeft, err := os.ReadDir(filepath.Join(dir, "new"))
	if err != nil {
		t.Fatal(err)
	}
	if len(newLeft) != 0 {
		t.Fatalf("want new/ empty after the fetch, %d left", len(newLeft))
	}

	_, err = os.Stat(filepath.Join(dir, "cur", "1.report:2,S"))
	if err != nil {
		t.Errorf("want the parsed report in cur/: %v", err)
	}
	for _, name := range []string{"2.broken:2,S", "3.chatter:2,S", "4.also-bad:2,S"} {
		_, err = os.Stat(filepath.Join(dir, "DEADLETTER", name))
		if err != nil {
			t.Errorf("want %s in the deadletter mailbox, not dropped: %v", name, err)
		}
	}
}

// startIMAPServer serves the go-imap in-memory backend, whose INBOX holds one
// message that is already seen, with the given messages delivered unseen.
func startIMAPServer(t *testing.T, messages ...string) (*memory.Backend, config.IMAPConfig) {
	t.Helper()
	backend := memory.New()
	user, err := backend.Login(nil, "username", "password")
	if err != nil {
		t.Fatal(err)
	}
	inbox, err := user.GetMailbox("INBOX")
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range messages {
		err = inbox.CreateMessage(nil, time.Time{}, bytes.NewBufferString(msg))
		if err != nil {
			t.Fatal(err)
		}
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := imapserver.New(backend)
	srv.AllowInsecureAuth = true
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = srv.Serve(ln)
	}()
	t.Cleanup(func() {
		_ = srv.Close()
		<-served
	})

	addr := ln.Addr().(*net.TCPAddr)
	cfg := config.IMAPConfig{
		Host:     "127.0.0.1",
		Port:     addr.Port,
		Username: "username",
		Password: "password",
		Mailbox:  "INBOX",
	}
	return backend, cfg
}

// mailboxMessages lists the Message-IDs in a mailbox of the in-memory backend,
// split by whether the message carries \Seen.
func mailboxMessages(t *testing.T, backend *memory.Backend, name string) (seen, unseen []string) {
	t.Helper()
	user, err := backend.Login(nil, "username", "password")
	if err != nil {
		t.Fatal(err)
	}
	mbox, err := user.GetMailbox(name)
	if err != nil {
		t.Fatalf("mailbox %s: %v", name, err)
	}
	for _, msg := range mbox.(*memory.Mailbox).Messages {
		id := messageID(msg.Body)
		if slices.Contains(msg.Flags, goimap.SeenFlag) {
			seen = append(seen, id)
			continue
		}
		unseen = append(unseen, id)
	}
	return seen, unseen
}

func messageID(body []byte) string {
	_, rest, found := bytes.Cut(body, []byte("Message-ID: <"))
	if !found {
		return ""
	}
	id, _, _ := bytes.Cut(rest, []byte(">"))
	messageID := string(id)
	return messageID
}

func TestFetchIMAPReports(t *testing.T) {
	log = logger.NewLogger("error", false)

	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	_, err := writer.Write([]byte(`{"organization-name":"example.com","policies":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	const (
		good    = "report.xml@google.com"
		chatter = "@google.com"
	)
	tests := []struct {
		name       string
		markAsSeen bool
		processed  string
	}{
		{name: "mark as seen", markAsSeen: true},
		{name: "move", processed: "Processed"},
		{name: "mark and move", markAsSeen: true, processed: "Processed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend, imapCfg := startIMAPServer(t,
				maildirMessage("report.xml", goodReportXML),
				maildirMessage("broken.xml", "<not-a-dmarc-report/>"),
				maildirMessage(""),
				maildirMessage("tls-report.json.gz", compressed.String()),
			)
			imapCfg.MarkAsSeen = tt.markAsSeen
			imapCfg.ProcessedMailbox = tt.processed

			dir := t.TempDir()
			db := filepath.Join(dir, "db.sqlite")
			t.Setenv("DATABASE_PATH", db)
			t.Setenv("IMAP_DEADLETTER_BOX", "Rejected")
			cfg, loadErr := config.Load(filepath.Join(dir, "absent.json"))
			if loadErr != nil {
				t.Fatal(loadErr)
			}
			cfg.IMAP = imapCfg

			store, openErr := storage.NewStorage(db)
			if openErr != nil {
				t.Fatal(openErr)
			}
			defer func() { _ = store.Close() }()
			readOnly, readErr := storage.NewStorage("file:" + db + "?mode=ro")
			if readErr != nil {
				t.Fatal(readErr)
			}
			defer func() { _ = readOnly.Close() }()

			fetchErr := fetchIMAPReports(cfg, readOnly, nil)
			if fetchErr != nil {
				t.Fatal(fetchErr)
			}
			_, unread := mailboxMessages(t, backend, "INBOX")
			if !slices.Equal(unread, []string{good}) {
				t.Errorf("unread with a read-only store = %q, want only %q", unread, good)
			}
			seen, unseen := mailboxMessages(t, backend, "Rejected")
			rejected := append(seen, unseen...)
			slices.Sort(rejected)
			wantRejected := []string{"broken.xml@google.com", "tls-report.json.gz@google.com"}
			if !slices.Equal(rejected, wantRejected) {
				t.Errorf("deadletter = %q, want %q", rejected, wantRejected)
			}

			fetchErr = fetchIMAPReports(cfg, store, nil)
			if fetchErr != nil {
				t.Fatal(fetchErr)
			}
			stats, statsErr := store.GetStatistics()
			if statsErr != nil {
				t.Fatal(statsErr)
			}
			if stats.TotalReports != 1 {
				t.Errorf("reports stored after retry = %d, want 1", stats.TotalReports)
			}
			inbox, unread := mailboxMessages(t, backend, "INBOX")
			if len(unread) != 0 {
				t.Errorf("unread after retry = %q, want none", unread)
			}
			if tt.processed == "" {
				if !slices.Contains(inbox, good) || !slices.Contains(inbox, chatter) {
					t.Errorf("seen in INBOX = %q, want %q and %q", inbox, good, chatter)
				}
				return
			}
			moved, movedUnseen := mailboxMessages(t, backend, tt.processed)
			if tt.markAsSeen && len(movedUnseen) != 0 {
				t.Errorf("unread in %s = %q, want none", tt.processed, movedUnseen)
			}
			moved = append(moved, movedUnseen...)
			slices.Sort(moved)
			if !slices.Equal(moved, []string{chatter, good}) {
				t.Errorf("in %s = %q, want %q and %q", tt.processed, moved, good, chatter)
			}
		})
	}
}

// The first report is already in SQLite, so its save succeeds even with a
// read-only store. A later attachment still needs to be retried.
func TestFetchIMAPReportsRetriesPartialSave(t *testing.T) {
	log = logger.NewLogger("error", false)
	db := filepath.Join(t.TempDir(), "db.sqlite")
	store, err := storage.NewStorage(db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	original, err := parser.ParseReport([]byte(goodReportXML))
	if err != nil {
		t.Fatal(err)
	}
	err = store.SaveReport(original)
	if err != nil {
		t.Fatal(err)
	}

	readOnly, err := storage.NewStorage("file:" + db + "?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = readOnly.Close() }()
	second := strings.Replace(goodReportXML, "<report_id>1", "<report_id>2", 1)
	msg := maildirMessage("mixed.xml", goodReportXML, second, "<broken/>")
	backend, imapCfg := startIMAPServer(t, msg)
	imapCfg.MarkAsSeen = true
	cfg := &config.Config{IMAP: imapCfg}
	err = fetchIMAPReports(cfg, readOnly, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, unread := mailboxMessages(t, backend, "INBOX")
	if !slices.Equal(unread, []string{"mixed.xml@google.com"}) {
		t.Fatalf("unread after partial save = %q, want the message with both reports", unread)
	}

	err = fetchIMAPReports(cfg, store, nil)
	if err != nil {
		t.Fatal(err)
	}
	stats, err := store.GetStatistics()
	if err != nil {
		t.Fatal(err)
	}
	_, unread = mailboxMessages(t, backend, "INBOX")
	if stats.TotalReports != 2 || len(unread) > 0 {
		t.Errorf("after retry got %d stored reports and %q unread, want two reports and no unread mail", stats.TotalReports, unread)
	}
}

// MAX_REPORT_SIZE_MB reaches the parser on a fetch: a report of just over
// 1 MB goes to the deadletter mailbox under a 1 MB cap, and into the store
// under a 2 MB cap.
func TestFetchMaildirReportsAppliesMaxReportSize(t *testing.T) {
	log = logger.NewLogger("error", false)
	report := reportXMLLargerThan(1024 * 1024)

	cases := map[string]struct {
		maxReportSizeMB int
		wantMessagePath string
		wantReportCount int
	}{
		"1 MB cap": {1, filepath.Join("DEADLETTER", "1.large:2,S"), 0},
		"2 MB cap": {2, filepath.Join("cur", "1.large:2,S"), 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTestMaildir(t, map[string]string{
				"1.large": maildirMessage("google.com!example.com!1609459200.xml", report),
			})

			store, err := storage.NewStorage(filepath.Join(t.TempDir(), "db.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()

			cfg := &config.Config{
				Maildir:         config.MaildirConfig{Path: dir, DeadletterMailbox: "DEADLETTER"},
				MaxReportSizeMB: tc.maxReportSizeMB,
			}
			err = fetchMaildirReports(cfg, store, nil)
			if err != nil {
				t.Fatal(err)
			}

			_, err = os.Stat(filepath.Join(dir, tc.wantMessagePath))
			if err != nil {
				t.Errorf("want the message at %s: %v", tc.wantMessagePath, err)
			}
			stats, err := store.GetStatistics()
			if err != nil {
				t.Fatal(err)
			}
			if stats.TotalReports != tc.wantReportCount {
				t.Errorf("want %d reports stored, got %d", tc.wantReportCount, stats.TotalReports)
			}
		})
	}
}
