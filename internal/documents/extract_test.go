package documents

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestExtractText(t *testing.T) {
	text := "\uFEFF\r\nСверить накладную.\r\n\r\nПересчитать товар.\r\n" + strings.Repeat("ё", 1500)
	fragments, err := Extract(t.Context(), "Склад.TXT", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(fragments) != 3 || fragments[0].Source != "Строки 2–4" ||
		fragments[1].Source != "Строка 5" || fragments[2].Source != "Строка 5" {
		t.Fatalf("unexpected line ranges: %v", fragments)
	}
	if fragments[1].Text+fragments[2].Text != strings.Repeat("ё", 1500) {
		t.Fatal("Unicode text lost at fragment boundary")
	}
	for _, f := range fragments {
		if !utf8.ValidString(f.Text) || utf8.RuneCountInString(f.Text) > chunkRunes {
			t.Fatal("invalid chunk")
		}
	}
}

func TestRejectInvalidFiles(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want error
	}{
		{"data.txt", []byte("   \n"), ErrEmpty},
		{"data.pdf", []byte("Fake"), ErrFormat},
		{"binary.txt", []byte{0, 1, 2}, ErrFormat},
		{"data.txt", []byte{0xfe, 0xff}, ErrFormat},
		{"data.txt", []byte("%PDF-1.7"), ErrFormat},
		{"data.exe", []byte("text"), ErrFormat},
		{"large.txt", make([]byte, MaxFileSize+1), ErrSize},
		{"../data.txt", []byte("text"), ErrFormat},
	} {
		if _, err := Extract(t.Context(), tc.name, tc.data); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestExtractPDF(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("install poppler-utils for PDF integration tests")
	}
	data, err := os.ReadFile("../../ARD_notice.pdf")
	if err != nil {
		t.Fatal(err)
	}
	parts, err := Extract(t.Context(), "ARD_notice.pdf", data)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) < 2 || parts[0].Source != "Стр. 1" ||
		!strings.Contains(parts[0].Text, "Архитектура") || parts[len(parts)-1].Source != "Стр. 6" {
		t.Fatal("page references or Cyrillic missing")
	}
	if _, err := Extract(t.Context(), "invalid.pdf", []byte("%PDF-1.3\ninvalid")); !errors.Is(err, ErrPDF) {
		t.Fatalf("expected invalid PDF error, got %v", err)
	}
	// A single blank page has the same empty text layer as an image-only scan.
	blank := "%PDF-1.4\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n" +
		"2 0 obj << /Type /Pages /Count 1 /Kids [3 0 R] >> endobj\n" +
		"3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >> endobj\n" +
		"trailer << /Size 4 /Root 1 0 R >>\n%%EOF"
	if _, err := Extract(context.Background(), "scan.pdf", []byte(blank)); !errors.Is(err, ErrOCR) {
		t.Fatalf("expected OCR hint, got %v", err)
	}
}
