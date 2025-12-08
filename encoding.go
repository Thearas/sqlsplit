package sqlsplit

import (
	"bufio"
	"fmt"
	"os"

	"github.com/gogs/chardet"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func DetectEncoding(f *os.File, encoding ...string) (encoding.Encoding, error) {
	if len(encoding) > 0 && encoding[0] != "" {
		return getEncoding(encoding[0])
	}

	// detect encoding
	charset, err := detectCharset(bufio.NewReader(f))
	if err != nil {
		return nil, fmt.Errorf("cannot detect charset of file %s: %v", f.Name(), err)
	}
	if _, err = f.Seek(0, 0); err != nil {
		return nil, fmt.Errorf("cannot seek file %s: %v", f.Name(), err)
	}
	enc, err := getEncoding(charset)
	if err != nil {
		return nil, err
	}

	return enc, nil
}

func detectCharset(r *bufio.Reader) (string, error) {
	hdr, err := r.Peek(4096)
	if len(hdr) == 0 {
		return "", fmt.Errorf("cannot read file: %v", err)
	}
	ress, err := chardet.NewTextDetector().DetectAll(hdr)
	if err != nil {
		return "", fmt.Errorf("cannot detect encoding: %v", err)
	}

	for _, r := range ress {
		if r.Charset == "UTF-8" && r.Confidence > 90 {
			return "UTF-8", nil
		}
	}

	return ress[0].Charset, nil
}

func getEncoding(name string) (encoding.Encoding, error) {
	enc, err := htmlindex.Get(name)
	if err != nil {
		return nil, fmt.Errorf("invalid encoding: %s", name)
	}
	//nolint:revive
	switch enc {
	case simplifiedchinese.GBK:
		enc = simplifiedchinese.GB18030
	}

	return enc, nil
}
