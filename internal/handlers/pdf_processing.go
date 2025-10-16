package handlers

import (
	"bytes"
	"regexp"
	"strings"

	"rsc.io/pdf"
)

func extractText(pdfContent []byte) (string, error) {
	r := bytes.NewReader(pdfContent)
	p, err := pdf.NewReader(r, int64(len(pdfContent)))
	if err != nil {
		return "", err
	}

	var text strings.Builder
	for i := 1; i <= p.NumPage(); i++ {
		page := p.Page(i)
		content := page.Content()
		for _, txt := range content.Text {
			text.WriteString(txt.S)
		}
	}
	return text.String(), nil
}

func chunkText(text string, chunkSize int) []string {
	// Clean up the text.
	re := regexp.MustCompile(`\s+`)
	text = re.ReplaceAllString(text, " ")

	// Split the text into sentences.
	sentences := regexp.MustCompile(`[.,;]`).Split(text, -1)

	var chunks []string
	var currentChunk strings.Builder

	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) == 0 {
			continue
		}

		if currentChunk.Len()+len(sentence) > chunkSize {
			chunks = append(chunks, currentChunk.String())
			currentChunk.Reset()
		}
		currentChunk.WriteString(sentence)
		currentChunk.WriteString(" ")
	}

	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}
