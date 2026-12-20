package server

import (
	"bytes"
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
	"github.com/dmarcguardhq/parse-dmarc/internal/storage"
)

const goodReportXML = `<?xml version="1.0"?><feedback><report_metadata><org_name>google.com</org_name>` +
	`<report_id>1</report_id><date_range><begin>1609459200</begin><end>1609545600</end></date_range>` +
	`</report_metadata><policy_published><domain>example.com</domain><p>none</p></policy_published>` +
	`<record><row><source_ip>192.0.2.1</source_ip><count>1</count><policy_evaluated><disposition>none</disposition>` +
	`</policy_evaluated></row><identifiers><header_from>example.com</header_from></identifiers></record></feedback>`

// maildirMessage is a message as the MTA delivers it: a text body and, when
// name is not empty, one attachment.
func maildirMessage(name, content string) string {
	msg := "From: noreply-dmarc-support@google.com\r\n" +
		"Subject: Report Domain: example.com\r\n" +
		"Message-ID: <" + name + "@google.com>\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=\"b\"\r\n\r\n" +
		"--b\r\nContent-Type: text/plain; charset=\"UTF-8\"\r\n\r\nReport attached.\r\n"
	if name != "" {
		msg += "--b\r\nContent-Type: application/xml; name=\"" + name + "\"\r\n" +
			"Content-Disposition: attachment; filename=\"" + name + "\"\r\n\r\n" + content + "\r\n"
	}
	return msg + "--b--\r\n"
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
		"3.chatter":  maildirMessage("", ""),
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

// A message whose report does not parse stays unread in the mailbox for the
// next fetch, while a stored report and a message with no report at all are
// marked seen or moved.
func TestFetchIMAPReportsLeavesUnstoredMessageUnread(t *testing.T) {
	log = logger.NewLogger("error", false)

	const (
		good    = "google.com!example.com!1609459200.xml@google.com"
		broken  = "broken.xml@google.com"
		chatter = "@google.com"
	)
	tests := []struct {
		name          string
		markAsSeen    bool
		processed     string
		wantInbox     []string
		wantProcessed []string
	}{
		{name: "mark as seen", markAsSeen: true, wantInbox: []string{broken}},
		{name: "move", processed: "Processed", wantInbox: []string{broken}, wantProcessed: []string{good, chatter}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backend, imapCfg := startIMAPServer(t,
				maildirMessage("google.com!example.com!1609459200.xml", goodReportXML),
				maildirMessage("broken.xml", "<not-a-dmarc-report/>"),
				maildirMessage("", ""),
			)
			imapCfg.MarkAsSeen = tt.markAsSeen
			imapCfg.ProcessedMailbox = tt.processed

			store, err := storage.NewStorage(filepath.Join(t.TempDir(), "db.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()

			cfg := &config.Config{IMAP: imapCfg}
			err = fetchIMAPReports(cfg, store, nil)
			if err != nil {
				t.Fatal(err)
			}

			_, unseen := mailboxMessages(t, backend, "INBOX")
			if !slices.Equal(unseen, tt.wantInbox) {
				t.Errorf("unread in INBOX = %q, want %q", unseen, tt.wantInbox)
			}
			if tt.processed != "" {
				moved, movedUnseen := mailboxMessages(t, backend, tt.processed)
				moved = append(moved, movedUnseen...)
				slices.Sort(moved)
				want := slices.Sorted(slices.Values(tt.wantProcessed))
				if !slices.Equal(moved, want) {
					t.Errorf("in %s = %q, want %q", tt.processed, moved, want)
				}
			}
		})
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
