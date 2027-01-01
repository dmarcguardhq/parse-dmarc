package imap

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/dmarcguardhq/parse-dmarc/internal/config"
	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	_ "github.com/emersion/go-message/charset"
	"github.com/emersion/go-message/mail"
	"github.com/rs/zerolog"
)

// Client represents an IMAP client
type Client struct {
	config *config.IMAPConfig
	client *client.Client
	conn   *idleConn
	log    *zerolog.Logger
}

// NewClient creates a new IMAP client
func NewClient(cfg *config.IMAPConfig, log *zerolog.Logger) *Client {
	return &Client{config: cfg, log: log}
}

// tlsConfig builds the TLS settings used for both implicit TLS and STARTTLS.
func (c *Client) tlsConfig() (*tls.Config, error) {
	cfg := &tls.Config{
		ServerName:         c.config.Host,
		InsecureSkipVerify: c.config.TLSSkipVerify, // #nosec G402 -- opt-in, for internal IMAP servers
		MinVersion:         tls.VersionTLS12,
	}

	if c.config.TLSCAFile == "" {
		return cfg, nil
	}

	pem, err := os.ReadFile(c.config.TLSCAFile)
	if err != nil {
		return nil, fmt.Errorf("read IMAP CA file %s: %w", c.config.TLSCAFile, err)
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("no certificates found in IMAP CA file %s", c.config.TLSCAFile)
	}
	cfg.RootCAs = pool

	return cfg, nil
}

func (c *Client) timeout() time.Duration {
	if c.config.TimeoutSeconds > 0 {
		return time.Duration(c.config.TimeoutSeconds) * time.Second
	}
	return DefaultTimeout
}

// dial opens the connection: implicit TLS, plaintext upgraded via STARTTLS, or
// plaintext. StartTLS wins over UseTLS since UseTLS defaults to true. The
// connection comes back armed, and the caller disarms it after logging in.
// Every later exchange arms it again, so a server that stops answering ends
// the fetch instead of hanging it.
func (c *Client) dial(addr string, tlsCfg *tls.Config) (*client.Client, *idleConn, error) {
	dialer := &idleDialer{timeout: c.timeout()}

	var (
		imapClient *client.Client
		err        error
	)
	if c.config.UseTLS && !c.config.StartTLS {
		imapClient, err = client.DialWithDialerTLS(dialer, addr, tlsCfg)
	} else {
		imapClient, err = client.DialWithDialer(dialer, addr)
	}
	if err != nil {
		// go-imap drops the connection without closing it when the
		// greeting fails.
		if dialer.conn != nil {
			_ = dialer.conn.Close()
		}
		return nil, nil, err
	}

	if c.config.StartTLS {
		if err := imapClient.StartTLS(tlsCfg); err != nil {
			_ = imapClient.Logout()
			_ = dialer.conn.Close()
			return nil, nil, fmt.Errorf("starttls: %w", err)
		}
	}

	return imapClient, dialer.conn, nil
}

// Connect establishes connection to IMAP server
func (c *Client) Connect() error {
	addr := fmt.Sprintf("%s:%d", c.config.Host, c.config.Port)
	c.log.Debug().Str("addr", addr).Msg("connecting")

	tlsCfg, err := c.tlsConfig()
	if err != nil {
		return err
	}

	imapClient, conn, err := c.dial(addr, tlsCfg)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.client = imapClient
	c.conn = conn
	c.log.Info().Str("addr", addr).Msg("connected")

	// Login, still under the deadline the dial armed
	err = c.client.Login(c.config.Username, c.config.Password)
	c.conn.disarm()
	if err != nil {
		_ = c.Disconnect()
		return fmt.Errorf("login failed: %w", err)
	}

	c.log.Info().Str("username", c.config.Username).Msg("logged in")
	return nil
}

// Disconnect closes the IMAP connection
func (c *Client) Disconnect() error {
	if c.client == nil {
		return nil
	}
	c.conn.arm()
	err := c.client.Logout()
	// go-imap leaves the connection open when its reader stopped on an
	// error, the idle timeout included.
	_ = c.conn.Close()
	return err
}

// Report represents a DMARC report email
type Report struct {
	Subject string
	From    string
	Date    string
	// MessageID is the RFC 5322 Message-ID from the IMAP envelope: the one
	// key that finds the mail again on any server (SEARCH HEADER
	// Message-ID, doveadm search, Gmail's rfc822msgid:) and in the MTA log.
	MessageID string
	// UID is the message's IMAP UID in the fetched mailbox. It is only
	// stable there: a move to the processed mailbox assigns a new one.
	UID         uint32
	Attachments []Attachment
}

// Attachment represents an email attachment
type Attachment struct {
	Filename string
	Data     []byte
}

// FetchResult holds the fetched reports and the IDs of the messages read
type FetchResult struct {
	Reports []Report
	// MessageIDs are the IMAP UIDs of the messages read in this batch, as
	// MarkAsSeen and MoveMessages take them and as Report.UID carries them.
	MessageIDs []uint32
	// DeadletterIDs are the messages of the batch that carried no report at
	// all. The Maildir intake moves them to the deadletter mailbox instead of
	// cur/, so they are not fetched again as if nothing happened.
	DeadletterIDs []uint32
}

