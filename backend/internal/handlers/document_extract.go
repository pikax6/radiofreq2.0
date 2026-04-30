package handlers

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/hex"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

const maxExtractedContentRunes = 200_000

func extractDocumentText(filePath string, ext string) (string, error) {
	normalizedExt := strings.ToLower(strings.TrimSpace(ext))

	var extracted string
	switch normalizedExt {
	case ".pdf":
		extracted = extractPDFText(filePath)
	case ".docx", ".docm", ".dotx":
		extracted = extractOOXMLText(filePath)
	case ".rtf":
		extracted = extractRTFText(filePath)
	default:
		extracted = extractBinaryText(filePath)
	}

	extracted = normalizeExtractedText(extracted)
	if extracted == "" {
		extracted = strings.TrimSpace(strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)))
	}
	if extracted == "" {
		return "", io.EOF
	}

	return truncateRunes(extracted, maxExtractedContentRunes), nil
}

func extractOOXMLText(filePath string) string {
	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return ""
	}
	defer reader.Close()

	type xmlDoc struct {
		name string
		data []byte
	}

	docs := make([]xmlDoc, 0)
	for _, file := range reader.File {
		name := strings.ToLower(strings.TrimSpace(file.Name))
		if !strings.HasPrefix(name, "word/") || !strings.HasSuffix(name, ".xml") {
			continue
		}
		if !isOOXMLTextPart(name) {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			continue
		}
		payload, readErr := io.ReadAll(io.LimitReader(rc, 4<<20))
		_ = rc.Close()
		if readErr != nil {
			continue
		}

		docs = append(docs, xmlDoc{name: name, data: payload})
	}

	if len(docs) == 0 {
		return ""
	}

	sort.Slice(docs, func(i int, j int) bool {
		pi := ooxmlPartPriority(docs[i].name)
		pj := ooxmlPartPriority(docs[j].name)
		if pi != pj {
			return pi < pj
		}
		return docs[i].name < docs[j].name
	})

	var builder strings.Builder
	for _, doc := range docs {
		text := extractWordXMLText(doc.data)
		if strings.TrimSpace(text) == "" {
			continue
		}

		if builder.Len() > 0 {
			builder.WriteByte('\n')
		}
		builder.WriteString(text)
	}

	return builder.String()
}

func isOOXMLTextPart(name string) bool {
	base := filepath.Base(name)
	if base == "document.xml" || base == "footnotes.xml" || base == "endnotes.xml" || base == "comments.xml" {
		return true
	}
	if strings.HasPrefix(base, "header") || strings.HasPrefix(base, "footer") {
		return true
	}
	return false
}

func ooxmlPartPriority(name string) int {
	base := filepath.Base(name)
	switch {
	case base == "document.xml":
		return 0
	case strings.HasPrefix(base, "header"):
		return 1
	case strings.HasPrefix(base, "footer"):
		return 2
	case base == "footnotes.xml":
		return 3
	case base == "endnotes.xml":
		return 4
	case base == "comments.xml":
		return 5
	default:
		return 10
	}
}

func extractWordXMLText(data []byte) string {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var builder strings.Builder
	insideText := false

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch value := token.(type) {
		case xml.StartElement:
			local := strings.ToLower(value.Name.Local)
			switch local {
			case "p", "br", "cr":
				builder.WriteByte('\n')
			case "tab":
				builder.WriteByte('\t')
			case "t":
				insideText = true
			}
		case xml.EndElement:
			if strings.EqualFold(value.Name.Local, "t") {
				insideText = false
				builder.WriteByte(' ')
			}
		case xml.CharData:
			if insideText {
				builder.Write(value)
			}
		}
	}

	return builder.String()
}

func extractRTFText(filePath string) string {
	payload, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}

	var builder strings.Builder
	for i := 0; i < len(payload); {
		ch := payload[i]
		switch ch {
		case '{', '}':
			i++
		case '\\':
			i = consumeRTFControl(payload, i, &builder)
		case '\r', '\n':
			builder.WriteByte('\n')
			i++
		default:
			builder.WriteByte(ch)
			i++
		}
	}

	return builder.String()
}

