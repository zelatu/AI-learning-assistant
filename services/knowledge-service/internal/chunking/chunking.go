package chunking

import (
	"fmt"
	"strings"
)

type Section struct {
	Heading string
	Content string
}

type Chunk struct {
	Content string
	Heading string
	Index   int
}

type Chunker struct {
	chunkSize    int
	chunkOverlap int
}

func New(chunkSize, chunkOverlap int) Chunker {
	if chunkSize <= 0 {
		chunkSize = 900
	}
	if chunkOverlap < 0 {
		chunkOverlap = 0
	}
	if chunkOverlap >= chunkSize {
		chunkOverlap = chunkSize / 4
	}
	return Chunker{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
	}
}

func (c Chunker) Split(sourceType, content string) []Chunk {
	sections := parseSections(sourceType, content)
	chunks := make([]Chunk, 0)
	index := 0

	for _, section := range sections {
		if strings.TrimSpace(section.Content) == "" {
			continue
		}
		parts := splitWithOverlap(section.Content, c.chunkSize, c.chunkOverlap)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			prefixed := part
			if section.Heading != "" {
				prefixed = fmt.Sprintf("%s\n%s", section.Heading, part)
			}
			chunks = append(chunks, Chunk{
				Content: prefixed,
				Heading: section.Heading,
				Index:   index,
			})
			index++
		}
	}

	if len(chunks) == 0 && strings.TrimSpace(content) != "" {
		chunks = append(chunks, Chunk{Content: strings.TrimSpace(content), Index: 0})
	}
	return chunks
}

func parseSections(sourceType, content string) []Section {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	if looksLikeMarkdown(sourceType, normalized) {
		return parseMarkdownSections(normalized)
	}
	return parseTextSections(normalized)
}

func looksLikeMarkdown(sourceType, content string) bool {
	if strings.EqualFold(strings.TrimSpace(sourceType), "markdown") || strings.EqualFold(strings.TrimSpace(sourceType), "md") {
		return true
	}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			return true
		}
	}
	return false
}

func parseMarkdownSections(content string) []Section {
	lines := strings.Split(content, "\n")
	sections := make([]Section, 0)
	currentHeading := ""
	currentBody := make([]string, 0)

	flush := func() {
		body := strings.TrimSpace(strings.Join(currentBody, "\n"))
		if currentHeading != "" || body != "" {
			sections = append(sections, Section{
				Heading: currentHeading,
				Content: body,
			})
		}
		currentBody = currentBody[:0]
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isHeading(trimmed) {
			flush()
			currentHeading = trimmed
			continue
		}
		currentBody = append(currentBody, line)
	}
	flush()
	return sections
}

func parseTextSections(content string) []Section {
	parts := strings.Split(content, "\n\n")
	sections := make([]Section, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			sections = append(sections, Section{Content: trimmed})
		}
	}
	if len(sections) == 0 && strings.TrimSpace(content) != "" {
		sections = append(sections, Section{Content: strings.TrimSpace(content)})
	}
	return sections
}

func isHeading(line string) bool {
	if line == "" || !strings.HasPrefix(line, "#") {
		return false
	}
	hashes := 0
	for _, r := range line {
		if r == '#' {
			hashes++
			continue
		}
		break
	}
	return hashes > 0 && hashes <= 6 && len(line) > hashes && line[hashes] == ' '
}

func splitWithOverlap(content string, chunkSize, overlap int) []string {
	if len(content) <= chunkSize {
		return []string{content}
	}

	parts := make([]string, 0)
	start := 0
	for start < len(content) {
		end := start + chunkSize
		if end >= len(content) {
			parts = append(parts, content[start:])
			break
		}

		split := strings.LastIndexAny(content[start:end], "\n .,!?:;")
		if split <= 0 {
			split = chunkSize
		}
		end = start + split
		parts = append(parts, strings.TrimSpace(content[start:end]))

		nextStart := end - overlap
		if nextStart <= start {
			nextStart = end
		}
		start = nextStart
	}
	return parts
}
