package files

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type Manager struct {
	rclonePath string
	remote     string
}

type FileEntry struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	IsDir    bool   `json:"is_dir"`
	ModTime  string `json:"mod_time"`
}

func New(rclonePath, remote string) *Manager {
	return &Manager{rclonePath: rclonePath, remote: remote}
}

// List returns files in a directory using rclone lsjson
func (m *Manager) List(dirPath string) ([]FileEntry, error) {
	remotePath := strings.TrimRight(m.remote, "/") + "/" + strings.Trim(dirPath, "/")

	cmd := exec.Command(m.rclonePath, "lsjson", remotePath)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("rclone lsjson failed: %w (stderr: %s)", err, output)
	}

	var entries []FileEntry
	if err := json.Unmarshal(output, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse rclone output: %w", err)
	}

	return entries, nil
}

// Download streams a file via rclone cat to the provided writer
func (m *Manager) Download(filePath string, w io.Writer) error {
	remotePath := strings.TrimRight(m.remote, "/") + "/" + strings.TrimLeft(filePath, "/")

	cmd := exec.Command(m.rclonePath, "cat", remotePath)
	cmd.Stdout = w
	cmd.Stderr = nil // discard rclone stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rclone cat failed: %w", err)
	}
	return nil
}

// Link generates a public share link via rclone link
func (m *Manager) Link(filePath string) (string, error) {
	remotePath := strings.TrimRight(m.remote, "/") + "/" + strings.TrimLeft(filePath, "/")

	cmd := exec.Command(m.rclonePath, "link", remotePath)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("rclone link failed: %w (output: %s)", err, output)
	}

	return strings.TrimSpace(string(output)), nil
}
