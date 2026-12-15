// Package tasks — penyimpanan dan layanan attachment tugas.
package tasks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const MaxAttachmentBytes int64 = 10 * 1024 * 1024

var (
	ErrAttachmentInvalid  = errors.New("invalid attachment")
	ErrAttachmentTooLarge = errors.New("attachment exceeds 10 MB")
	ErrAttachmentNotFound = errors.New("attachment not found")
	ErrAttachmentExists   = errors.New("attachment already exists")
	ErrAttachmentStorage  = errors.New("attachment storage failed")
)

type attachmentMetadata struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	CreatedAt   string `json:"created_at"`
}

type attachmentStore struct {
	root string
	mu   sync.Mutex
}

func (s *attachmentStore) save(
	ownerID, workspaceID, attachmentID, filename string,
	contentType string,
	reader io.Reader,
) (*attachmentMetadata, error) {
	if err := validateAttachmentParts(ownerID, workspaceID, attachmentID, filename); err != nil {
		return nil, err
	}
	if strings.TrimSpace(s.root) == "" {
		return nil, ErrAttachmentStorage
	}

	root, err := filepath.Abs(s.root)
	if err != nil {
		return nil, fmt.Errorf("%w: absolute root: %v", ErrAttachmentStorage, err)
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, fmt.Errorf("%w: create root: %v", ErrAttachmentStorage, err)
	}
	workspaceDir := filepath.Join(root, ownerID, "workspaces", workspaceID)
	if err := ensureAttachmentDir(root, workspaceDir); err != nil {
		return nil, err
	}
	finalDir := filepath.Join(workspaceDir, attachmentID)

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Lstat(finalDir); err == nil {
		return nil, ErrAttachmentExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: inspect attachment: %v", ErrAttachmentStorage, err)
	}

	tempDir, err := os.MkdirTemp(workspaceDir, ".upload-*")
	if err != nil {
		return nil, fmt.Errorf("%w: create upload directory: %v", ErrAttachmentStorage, err)
	}
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.RemoveAll(tempDir)
		}
	}()

	payloadPath := filepath.Join(tempDir, "payload")
	payload, err := os.OpenFile(payloadPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("%w: create payload: %v", ErrAttachmentStorage, err)
	}

	first := make([]byte, 512)
	n, readErr := io.ReadFull(reader, first)
	if readErr != nil && !errors.Is(readErr, io.EOF) &&
		!errors.Is(readErr, io.ErrUnexpectedEOF) {
		_ = payload.Close()
		return nil, fmt.Errorf("%w: read payload: %v", ErrAttachmentStorage, readErr)
	}
	contentType = normalizeAttachmentContentType(contentType, first[:n])
	written, copyErr := io.Copy(
		payload,
		io.LimitReader(io.MultiReader(bytes.NewReader(first[:n]), reader), MaxAttachmentBytes+1),
	)
	if closeErr := payload.Close(); copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		return nil, fmt.Errorf("%w: write payload: %v", ErrAttachmentStorage, copyErr)
	}
	size := written
	if size > MaxAttachmentBytes {
		return nil, ErrAttachmentTooLarge
	}

	metadata := attachmentMetadata{
		ID:          attachmentID,
		WorkspaceID: workspaceID,
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339Nano),
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("%w: encode metadata: %v", ErrAttachmentStorage, err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "metadata.json"), encoded, 0o600); err != nil {
		return nil, fmt.Errorf("%w: write metadata: %v", ErrAttachmentStorage, err)
	}
	if err := os.Rename(tempDir, finalDir); err != nil {
		return nil, fmt.Errorf("%w: publish attachment: %v", ErrAttachmentStorage, err)
	}
	removeTemp = false
	return &metadata, nil
}

func (s *attachmentStore) open(
	ownerID, workspaceID, attachmentID, filename string,
) (*os.File, attachmentMetadata, error) {
	if err := validateAttachmentParts(ownerID, workspaceID, attachmentID, filename); err != nil {
		return nil, attachmentMetadata{}, err
	}
	root, err := filepath.Abs(s.root)
	if err != nil {
		return nil, attachmentMetadata{}, fmt.Errorf("%w: absolute root: %v", ErrAttachmentStorage, err)
	}
	finalDir := filepath.Join(root, ownerID, "workspaces", workspaceID, attachmentID)
	if err := ensureAttachmentPathWithinRoot(root, finalDir); err != nil {
		return nil, attachmentMetadata{}, err
	}
	if info, err := os.Lstat(finalDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, attachmentMetadata{}, ErrAttachmentNotFound
		}
		return nil, attachmentMetadata{}, fmt.Errorf("%w: inspect attachment: %v", ErrAttachmentStorage, err)
	} else if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, attachmentMetadata{}, ErrAttachmentNotFound
	}

	metadataBytes, err := os.ReadFile(filepath.Join(finalDir, "metadata.json"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, attachmentMetadata{}, ErrAttachmentNotFound
		}
		return nil, attachmentMetadata{}, fmt.Errorf("%w: read metadata: %v", ErrAttachmentStorage, err)
	}
	var metadata attachmentMetadata
	if err := json.Unmarshal(metadataBytes, &metadata); err != nil {
		return nil, attachmentMetadata{}, fmt.Errorf("%w: decode metadata: %v", ErrAttachmentStorage, err)
	}
	if metadata.ID != attachmentID ||
		metadata.WorkspaceID != workspaceID ||
		metadata.Filename != filename ||
		metadata.Size < 0 ||
		metadata.Size > MaxAttachmentBytes ||
		!validAttachmentContentType(metadata.ContentType) {
		return nil, attachmentMetadata{}, ErrAttachmentNotFound
	}

	payloadPath := filepath.Join(finalDir, "payload")
	info, err := os.Lstat(payloadPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, attachmentMetadata{}, ErrAttachmentNotFound
		}
		return nil, attachmentMetadata{}, fmt.Errorf("%w: inspect payload: %v", ErrAttachmentStorage, err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 ||
		info.Size() != metadata.Size {
		return nil, attachmentMetadata{}, ErrAttachmentNotFound
	}
	file, err := os.Open(payloadPath)
	if err != nil {
		return nil, attachmentMetadata{}, fmt.Errorf("%w: open payload: %v", ErrAttachmentStorage, err)
	}
	return file, metadata, nil
}