func consumeRTFControl(data []byte, start int, out *strings.Builder) int {
	i := start + 1
	if i >= len(data) {
		return i
	}

	c := data[i]
	if c == '\'' && i+2 < len(data) {
		if value, err := strconv.ParseInt(string(data[i+1:i+3]), 16, 32); err == nil {
			out.WriteByte(byte(value))
		}
		return i + 3
	}

	switch c {
	case '\\', '{', '}':
		out.WriteByte(c)
		return i + 1
	case '~':
		out.WriteByte(' ')
		return i + 1
	case '-', '_':
		return i + 1
	case '*':
		return i + 1
	case 'u':
		i++
		sign := 1
		if i < len(data) && data[i] == '-' {
			sign = -1
			i++
		}
		begin := i
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
		if begin < i {
			parsed, _ := strconv.Atoi(string(data[begin:i]))
			value := parsed * sign
			if value < 0 {
				value = 65536 + value
			}
			out.WriteRune(rune(value))
		}
		if i < len(data) {
			if data[i] == ' ' {
				i++
			} else {
				i++
			}
		}
		return i
	}

	for i < len(data) && ((data[i] >= 'a' && data[i] <= 'z') || (data[i] >= 'A' && data[i] <= 'Z')) {
		i++
	}
	if i < len(data) && (data[i] == '-' || (data[i] >= '0' && data[i] <= '9')) {
		if data[i] == '-' {
			i++
		}
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	}
	if i < len(data) && data[i] == ' ' {
		i++
	}
	return i
}

func extractPDFText(filePath string) string {
	payload, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}

	fragments := make([]string, 0)
	fragments = append(fragments, extractPDFTextFragments(payload)...)

	decodedStreams := extractPDFStreamPayloads(payload)
	for _, stream := range decodedStreams {
		fragments = append(fragments, extractPDFTextFragments(stream)...)
	}

	if len(fragments) == 0 {
		fallback := extractBinaryTextFromBytes(payload)
		if fallback != "" {
			fragments = append(fragments, fallback)
		}
	}

	return strings.Join(fragments, "\n")
}

func extractPDFStreamPayloads(data []byte) [][]byte {
	streams := make([][]byte, 0)
	for start := 0; start < len(data); {
		index := bytes.Index(data[start:], []byte("stream"))
		if index < 0 {
			break
		}

		streamStart := start + index + len("stream")
		if streamStart < len(data) && data[streamStart] == '\r' {
			streamStart++
		}
		if streamStart < len(data) && data[streamStart] == '\n' {
			streamStart++
		}

		endIndex := bytes.Index(data[streamStart:], []byte("endstream"))
		if endIndex < 0 {
			break
		}

		streamData := data[streamStart : streamStart+endIndex]
		if decoded := tryDecodeFlate(streamData); len(decoded) > 0 {
			streams = append(streams, decoded)
		}

		start = streamStart + endIndex + len("endstream")
	}

	return streams
}

func tryDecodeFlate(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}

	if decoded := decodeWithReader(func() (io.ReadCloser, error) {
		return io.NopCloser(flate.NewReader(bytes.NewReader(data))), nil
	}); len(decoded) > 0 {
		return decoded
	}

	return decodeWithReader(func() (io.ReadCloser, error) {
		return zlib.NewReader(bytes.NewReader(data))
	})
}

func decodeWithReader(factory func() (io.ReadCloser, error)) []byte {
	reader, err := factory()
	if err != nil {
		return nil
	}
	defer reader.Close()

	decoded, err := io.ReadAll(io.LimitReader(reader, 8<<20))
	if err != nil || len(decoded) == 0 {
		return nil
	}
	return decoded
}

func extractPDFTextFragments(data []byte) []string {
	result := make([]string, 0)

	result = append(result, extractPDFLiteralStrings(data)...)
	result = append(result, extractPDFHexStrings(data)...)
	return result
}

func extractPDFLiteralStrings(data []byte) []string {
	fragments := make([]string, 0)

	for i := 0; i < len(data); i++ {
		if data[i] != '(' {
			continue
		}

		i++
		depth := 1
		var builder bytes.Buffer

		for i < len(data) && depth > 0 {
			ch := data[i]
			if ch == '\\' {
				i = appendEscapedPDFChar(data, i, &builder)
				continue
			}
			if ch == '(' {
				depth++
				if depth > 1 {
					_ = builder.WriteByte(ch)
				}
				i++
				continue
			}
			if ch == ')' {
				depth--
				if depth == 0 {
					i++
					break
				}
				_ = builder.WriteByte(ch)
				i++
				continue
			}
			_ = builder.WriteByte(ch)
			i++
		}

		candidate := normalizeExtractedText(decodePossiblyUTF16(builder.Bytes()))
		if isMeaningfulFragment(candidate) {
			fragments = append(fragments, candidate)
		}
	}

	return fragments
}

