package tui

import (
	"errors"
	"os"
	"strings"
	"syscall"

	"birthseed/internal/kernel"
)

func (m *Model) trLang(lang, key string) string {
	if c := m.client(); c != nil {
		if out := c.RenderTextRef(lang, kernel.NewTextRef(key, nil)); out != "" && !strings.HasPrefix(out, "[missing:") && out != key {
			return out
		}
	}
	return ""
}

// formatUIError maps domain, engine, or OS/IO errors into clean EN/RU localized player messages
// without leaking raw Go error strings, filesystem paths, or internal stack details.
func (m *Model) formatUIError(err error) string {
	if err == nil {
		return ""
	}
	if isOSFileError(err) {
		return m.formatFileIOError(err)
	}
	if c := m.client(); c != nil {
		return c.FormatCommandError(m.Lang, err)
	}
	return "Action currently unavailable."
}

// formatFileIOError translates OS/filesystem errors into clean EN/RU player messages without raw paths or errno strings.
func (m *Model) formatFileIOError(err error) string {
	if err == nil {
		return ""
	}
	if m.Lang == "ru" {
		if errors.Is(err, os.ErrInvalid) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.EISDIR) || errors.Is(err, syscall.ENAMETOOLONG) {
			if out := m.trLang("ru", "modern.err.invalid_input"); out != "" {
				return out
			}
		}
		if out := m.trLang("ru", "modern.err.server.persistence_failed"); out != "" {
			return out
		}
		if out := m.trLang("ru", "modern.err.unavailable"); out != "" {
			return out
		}
	}
	switch {
	case errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM):
		return "Permission denied while accessing file."
	case errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOENT):
		return "Target directory or file was not found."
	case errors.Is(err, syscall.ENOSPC):
		return "Not enough free disk space."
	case errors.Is(err, syscall.EROFS):
		return "Target location is read-only."
	case errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.EISDIR):
		return "Invalid file path."
	case errors.Is(err, syscall.ENAMETOOLONG):
		return "File path is too long."
	case errors.Is(err, os.ErrExist):
		return "File already exists."
	case errors.Is(err, os.ErrInvalid):
		return "Invalid file operation."
	default:
		return "Could not save or read file on disk."
	}
}

// formatPackError converts pack validation/loading errors into localized EN/RU summaries without leaking raw paths or Go internals.
func (m *Model) formatPackError(err error) string {
	if err == nil {
		return ""
	}
	if isOSFileError(err) {
		return m.formatFileIOError(err)
	}
	return m.formatPackErrorText(err.Error())
}

// formatPackErrorText classifies a pack validation error string into a clean localized EN/RU explanation.
func (m *Model) formatPackErrorText(raw string) string {
	if m.Lang == "ru" {
		if out := m.trLang("ru", "ui.packmgr.invalid"); out != "" {
			return out
		}
		if out := m.trLang("ru", "modern.err.invalid_input"); out != "" {
			return out
		}
	}
	low := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case low == "":
		return "Pack validation failed."
	case strings.Contains(low, "cycle") || strings.Contains(low, "circular"):
		return "Circular pack dependency detected."
	case strings.Contains(low, "missing") && strings.Contains(low, "dep"):
		return "Required dependency pack is missing."
	case strings.Contains(low, "duplicate"):
		return "Duplicate pack ID detected."
	case strings.Contains(low, "yaml") || strings.Contains(low, "unmarshal") || strings.Contains(low, "parse") || strings.Contains(low, "manifest"):
		return "Invalid pack manifest or data format."
	case strings.Contains(low, "override") || strings.Contains(low, "shadow") || strings.Contains(low, "builtin"):
		return "Pack cannot override built-in content without permission."
	case strings.Contains(low, "locale") || strings.Contains(low, "i18n") || strings.Contains(low, "translation"):
		return "Pack locale translation check failed."
	case strings.Contains(low, "not found") || strings.Contains(low, "no such file"):
		return "Selected pack could not be found."
	case strings.Contains(low, "permission"):
		return "Permission denied while reading pack."
	default:
		return "Pack failed validation or could not be loaded."
	}
}

func isOSFileError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrPermission) || errors.Is(err, os.ErrNotExist) ||
		errors.Is(err, os.ErrExist) || errors.Is(err, os.ErrInvalid) ||
		errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EROFS) ||
		errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.EISDIR) ||
		errors.Is(err, syscall.ENAMETOOLONG) || errors.Is(err, syscall.EACCES) ||
		errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.ENOENT) {
		return true
	}
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return true
	}
	var linkErr *os.LinkError
	if errors.As(err, &linkErr) {
		return true
	}
	var sysErr *os.SyscallError
	return errors.As(err, &sysErr)
}