func ensureAttachmentDir(root, target string) error {
	if err := ensureAttachmentPathLexicallyWithinRoot(root, target); err != nil {
		return err
	}
	relative, err := filepath.Rel(root, target)
	if err != nil {
		return fmt.Errorf("%w: relative attachment path: %v", ErrAttachmentStorage, err)
	}
	current := root
	for _, component := range strings.Split(relative, string(os.PathSeparator)) {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(current, 0o750); err != nil {
				return fmt.Errorf("%w: create attachment directory: %v", ErrAttachmentStorage, err)
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("%w: inspect attachment directory: %v", ErrAttachmentStorage, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return ErrAttachmentStorage
		}
	}
	if err := ensureAttachmentPathWithinRoot(root, target); err != nil {
		return err
	}
	return nil
}

func ensureAttachmentPathWithinRoot(root, target string) error {
	if err := ensureAttachmentPathLexicallyWithinRoot(root, target); err != nil {
		return err
	}
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("%w: resolve root: %v", ErrAttachmentStorage, err)
	}
	canonicalTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrAttachmentNotFound
		}
		return fmt.Errorf("%w: resolve attachment path: %v", ErrAttachmentStorage, err)
	}
	relative, err := filepath.Rel(canonicalRoot, canonicalTarget)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return ErrAttachmentStorage
	}
	relative, err = filepath.Rel(root, target)
	if err != nil {
		return fmt.Errorf("%w: relative attachment path: %v", ErrAttachmentStorage, err)
	}
	current := root
	for _, component := range strings.Split(relative, string(os.PathSeparator)) {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return ErrAttachmentNotFound
			}
			return fmt.Errorf("%w: inspect attachment path: %v", ErrAttachmentStorage, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return ErrAttachmentStorage
		}
	}
	return nil
}

func ensureAttachmentPathLexicallyWithinRoot(root, target string) error {
	relative, err := filepath.Rel(root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return ErrAttachmentStorage
	}
	return nil
}

func validateAttachmentParts(ownerID, workspaceID, attachmentID, filename string) error {
	if !validAttachmentPathSegment(ownerID) ||
		!validAttachmentPathSegment(workspaceID) ||
		!validAttachmentID(attachmentID) ||
		!validAttachmentFilename(filename) {
		return ErrAttachmentInvalid
	}
	return nil
}

func validAttachmentPathSegment(value string) bool {
	return value != "" &&
		value != "." &&
		value != ".." &&
		len(value) <= 255 &&
		!strings.ContainsAny(value, `/\`) &&
		!containsControl(value)
}

func validAttachmentID(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' ||
			char == '_' {
			continue
		}
		return false
	}
	return true
}

func validAttachmentFilename(value string) bool {
	return validAttachmentPathSegment(value) &&
		len([]byte(value)) <= 255 &&
		utf8.ValidString(value)
}

func containsControl(value string) bool {
	for _, char := range value {
		if unicode.IsControl(char) {
			return true
		}
	}
	return false
}

func normalizeAttachmentContentType(value string, sample []byte) string {
	if mediaType, _, err := mime.ParseMediaType(value); err == nil && validAttachmentContentType(mediaType) {
		return mediaType
	}
	return http.DetectContentType(sample)
}

func validAttachmentContentType(value string) bool {
	return value != "" &&
		len(value) <= 255 &&
		!containsControl(value) &&
		!strings.Contains(value, ";")
}

func attachmentURL(ownerNamespace, workspaceID, attachmentID, filename string) string {
	return "/" + encodeAttachmentSegment(ownerNamespace) +
		"/api/tasks/attachments/" + encodeAttachmentSegment(workspaceID) +
		"/" + encodeAttachmentSegment(attachmentID) +
		"/" + encodeAttachmentSegment(filename)
}

func encodeAttachmentSegment(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