func appendEscapedPDFChar(data []byte, index int, builder *bytes.Buffer) int {
	next := index + 1
	if next >= len(data) {
		return next
	}

	switch data[next] {
	case 'n':
		_ = builder.WriteByte('\n')
		return next + 1
	case 'r':
		_ = builder.WriteByte('\r')
		return next + 1
	case 't':
		_ = builder.WriteByte('\t')
		return next + 1
	case 'b':
		_ = builder.WriteByte('\b')
		return next + 1
	case 'f':
		_ = builder.WriteByte('\f')
		return next + 1
	case '(', ')', '\\':
		_ = builder.WriteByte(data[next])
		return next + 1
	case '\r':
		if next+1 < len(data) && data[next+1] == '\n' {
			return next + 2
		}
		return next + 1
	case '\n':
		return next + 1
	}

	if data[next] >= '0' && data[next] <= '7' {
		end := next + 1
		for end < len(data) && end-next <= 2 && data[end] >= '0' && data[end] <= '7' {
			end++
		}
		value, err := strconv.ParseInt(string(data[next:end]), 8, 32)
		if err == nil {
			_ = builder.WriteByte(byte(value))
		}
		return end
	}

	_ = builder.WriteByte(data[next])
	return next + 1
}

func extractPDFHexStrings(data []byte) []string {
	fragments := make([]string, 0)

	for i := 0; i < len(data); i++ {
		if data[i] != '<' {
			continue
		}
		if i+1 < len(data) && data[i+1] == '<' {
			continue
		}

		end := bytes.IndexByte(data[i+1:], '>')
		if end < 0 {
			break
		}

		raw := strings.TrimSpace(string(data[i+1 : i+1+end]))
		i += end + 1
		if raw == "" {
			continue
		}

		raw = strings.ReplaceAll(raw, " ", "")
		raw = strings.ReplaceAll(raw, "\n", "")
		raw = strings.ReplaceAll(raw, "\r", "")
		if len(raw)%2 == 1 {
			raw += "0"
		}
		decoded, err := hex.DecodeString(raw)
		if err != nil || len(decoded) == 0 {
			continue
		}

		candidate := normalizeExtractedText(decodePossiblyUTF16(decoded))
		if isMeaningfulFragment(candidate) {
			fragments = append(fragments, candidate)
		}
	}

	return fragments
}

func decodePossiblyUTF16(data []byte) string {
	if len(data) >= 2 {
		if data[0] == 0xFE && data[1] == 0xFF {
			return decodeUTF16BE(data[2:])
		}
		if data[0] == 0xFF && data[1] == 0xFE {
			return decodeUTF16LE(data[2:])
		}
	}

	zeroCount := 0
	for _, b := range data {
		if b == 0 {
			zeroCount++
		}
	}

	if zeroCount > len(data)/4 {
		if looksUTF16BE(data) {
			return decodeUTF16BE(data)
		}
		if looksUTF16LE(data) {
			return decodeUTF16LE(data)
		}
	}

	return decodeBytesBestEffort(data)
}

func looksUTF16BE(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	matches := 0
	checked := 0
	for i := 0; i+1 < len(data); i += 2 {
		checked++
		if data[i] == 0 && data[i+1] >= 32 && data[i+1] < 127 {
			matches++
		}
	}
	return checked > 0 && matches*2 >= checked
}

func looksUTF16LE(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	matches := 0
	checked := 0
	for i := 0; i+1 < len(data); i += 2 {
		checked++
		if data[i+1] == 0 && data[i] >= 32 && data[i] < 127 {
			matches++
		}
	}
	return checked > 0 && matches*2 >= checked
}

func decodeUTF16BE(data []byte) string {
	if len(data)%2 == 1 {
		data = data[:len(data)-1]
	}
	words := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		words = append(words, uint16(data[i])<<8|uint16(data[i+1]))
	}
	return string(utf16.Decode(words))
}

func decodeUTF16LE(data []byte) string {
	if len(data)%2 == 1 {
		data = data[:len(data)-1]
	}
	words := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		words = append(words, uint16(data[i+1])<<8|uint16(data[i]))
	}
	return string(utf16.Decode(words))
}

func extractBinaryText(filePath string) string {
	payload, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	return extractBinaryTextFromBytes(payload)
}

func extractBinaryTextFromBytes(payload []byte) string {
	fragments := make([]string, 0)
	fragments = append(fragments, extractPrintableByteRuns(payload)...)
	fragments = append(fragments, extractUTF16LERuns(payload)...)

	if len(fragments) == 0 {
		return ""
	}

	return strings.Join(fragments, "\n")
}

func extractPrintableByteRuns(payload []byte) []string {
	result := make([]string, 0)

	current := make([]byte, 0, 256)
	flush := func() {
		if len(current) == 0 {
			return
		}
		candidate := normalizeExtractedText(decodeBytesBestEffort(current))
		if isMeaningfulFragment(candidate) {
			result = append(result, candidate)
		}
		current = current[:0]
	}

	for _, b := range payload {
		if !isLikelyTextByte(b) {
			flush()
			continue
		}
		current = append(current, b)
	}
	flush()

	return result
}

