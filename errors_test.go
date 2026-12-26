package letters_test

import (
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"testing"

	"github.com/go-letters/letters"
)

func TestMultipartDepthLimit(t *testing.T) {
	t.Parallel()

	nestedMessage := func(depth int) *strings.Reader {
		var msg strings.Builder
		for level := 1; level <= depth; level++ {
			fmt.Fprintf(
				&msg,
				"Content-Type: multipart/mixed; boundary=b%03d\r\n\r\n",
				level,
			)
			fmt.Fprintf(&msg, "--b%03d\r\n", level)
		}

		msg.WriteString("Content-Type: text/plain\r\n\r\nhello")

		for level := depth; level > 0; level-- {
			fmt.Fprintf(&msg, "\r\n--b%03d--", level)
		}

		msg.WriteString("\r\n")

		return strings.NewReader(msg.String())
	}

	for _, tc := range []struct {
		name    string
		limit   int
		options []letters.EmailParserOption
	}{
		{"default", 100, nil},
		{"lower", 2, []letters.EmailParserOption{letters.WithMaxMultipartDepth(2)}},
		{"higher", 101, []letters.EmailParserOption{letters.WithMaxMultipartDepth(101)}},
		{"non-positive", 100, []letters.EmailParserOption{
			letters.WithMaxMultipartDepth(0),
			letters.WithMaxMultipartDepth(-1),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			parser := letters.NewEmailParser(tc.options...)

			email, err := parser.Parse(nestedMessage(tc.limit))
			if err != nil {
				t.Fatalf("unexpected error at depth %d: %v", tc.limit, err)
			}

			if email.Text != "hello" {
				t.Errorf("expected innermost text, got %q", email.Text)
			}

			_, err = parser.Parse(nestedMessage(tc.limit + 1))
			if !errors.Is(err, letters.ErrMultipartDepthExceeded) {
				t.Fatalf("expected ErrMultipartDepthExceeded, got %v", err)
			}
		})
	}
}

func TestUnknownCharsetError(t *testing.T) {
	t.Parallel()

	const encodedAddress = "=?x-invalid?Q?Alice?= <alice@example.com>"

	header := mail.Header{"From": {encodedAddress}}
	_, err := letters.ParseAddressHeader(header, "From")

	if !errors.Is(err, letters.ErrUnknownCharset) {
		t.Fatalf("expected ErrUnknownCharset, got %v", err)
	}

	const expectedMessage = "letters.parsers.parseAddressHeader: " +
		"cannot decode address header \"=?x-invalid?Q?Alice?= <alice@example.com>\": " +
		"letters.decoders.decodeHeader: " +
		"cannot decode MIME-word-encoded header " +
		"\"=?x-invalid?Q?Alice?= <alice@example.com>\": " +
		"letters.decoders.decodeHeader.CharsetReader: " +
		"cannot lookup encoding x-invalid"

	if err.Error() != expectedMessage {
		t.Errorf(
			"unexpected error message: got %q, want %q",
			err,
			expectedMessage,
		)
	}
}

func TestParseEmailUnknownCharsetError(t *testing.T) {
	t.Parallel()

	rawEmail, err := os.Open(
		"tests/test_english_plaintext_unknown_charset.txt",
	)
	if err != nil {
		t.Fatalf("error while reading email from file: %s", err)
	}

	defer func() {
		if err := rawEmail.Close(); err != nil {
			t.Errorf("error while closing rawEmail: %s", err)
		}
	}()

	_, err = letters.NewEmailParser().Parse(rawEmail)

	if !errors.Is(err, letters.ErrUnknownCharset) {
		t.Fatalf("expected ErrUnknownCharset, got %v", err)
	}
}

func TestUnknownContentDispositionError(t *testing.T) {
	t.Parallel()

	_, err := letters.ParseContentDisposition("unexpected")
	if !errors.Is(err, letters.ErrUnknownContentDisposition) {
		t.Fatalf("expected ErrUnknownContentDisposition, got %v", err)
	}

	const expectedMessage = "letters.parsers.parseContentDisposition: " +
		"unknown Content-Disposition \"unexpected\""

	if err.Error() != expectedMessage {
		t.Errorf(
			"unexpected error message: got %q, want %q",
			err,
			expectedMessage,
		)
	}
}

func TestParseHeadersUnknownContentDispositionError(t *testing.T) {
	t.Parallel()

	header := mail.Header{"Content-Disposition": {"unexpected"}}
	_, err := letters.NewEmailParser().ParseHeaders(header)

	if !errors.Is(err, letters.ErrUnknownContentDisposition) {
		t.Fatalf("expected ErrUnknownContentDisposition, got %v", err)
	}

	const expectedMessage = "letters.parsers.ParseHeaders: " +
		"cannot parse Content-Disposition: " +
		"letters.parsers.parseContentDisposition: " +
		"unknown Content-Disposition \"unexpected\""

	if err.Error() != expectedMessage {
		t.Errorf(
			"unexpected error message: got %q, want %q",
			err,
			expectedMessage,
		)
	}
}

func TestUnknownContentTransferEncodingError(t *testing.T) {
	t.Parallel()

	_, err := letters.ParseContentTransferEncoding("unexpected")
	if !errors.Is(err, letters.ErrUnknownContentTransferEncoding) {
		t.Fatalf("expected ErrUnknownContentTransferEncoding, got %v", err)
	}

	const expectedMessage = "letters.parsers.parseContentTransferEncoding: " +
		"unknown Content-Transfer-Encoding \"unexpected\""

	if err.Error() != expectedMessage {
		t.Errorf(
			"unexpected error message: got %q, want %q",
			err,
			expectedMessage,
		)
	}
}
