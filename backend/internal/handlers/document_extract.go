package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const maxExtractedContentRunes = 200_000

func extractDocumentText(filePath string, commandName string) (string, error) {
	text, err := extractDocumentTextWithMarkItDown(filePath, commandName)
	if err == nil {
		return text, nil
	}

	if shouldConvertLegacyOffice(filePath) {
		convertedText, convertErr := extractLegacyOfficeText(filePath, commandName)
		if convertErr == nil {
			return convertedText, nil
		}
		return "", fmt.Errorf("markitdown failed: %w; libreoffice fallback failed: %w", err, convertErr)
	}

	return "", err
}

func extractDocumentTextWithMarkItDown(filePath string, commandName string) (string, error) {
	commandName = strings.TrimSpace(commandName)
	if commandName == "" {
		commandName = "markitdown"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, commandName, filePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return "", fmt.Errorf("run %s: %s", commandName, message)
	}

	return normalizeAndValidateExtractedText(string(output), filePath)
}

func extractLegacyOfficeText(filePath string, commandName string) (string, error) {
	if strings.EqualFold(filepath.Ext(filePath), ".doc") {
		text, err := extractDocTextWithAntiword(filePath)
		if err == nil {
			return text, nil
		}
	}

	soffice, err := findLibreOfficeCommand()
	if err != nil {
		return "", err
	}

	tempDir, err := os.MkdirTemp("", "radiofreq-office-convert-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tempDir)

	if err := convertOfficeFile(soffice, filePath, tempDir, "docx"); err == nil {
		if convertedPath := findConvertedFile(tempDir, ".docx"); convertedPath != "" {
			return extractDocumentTextWithMarkItDown(convertedPath, commandName)
		}
	}

	if err := convertOfficeFile(soffice, filePath, tempDir, "txt:Text"); err != nil {
		return "", err
	}
	convertedPath := findConvertedFile(tempDir, ".txt")
	if convertedPath == "" {
		return "", fmt.Errorf("libreoffice did not produce converted text")
	}

	payload, err := os.ReadFile(convertedPath)
	if err != nil {
		return "", err
	}
	return normalizeAndValidateExtractedText(string(payload), convertedPath)
}

func extractDocTextWithAntiword(filePath string) (string, error) {
	antiword, err := exec.LookPath("antiword")
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, antiword, "-m", "UTF-8", filePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return "", fmt.Errorf("run antiword: %s", message)
	}
	return normalizeAndValidateExtractedText(string(output), filePath)
}

func findLibreOfficeCommand() (string, error) {
	for _, command := range []string{"soffice", "libreoffice"} {
		path, err := exec.LookPath(command)
		if err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("soffice/libreoffice command not found")
}

func convertOfficeFile(command string, filePath string, outDir string, target string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, "--headless", "--convert-to", target, "--outdir", outDir, filePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = strings.TrimSpace(string(output))
		}
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("run %s: %s", command, message)
	}
	return nil
}

func findConvertedFile(dir string, ext string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if strings.EqualFold(filepath.Ext(path), ext) {
			return path
		}
	}
	return ""
}

func shouldConvertLegacyOffice(filePath string) bool {
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(filePath)))
	return ext == ".doc" || ext == ".wps" || ext == ".dot"
}

func normalizeAndValidateExtractedText(value string, filePath string) (string, error) {
	extracted := normalizeExtractedText(value)
	if extracted == "" {
		extracted = strings.TrimSpace(strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)))
	}
	if extracted == "" {
		return "", io.EOF
	}
	return truncateRunes(extracted, maxExtractedContentRunes), nil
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

func buildFallbackDocumentContent(title string, fileName string, snippet string) string {
	parts := make([]string, 0, 3)
	for _, value := range []string{title, fileName, snippet} {
		value = strings.TrimSpace(value)
		if value != "" {
			parts = append(parts, value)
		}
	}
	if len(parts) == 0 {
		return "document"
	}
	return strings.Join(parts, "\n")
}

func isMeaningfulText(value string) bool {
	return utf8.RuneCountInString(strings.TrimSpace(value)) > 0
}
