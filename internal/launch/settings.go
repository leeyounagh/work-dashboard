package launch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
)

// Settings are the user's own launch preferences, kept in
// ~/.work-dashboard/settings.json so they never ship with the app.
type Settings struct {
	// ClaudePermissionMode starts every dashboard Claude session in this
	// mode (claude --permission-mode), e.g. "bypassPermissions".
	ClaudePermissionMode string `json:"claudePermissionMode"`
	// ClaudeModel starts every dashboard Claude session on this model
	// (claude --model), e.g. "claude-opus-5-6" or an alias like "opus".
	ClaudeModel string `json:"claudeModel,omitempty"`
}

// permissionModes are the values claude --permission-mode accepts (claude 2.1.311).
var permissionModes = []string{"acceptEdits", "auto", "bypassPermissions", "dontAsk", "manual", "plan"}

func validPermissionMode(mode string) bool { return slices.Contains(permissionModes, mode) }

// modelPattern is a model ID or alias such as claude-opus-5-6 or opus[1m]: it
// must not start with "-", so it can never be read as another claude flag.
var modelPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._\[\]-]{0,63}$`)

func validModel(model string) bool { return modelPattern.MatchString(model) }

// LoadSettings reads the settings file. A missing file means the defaults;
// a broken one returns the defaults with an error to log.
func LoadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("설정 파일을 읽지 못했습니다: %w", err)
	}
	// PowerShell 5.1 writes UTF-8 with a BOM.
	data = bytes.TrimPrefix(data, []byte("ï»¿"))
	var s Settings
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // a misspelled key must not silently do nothing
	if err := dec.Decode(&s); err != nil {
		return Settings{}, fmt.Errorf("설정 파일 %s 형식이 올바르지 않습니다: %w", path, err)
	}
	if s.ClaudePermissionMode != "" && !validPermissionMode(s.ClaudePermissionMode) {
		return Settings{}, fmt.Errorf("claudePermissionMode %q 는 지원하지 않는 값입니다 (%v)", s.ClaudePermissionMode, permissionModes)
	}
	if s.ClaudeModel != "" && !validModel(s.ClaudeModel) {
		return Settings{}, fmt.Errorf("claudeModel %q 는 모델 ID 형식이 아닙니다 (예: claude-opus-5-6, opus)", s.ClaudeModel)
	}
	return s, nil
}
