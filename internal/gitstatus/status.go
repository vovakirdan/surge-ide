package gitstatus

import (
	"bufio"
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// State represents the git status of a file or directory.
type State uint8

const (
	StateNone  State = 0
	StateAdded State = 1 << iota
	StateModified
)

// DetectRoot returns the Git repository root for the provided path.
func DetectRoot(start string) (string, error) {
	cmd := exec.Command("git", "-C", start, "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(string(output))
	if root == "" {
		return "", errors.New("git root is empty")
	}
	return filepath.Clean(root), nil
}

// Collect returns git status indicators for files and directories.
func Collect(root string) (map[string]State, error) {
	cmd := exec.Command("git", "-C", root, "status", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	fileStatuses := make(map[string]State)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 3 {
			continue
		}
		status := line[:2]
		pathPart := strings.TrimSpace(line[3:])
		if pathPart == "" {
			continue
		}
		if strings.Contains(pathPart, " -> ") {
			parts := strings.Split(pathPart, " -> ")
			pathPart = strings.TrimSpace(parts[len(parts)-1])
		}
		state := classifyStatus(status)
		if state == StateNone {
			continue
		}
		full := filepath.Clean(filepath.Join(root, pathPart))
		fileStatuses[full] = fileStatuses[full] | state
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return propagateToDirectories(root, fileStatuses), nil
}

func classifyStatus(code string) State {
	code = strings.TrimSpace(code)
	st := StateNone
	if strings.ContainsAny(code, "AR?") {
		st |= StateAdded
	}
	if strings.ContainsRune(code, 'M') || strings.ContainsRune(code, 'D') {
		st |= StateModified
	}
	return st
}

func propagateToDirectories(root string, files map[string]State) map[string]State {
	result := make(map[string]State, len(files))
	root = filepath.Clean(root)
	for path, state := range files {
		path = filepath.Clean(path)
		result[path] |= state
		parent := filepath.Dir(path)
		for {
			if parent == "." || len(parent) < len(root) {
				break
			}
			result[parent] |= state
			if filepath.Clean(parent) == root {
				break
			}
			next := filepath.Dir(parent)
			if next == parent {
				break
			}
			parent = next
		}
	}
	return result
}