// FetchDMARCReports fetches DMARC reports from the mailbox
func (c *Client) FetchDMARCReports() (*FetchResult, error) {
	c.conn.arm()
	defer c.conn.disarm()

	// Select mailbox
	mbox, err := c.client.Select(c.config.Mailbox, false)
	if err != nil {
		return nil, fmt.Errorf("failed to select mailbox: %w", err)
	}

	if mbox.Messages == 0 {
		c.log.Info().Msg("no messages in mailbox")
		return &FetchResult{}, nil
	}

	// Search for unseen messages
	criteria := imap.NewSearchCriteria()
	criteria.WithoutFlags = []string{imap.SeenFlag}

	ids, err := c.client.Search(criteria)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	if len(ids) == 0 {
		c.log.Info().Msg("no new messages found")
		return &FetchResult{}, nil
	}

	c.log.Info().Int("count", len(ids)).Msg("found new messages")

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(ids...)

	messages := make(chan *imap.Message, 10)
	done := make(chan error, 1)

	// Peek, so the fetch itself sets no \Seen flag: the caller marks only
	// the messages whose reports it stored.
	section := &imap.BodySectionName{Peek: true}
	items := []imap.FetchItem{section.FetchItem(), imap.FetchEnvelope, imap.FetchFlags, imap.FetchUid}

	go func() {
		done <- c.client.Fetch(seqSet, items, messages)
	}()

	var reports []Report
	var messageIDs []uint32

	for msg := range messages {
		// A response without the UID this FETCH asks for is the server
		// announcing a flag change, not a message: Dovecot follows the first
		// read of a message with one that adds $HasAttachment.
		if msg.Uid == 0 {
			c.log.Debug().Uint32("seq", msg.SeqNum).Msg("skipping FETCH response without a UID")
			continue
		}
		r := msg.GetBody(section)
		if r == nil {
			c.log.Warn().Uint32("uid", msg.Uid).Msg("server didn't return message body")
			continue
		}
		messageIDs = append(messageIDs, msg.Uid)

		report := Report{
			Subject:   msg.Envelope.Subject,
			Date:      msg.Envelope.Date.String(),
			MessageID: msg.Envelope.MessageId,
			UID:       msg.Uid,
		}

		if len(msg.Envelope.From) > 0 {
			report.From = msg.Envelope.From[0].Address()
		}

		report.Attachments = c.collectAttachments(r, 0)

		// A message without a recognized report is still marked seen and
		// moved with the rest of the batch, so this line is the only trace
		// that a sender's report went unrecognized. message_id finds it
		// again anywhere; uid only until the batch is moved.
		if len(report.Attachments) == 0 {
			c.log.Warn().
				Str("message_id", report.MessageID).
				Uint32("uid", report.UID).
				Str("mailbox", c.config.Mailbox).
				Str("processed_mailbox", c.config.ProcessedMailbox).
				Str("from", report.From).
				Str("subject", report.Subject).
				Time("date", msg.Envelope.Date).
				Msg("no DMARC report attachment in message; it is marked seen or moved with the batch all the same")
			continue
		}
		reports = append(reports, report)
	}

	if err := <-done; err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}

	return &FetchResult{Reports: reports, MessageIDs: messageIDs}, nil
}

// MarkAsSeen sets \Seen on the messages with these UIDs
func (c *Client) MarkAsSeen(messageIDs []uint32) error {
	if len(messageIDs) == 0 {
		return nil
	}

	c.conn.arm()
	defer c.conn.disarm()

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(messageIDs...)

	item := imap.FormatFlagsOp(imap.AddFlags, true)
	flags := []interface{}{imap.SeenFlag}

	return c.client.UidStore(seqSet, item, flags, nil)
}

// MoveMessages moves the messages with these UIDs to a destination mailbox
// using COPY + DELETE + EXPUNGE
func (c *Client) MoveMessages(messageIDs []uint32, destMailbox string) error {
	if len(messageIDs) == 0 {
		return nil
	}

	c.conn.arm()
	defer c.conn.disarm()

	// Ensure destination mailbox exists (ignore error if it already exists)
	if err := c.client.Create(destMailbox); err != nil {
		c.log.Debug().Err(err).Str("mailbox", destMailbox).Msg("create mailbox (may already exist)")
	}

	seqSet := new(imap.SeqSet)
	seqSet.AddNum(messageIDs...)

	// Copy to destination mailbox
	if err := c.client.UidCopy(seqSet, destMailbox); err != nil {
		return fmt.Errorf("copy to %s: %w", destMailbox, err)
	}

	// Mark originals as deleted
	item := imap.FormatFlagsOp(imap.AddFlags, true)
	flags := []interface{}{imap.DeletedFlag}
	if err := c.client.UidStore(seqSet, item, flags, nil); err != nil {
		return fmt.Errorf("mark deleted: %w", err)
	}

	// Expunge deleted messages
	if err := c.client.Expunge(nil); err != nil {
		return fmt.Errorf("expunge: %w", err)
	}

	return nil
}

