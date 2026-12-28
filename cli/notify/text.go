// Package notify shows transient desktop notifications for Airvoice errors.
package notify

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/protocol"
)

// Voice trigger error messages per UI language, keyed by error code.
var voiceErrorText = map[string]map[string]string{
	"en": {
		protocol.ErrCodeAppNotInForeground:    "Open Airvoice on your phone first",
		protocol.ErrCodeAccessibilityDisabled: "Enable the Airvoice Accessibility Service on your phone",
		protocol.ErrCodeNotCalibrated:         "Calibrate your keyboard's voice button on your phone",
		"keyboard_not_visible":                "Open the keyboard in Airvoice on your phone first",
		protocol.ErrCodePermissionDenied:      "Airvoice on your phone lacks microphone permission",
		protocol.ErrCodeSpeechUnavailable:     "Speech input is unavailable on your phone",
		protocol.ErrCodeNoCapableDevice:       "No connected phone supports remote voice trigger",
		protocol.ErrCodeTimeout:               "The phone did not respond in time",
		"daemon_unreachable":                  "Airvoice is not running",
		"fallback":                            "Voice trigger failed",
	},
	"zh-CN": {
		protocol.ErrCodeAppNotInForeground:    "请先在手机前台打开 Airvoice",
		protocol.ErrCodeAccessibilityDisabled: "请先在手机上开启 Airvoice 无障碍服务",
		protocol.ErrCodeNotCalibrated:         "请先在手机上校准输入法语音按钮",
		"keyboard_not_visible":                "请先在手机上拉起输入法键盘",
		protocol.ErrCodePermissionDenied:      "手机端 Airvoice 缺少麦克风权限",
		protocol.ErrCodeSpeechUnavailable:     "手机端语音输入不可用",
		protocol.ErrCodeNoCapableDevice:       "没有支持远程语音触发的已连接手机",
		protocol.ErrCodeTimeout:               "手机未及时响应",
		"daemon_unreachable":                  "Airvoice 未运行",
		"fallback":                            "语音触发失败",
	},
}

// ResolveLanguage maps a saved language setting to a catalog code ("en" or
// "zh-CN"). Empty (the default) and "system" follow ~/.config/omarchy/language,
// then $LANG.
func ResolveLanguage(setting string) string {
	lang, _ := config.NormalizeLanguage(setting)
	switch lang {
	case config.LanguageChinese:
		return "zh-CN"
	case config.LanguageEnglish:
		return "en"
	}
	if strings.HasPrefix(strings.ToLower(systemLanguage()), "zh") {
		return "zh-CN"
	}
	return "en"
}

func systemLanguage() string {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		if home, err := os.UserHomeDir(); err == nil {
			configHome = filepath.Join(home, ".config")
		}
	}
	if configHome != "" {
		if raw, err := os.ReadFile(filepath.Join(configHome, "omarchy", "language")); err == nil {
			if code := strings.TrimSpace(string(raw)); code != "" {
				return code
			}
		}
	}
	return os.Getenv("LANG")
}

// VoiceErrorText returns the localized text for a voice trigger error code.
// Unknown codes fall back to message, then to a generic failure text.
func VoiceErrorText(lang, code, message string) string {
	catalog, ok := voiceErrorText[lang]
	if !ok {
		catalog = voiceErrorText["en"]
	}
	if text, ok := catalog[strings.TrimSpace(code)]; ok {
		return text
	}
	if m := strings.TrimSpace(message); m != "" {
		return m
	}
	return catalog["fallback"]
}
