package sqlsplit

import (
	"bufio"
	"bytes"
	"io"
	"iter"
	"os"
	"strings"
)

// SplitBytes is a convenience wrapper around SplitReader() that accepts
// a byte slice input.
func SplitBytes(b []byte) iter.Seq2[string, error] {
	return SplitReader(bytes.NewReader(b))
}

// SplitString is a convenience wrapper around SplitReader() that accepts
// a string input.
func SplitString(s string) iter.Seq2[string, error] {
	return SplitReader(strings.NewReader(s))
}

// SplitFile is a convenience wrapper around SplitReader() that opens
// the given file path and returns an iterator that will close the file
// when iteration completes or is stopped.
//
// With encoding detection and conversion (if not specified).
func SplitFile(filePath string, encoding ...string) (iter.Seq2[string, error], error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	enc, err := DetectEncoding(f, encoding...)
	if err != nil {
		return nil, err
	}
	r := enc.NewDecoder().Reader(f)

	inner := SplitReader(r)
	return func(yield func(string, error) bool) {
		defer func() { _ = f.Close() }()
		for s, err := range inner {
			if !yield(s, err) {
				return
			}
		}
	}, nil
}

// SplitFd is just a convenience wrapper around SplitReader().
//
// With encoding detection and conversion (if not specified).
func SplitFd(f *os.File, encoding ...string) (iter.Seq2[string, error], error) {
	enc, err := DetectEncoding(f, encoding...)
	if err != nil {
		return nil, err
	}
	r := enc.NewDecoder().Reader(f)
	return SplitReader(r), nil
}

// SplitReader is just a convenience wrapper around Split().
func SplitReader(r io.Reader, bufSize ...int) iter.Seq2[string, error] {
	if len(bufSize) > 0 && bufSize[0] > 0 {
		return Split(bufio.NewReaderSize(r, bufSize[0]))
	}
	return Split(bufio.NewReader(r))
}

// Split splits the input SQL statements from the given reader.
//
// When it read to EOF it yields the last SQL statement without any error
// even if it is not terminated by a semicolon.
func Split(r *bufio.Reader) iter.Seq2[string, error] {
	it := splitImpl(r)

	return func(yield func(string, error) bool) {
		for s, err := range it {
			if err == nil {
				s = strings.TrimSpace(s)
				if s == "" {
					continue
				}
			}

			if !yield(s, err) {
				return
			}
		}
	}
}

func splitImpl(r *bufio.Reader) iter.Seq2[string, error] {
	w := &strings.Builder{}

	return func(yield func(string, error) bool) {
		var prev byte
		yieldOnErr := func(err error) (shouldExit bool) {
			if err == nil {
				return false
			}
			if err == io.EOF {
				_ = yield(w.String(), nil)
				return true
			}
			return !yield(w.String(), err)
		}

		for {
			curr, err := r.ReadByte()
			if yieldOnErr(err) {
				return
			}
			w.WriteByte(curr)

			switch curr {
			case '#':
				// MySQL hash comment
				bs, err := r.ReadBytes('\n')
				w.Write(bs)
				if yieldOnErr(err) {
					return
				}
				prev = '\n'
			case '-':
				if prev == '-' {
					// line comment
					bs, err := r.ReadBytes('\n')
					w.Write(bs)
					if yieldOnErr(err) {
						return
					}
					prev = '\n'
				} else {
					prev = curr
				}
			case '*':
				if prev == '/' {
					// multiline comment
					for {
						bs, err := r.ReadBytes('/')
						w.Write(bs)
						if yieldOnErr(err) {
							return
						}
						if len(bs) >= 2 && bs[len(bs)-2] == '*' {
							break
						}
					}
				} else {
					prev = curr
				}
			case '\'', '"', '`':
				// string literal or identifier
				quote := curr
				for {
					bs, err := r.ReadBytes(quote)
					if yieldOnErr(err) {
						return
					}
					w.Write(bs)
					// Check for backslash escapes (not applicable to backticks).
					// Count consecutive backslashes before the quote.
					// If odd number, the quote is escaped; if even, it's not.
					if quote != '`' && len(bs) >= 2 {
						backslashCount := 0
						for i := len(bs) - 2; i >= 0 && bs[i] == '\\'; i-- {
							backslashCount++
						}
						if backslashCount%2 == 1 {
							continue
						}
					}

					next, err := r.ReadByte()
					if yieldOnErr(err) {
						return
					}
					if next == quote {
						w.WriteByte(next)
						continue
					}
					_ = r.UnreadByte()
					break
				}
				prev = quote
			case ';':
				// end of sql
				sql := w.String()
				w.Reset()
				if !yield(sql, nil) {
					return
				}
				prev = ';'
			default:
				prev = curr
			}
		}
	}
}