// maxNestDepth bounds recursion into forwarded/embedded messages.
const maxNestDepth = 4

// CollectAttachments walks a raw MIME message and returns the DMARC report
// attachments in it. It is exported for the Maildir intake, which holds whole
// messages on disk instead of an IMAP body.
func CollectAttachments(log *zerolog.Logger, r io.Reader) []Attachment {
	return (&Client{log: log}).collectAttachments(r, 0)
}

// collectAttachments walks a MIME message and returns DMARC report attachments,
// descending into embedded messages (Google reports relayed through Exchange or
// Outlook arrive as a message/rfc822 attachment wrapping the real .zip).
func (c *Client) collectAttachments(r io.Reader, depth int) []Attachment {
	if depth > maxNestDepth {
		c.log.Warn().Msg("max nesting depth reached; skipping embedded message")
		return nil
	}

	mr, err := mail.CreateReader(r)
	if err != nil {
		c.log.Warn().Err(err).Msg("failed to create mail reader")
		return nil
	}
	defer func() { _ = mr.Close() }()

	var attachments []Attachment
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.log.Warn().Err(err).Msg("error reading part")
			break
		}

		// Reports do not always arrive as a formal attachment: Fastmail
		// sends its aggregate reports with Content-Disposition: inline,
		// which go-message surfaces as *mail.InlineHeader (it uses the
		// same type for text/* parts with no disposition at all). Both
		// types wrap a message.Header, and AttachmentHeader.Filename
		// already reads the disposition filename with a Content-Type name
		// fallback, so wrap the inline header and leave the decision to
		// isDMARCAttachment below.
		var h *mail.AttachmentHeader
		inline := false
		switch ph := part.Header.(type) {
		case *mail.AttachmentHeader:
			h = ph
		case *mail.InlineHeader:
			h = &mail.AttachmentHeader{Header: ph.Header}
			inline = true
		default:
			continue
		}

		filename, _ := h.Filename()
		contentType, _, _ := h.ContentType()

		// An unnamed inline text part is the human-readable body of the
		// mail, not a report. Skip it before reading so a large HTML body
		// is neither buffered nor content-sniffed: a body that merely
		// quotes "<feedback" must not turn into an attachment.
		if inline && filename == "" && strings.HasPrefix(strings.ToLower(contentType), "text/") {
			continue
		}

		data, err := io.ReadAll(part.Body)
		if err != nil {
			c.log.Warn().Err(err).Msg("error reading attachment")
			continue
		}

		if isEmbeddedMessage(contentType, filename, data) {
			attachments = append(attachments, c.collectAttachments(bytes.NewReader(data), depth+1)...)
			continue
		}

		// Outlook's binary .msg (OLE compound file) needs a CFB reader;
		// log it instead of silently dropping. Add a parser if it shows up often.
		if bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0}) {
			c.log.Warn().Str("filename", filename).Msg("unsupported Outlook .msg (OLE) attachment; ask the sender to forward as .eml")
			continue
		}

		if isDMARCAttachment(filename, data) {
			attachments = append(attachments, Attachment{Filename: filename, Data: data})
		} else {
			c.log.Debug().
				Str("filename", filename).
				Str("content_type", contentType).
				Msg("skipping attachment that does not look like a DMARC report")
		}
	}

	return attachments
}

// isEmbeddedMessage reports whether the attachment is itself an email message.
func isEmbeddedMessage(contentType, filename string, data []byte) bool {
	if strings.HasPrefix(strings.ToLower(contentType), "message/rfc822") {
		return true
	}
	lower := strings.ToLower(filename)
	if !strings.HasSuffix(lower, ".eml") && !strings.HasSuffix(lower, ".msg") {
		return false
	}
	// .msg is ambiguous: rfc822 text from most relays, OLE binary from Outlook.
	return bytes.Contains(headOf(data), []byte(":"))
}

func headOf(data []byte) []byte {
	if len(data) > 512 {
		return data[:512]
	}
	return data
}

// isDMARCAttachment checks if an attachment is likely a DMARC report, by
// filename or — for senders using opaque names — by sniffing the content.
func isDMARCAttachment(filename string, data []byte) bool {
	lower := strings.ToLower(filename)
	if strings.HasSuffix(lower, ".xml") ||
		strings.HasSuffix(lower, ".gz") ||
		strings.HasSuffix(lower, ".zip") ||
		strings.Contains(lower, "dmarc") {
		return true
	}

	// Content sniff: gzip/zip magic, or a raw <feedback> document.
	return bytes.HasPrefix(data, []byte{0x1f, 0x8b}) ||
		bytes.HasPrefix(data, []byte("PK\x03\x04")) ||
		bytes.Contains(headOf(data), []byte("<feedback"))
}
