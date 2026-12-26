// Package documents turns untrusted uploads into searchable plain text with citations.
package documents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	MaxFileSize  = 10 << 20
	maxTextSize  = 4 << 20
	maxFragments = 5000
	chunkRunes   = 1000
)

var (
	ErrSize        = errors.New("Допустимо до 10 МБ на файл, до 4 МБ текста и до 5000 фрагментов")
	ErrFormat      = errors.New("Выберите PDF или текстовый файл TXT в кодировке UTF-8")
	ErrEmpty       = errors.New("В документе нет текста")
	ErrOCR         = errors.New("В PDF нет текстового слоя. Сначала распознайте текст с помощью OCR")
	ErrPDF         = errors.New("Не удалось прочитать PDF. Проверьте файл и защиту паролем")
	ErrUnavailable = errors.New("Обработка PDF недоступна. На сервере требуется пакет poppler-utils")
	ErrQuery       = errors.New("Введите от 1 до 12 слов для поиска, максимум 150 символов")
)

type Document struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Size      int        `json:"size"`
	CreatedAt string     `json:"createdAt"`
	Chunks    int        `json:"chunks"`
	Fragments []Fragment `json:"fragments,omitempty"`
}

type Fragment struct {
	DocumentID int64  `json:"documentId"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	Text       string `json:"text"`
}

func Extract(ctx context.Context, name string, data []byte) ([]Fragment, error) {
	if len(data) > MaxFileSize {
		return nil, ErrSize
	}
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 200 ||
		strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return nil, ErrFormat
	}
	isPDF := bytes.HasPrefix(data, []byte("%PDF-"))
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		if !isPDF {
			return nil, ErrFormat
		}
		text, err := pdfText(ctx, data)
		if err != nil {
			return nil, err
		}
		data = text
	case ".txt":
		if isPDF || !utf8.Valid(data) || bytes.IndexFunc(data, invalidControl) != -1 {
			return nil, ErrFormat
		}
	default:
		return nil, ErrFormat
	}
	if len(data) > maxTextSize {
		return nil, ErrSize
	}
	text := strings.TrimPrefix(string(data), "\uFEFF")
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var fragments []Fragment
	page := 0
	for part := range strings.SplitSeq(text, "\f") {
		if isPDF {
			page++
		}
		fragments = appendChunks(fragments, part, page)
		if len(fragments) > maxFragments {
			return nil, ErrSize
		}
	}
	if len(fragments) == 0 {
		if isPDF {
			return nil, ErrOCR
		}
		return nil, ErrEmpty
	}
	return fragments, nil
}

func invalidControl(r rune) bool {
	return unicode.IsControl(r) && r != '\r' && r != '\n' && r != '\t'
}

// Keep page breaks emitted by Poppler. Neither the file name nor its contents
// can become process arguments, shell code or a path on the server.
func pdfText(ctx context.Context, data []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-enc", "UTF-8", "-", "-")
	cmd.Stdin = bytes.NewReader(data)
	var output limitedText
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		switch {
		case output.overflow:
			return nil, ErrSize
		case errors.Is(err, exec.ErrNotFound):
			return nil, ErrUnavailable
		default:
			return nil, ErrPDF
		}
	}
	return output.buffer.Bytes(), nil
}

type limitedText struct {
	buffer   bytes.Buffer
	overflow bool
}

func (out *limitedText) Write(data []byte) (int, error) {
	if out.buffer.Len()+len(data) > maxTextSize {
		out.overflow = true
		return 0, ErrSize
	}
	return out.buffer.Write(data)
}

func appendChunks(result []Fragment, text string, page int) []Fragment {
	var chunk []rune
	first, last, lineNumber := 0, 0, 0
	flush := func() {
		if len(chunk) == 0 {
			return
		}
		var source string
		switch {
		case page > 0:
			source = fmt.Sprintf("Стр. %d", page)
		case first == last:
			source = fmt.Sprintf("Строка %d", first)
		default:
			source = fmt.Sprintf("Строки %d–%d", first, last)
		}
		result = append(result, Fragment{Source: source, Text: string(chunk)})
		chunk = chunk[:0]
	}
	for line := range strings.Lines(text) {
		lineNumber++
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		runes := []rune(line)
		if len(chunk)+1+len(runes) > chunkRunes {
			flush()
		}
		if len(chunk) > 0 {
			chunk = append(chunk, '\n')
		} else {
			first = lineNumber
		}
		last = lineNumber
		for len(runes) > chunkRunes {
			cut := chunkRunes
			for cut > chunkRunes/2 && !unicode.IsSpace(runes[cut]) {
				cut--
			}
			if cut == chunkRunes/2 {
				cut = chunkRunes
			}
			chunk = append(chunk, runes[:cut]...)
			flush()
			runes = runes[cut:]
		}
		chunk = append(chunk, runes...)
	}
	flush()
	return result
}

func Normalize(text string) string {
	return strings.ReplaceAll(strings.ToLower(text), "ё", "е")
}

// MatchExpression constructs an implicit AND of literal word prefixes.
// Punctuation and FTS operators from user input never enter the expression.
func MatchExpression(query string) (string, error) {
	if utf8.RuneCountInString(query) > 150 {
		return "", ErrQuery
	}
	terms := strings.FieldsFunc(Normalize(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	if len(terms) == 0 || len(terms) > 12 {
		return "", ErrQuery
	}
	for i := range terms {
		terms[i] += "*"
	}
	return strings.Join(terms, " "), nil
}