func extractUTF16LERuns(payload []byte) []string {
	result := make([]string, 0)
	for i := 0; i+1 < len(payload); {
		if payload[i+1] != 0 {
			i++
			continue
		}
		if payload[i] < 32 || payload[i] > 126 {
			i++
			continue
		}

		start := i
		for i+1 < len(payload) && payload[i+1] == 0 && payload[i] >= 32 && payload[i] <= 126 {
			i += 2
		}

		run := payload[start:i]
		if len(run) < 16 {
			continue
		}

		candidate := normalizeExtractedText(decodeUTF16LE(run))
		if isMeaningfulFragment(candidate) {
			result = append(result, candidate)
		}
	}

	return result
}

func isMeaningfulFragment(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}

	runeCount := utf8.RuneCountInString(trimmed)
	if runeCount < 2 {
		return false
	}

	contentCount := 0
	for _, r := range trimmed {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.In(r, unicode.Han) {
			contentCount++
		}
	}

	return contentCount > 0
}

func normalizeExtractedText(value string) string {
	if value == "" {
		return ""
	}

	value = strings.ReplaceAll(value, "\u0000", " ")
	value = strings.ReplaceAll(value, "\r", "\n")

	lines := strings.Split(value, "\n")
	clean := make([]string, 0, len(lines))
	for _, line := range lines {
		normalized := strings.Join(strings.Fields(line), " ")
		if normalized == "" {
			continue
		}
		clean = append(clean, normalized)
	}

	return strings.TrimSpace(strings.Join(clean, "\n"))
}

func isLikelyTextByte(value byte) bool {
	if value == '\n' || value == '\r' || value == '\t' {
		return true
	}
	if value >= 32 && value != 127 {
		return true
	}
	return false
}

func decodeBytesBestEffort(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	type decodeCandidate struct {
		text  string
		score int
	}

	candidates := make([]decodeCandidate, 0, 6)
	seen := make(map[string]struct{})
	push := func(text string) {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return
		}
		if _, exists := seen[text]; exists {
			return
		}
		seen[text] = struct{}{}
		candidates = append(candidates, decodeCandidate{
			text:  text,
			score: scoreDecodedText(text),
		})
	}

	if utf8.Valid(data) {
		push(string(data))
	}

	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		push(string(data[3:]))
	}

	if len(data) >= 2 {
		if data[0] == 0xFE && data[1] == 0xFF {
			push(decodeUTF16BE(data[2:]))
		}
		if data[0] == 0xFF && data[1] == 0xFE {
			push(decodeUTF16LE(data[2:]))
		}
	}

	if looksUTF16BE(data) {
		push(decodeUTF16BE(data))
	}
	if looksUTF16LE(data) {
		push(decodeUTF16LE(data))
	}

	if decodedGB18030, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), data); err == nil {
		push(string(decodedGB18030))
	}

	push(strings.ToValidUTF8(string(data), " "))

	if len(candidates) == 0 {
		return ""
	}

	best := candidates[0]
	for _, item := range candidates[1:] {
		if item.score > best.score {
			best = item
		}
	}

	return best.text
}

func scoreDecodedText(value string) int {
	score := 0
	total := 0
	hanCount := 0
	replacementCount := 0
	mojibakeCount := 0

	for _, r := range value {
		total++
		switch {
		case r == utf8.RuneError || r == rune(0xFFFD):
			score -= 16
			replacementCount++
		case unicode.Is(unicode.Han, r):
			score += 9
			hanCount++
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			score += 4
		case unicode.IsSpace(r):
			score += 1
		case unicode.IsPunct(r):
			score += 1
		case unicode.IsControl(r):
			score -= 8
		default:
			score -= 1
		}

		if r >= 0x00C0 && r <= 0x00FF {
			mojibakeCount++
		}
	}

	if total == 0 {
		return -1000
	}

	if replacementCount*8 > total {
		score -= 120
	}
	if hanCount == 0 && mojibakeCount*3 > total {
		score -= 90
	}
	if strings.TrimSpace(value) == "" {
		score -= 300
	}

	return score
}

func truncateRunes(value string, max int) string {
	if max <= 0 {
		return ""
	}

	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func buildSnippetFromExtractedText(text string, fallback string) string {
	normalized := strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	if normalized == "" {
		return fallback
	}

	runes := []rune(normalized)
	if len(runes) > 120 {
		return string(runes[:120]) + "..."
	}
	return normalized
}
