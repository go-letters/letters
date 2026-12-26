package letters

import "errors"

var (
	// ErrMultipartDepthExceeded indicates that multipart nesting exceeded
	// the parser's configured limit.
	ErrMultipartDepthExceeded = errors.New(
		"letters.parsers.parsePart: maximum multipart nesting depth exceeded",
	)

	// ErrUnknownCharset indicates that a MIME header uses an unsupported charset.
	ErrUnknownCharset = errors.New(
		"letters.decoders.decodeHeader.CharsetReader: cannot lookup encoding",
	)

	// ErrUnknownContentDisposition indicates an unsupported Content-Disposition.
	ErrUnknownContentDisposition = errors.New(
		"letters.parsers.parseContentDisposition: unknown Content-Disposition",
	)

	// ErrUnknownContentTransferEncoding indicates an unsupported transfer encoding.
	ErrUnknownContentTransferEncoding = errors.New(
		"letters.parsers.parseContentTransferEncoding: unknown Content-Transfer-Encoding",
	)
)
