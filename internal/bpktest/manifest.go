package bpktest

import (
	"errors"
	"fmt"
	"strings"
)

type manifestParser struct {
	data []byte
	i    int
	line int
}

func parseManifestPaths(data []byte) ([]string, error) {
	p := &manifestParser{data: data, line: 1}
	paths, err := p.manifest()
	if err != nil {
		return nil, fmt.Errorf("line %d: %w", p.line, err)
	}
	return paths, nil
}

func (p *manifestParser) manifest() ([]string, error) {
	var paths []string
	seenPaths := false
	for p.skipSpace(); !p.eof(); p.skipSpace() {
		key, err := p.assignedKey()
		if err != nil {
			return nil, err
		}
		switch {
		case key != "paths":
			err = p.skipValue()
		case seenPaths:
			err = errors.New("duplicate paths key")
		default:
			seenPaths = true
			paths, err = p.stringArray()
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if err := p.endOfLine(); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func (p *manifestParser) eof() bool { return p.i >= len(p.data) }

func (p *manifestParser) at(chars string) bool {
	return !p.eof() && strings.IndexByte(chars, p.data[p.i]) >= 0
}

func (p *manifestParser) advance() byte {
	c := p.data[p.i]
	p.i++
	if c == '\n' {
		p.line++
	}
	return c
}

func (p *manifestParser) skipBlanks() {
	for p.at(" \t") {
		p.advance()
	}
}

func (p *manifestParser) skipComment() {
	if p.at("#") {
		p.takeUntil("\n")
	}
}

func (p *manifestParser) skipSpace() {
	for p.at(" \t\r\n#") {
		p.skipComment()
		if !p.eof() {
			p.advance()
		}
	}
}

func (p *manifestParser) takeUntil(stop string) string {
	start := p.i
	for !p.eof() && !p.at(stop) {
		p.advance()
	}
	return string(p.data[start:p.i])
}

func (p *manifestParser) assignedKey() (string, error) {
	key := strings.TrimRight(p.takeUntil("=#\r\n"), " \t")
	if !isBareKey(key) {
		return "", fmt.Errorf("invalid key %q", key)
	}
	if !p.at("=") {
		return "", fmt.Errorf("expected '=' after %q", key)
	}
	p.advance()
	p.skipBlanks()
	return key, nil
}

func isBareKey(key string) bool {
	const keyChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-."
	return key != "" && strings.Trim(key, keyChars) == ""
}

func (p *manifestParser) skipValue() error {
	if strings.TrimSpace(p.takeUntil("#\r\n")) == "" {
		return errors.New("missing value")
	}
	return nil
}

func (p *manifestParser) endOfLine() error {
	p.skipBlanks()
	p.skipComment()
	if !p.eof() && !p.at("\r\n") {
		return fmt.Errorf("unexpected %q", p.data[p.i])
	}
	return nil
}

func (p *manifestParser) stringArray() ([]string, error) {
	if !p.at("[") {
		return nil, errors.New("expected '['")
	}
	p.advance()
	var values []string
	for p.skipSpace(); !p.at("]"); p.skipSpace() {
		value, err := p.arrayElement()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	p.advance()
	return values, nil
}

func (p *manifestParser) arrayElement() (string, error) {
	if p.eof() {
		return "", errors.New("unterminated array")
	}
	value, err := p.stringValue()
	if err != nil {
		return "", err
	}
	p.skipSpace()
	switch {
	case p.eof():
		return "", errors.New("unterminated array")
	case p.at(","):
		p.advance()
	case !p.at("]"):
		return "", fmt.Errorf("expected ',' or ']', got %q", p.data[p.i])
	}
	return value, nil
}

func (p *manifestParser) stringValue() (string, error) {
	if !p.at(`"`) {
		return "", errors.New("expected double-quoted string")
	}
	p.advance()
	var out strings.Builder
	for !p.eof() {
		c := p.advance()
		switch {
		case c == '"':
			return out.String(), nil
		case c == '\\':
			if !p.at(`"\`) {
				return "", errors.New("invalid escape")
			}
			c = p.advance()
		case c < 0x20:
			return "", errors.New("control character in string")
		}
		out.WriteByte(c)
	}
	return "", errors.New("unterminated string")
}
