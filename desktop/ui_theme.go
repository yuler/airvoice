package main

import "github.com/egoist/mygo/ui"

// palette mirrors DESIGN.md color tokens for Light and Dark GUI themes.
type palette struct {
	PrimaryText   ui.Color
	SecondaryText ui.Color
	MutedText     ui.Color
	BgPrimary     ui.Color
	BgSecondary   ui.Color
	Border        ui.Color
	AccentBlue    ui.Color
	Success       ui.Color
	Warning       ui.Color
	Error         ui.Color
	Neutral       ui.Color
	White         ui.Color
}

var lightPalette = palette{
	PrimaryText:   ui.Hex("#171717"),
	SecondaryText: ui.Hex("#666666"),
	MutedText:     ui.Hex("#888888"),
	BgPrimary:     ui.Hex("#ffffff"),
	BgSecondary:   ui.Hex("#fafafa"),
	Border:        ui.Hex("#eaeaea"),
	AccentBlue:    ui.Hex("#006efe"),
	Success:       ui.Hex("#28a948"),
	Warning:       ui.Hex("#ffae00"),
	Error:         ui.Hex("#fc0035"),
	Neutral:       ui.Hex("#8f8f8f"),
	White:         ui.Hex("#ffffff"),
}

var darkPalette = palette{
	PrimaryText:   ui.Hex("#ededed"),
	SecondaryText: ui.Hex("#a0a0a0"),
	MutedText:     ui.Hex("#666666"),
	BgPrimary:     ui.Hex("#000000"),
	BgSecondary:   ui.Hex("#0d0e15"),
	Border:        ui.Hex("#2e2e2e"),
	AccentBlue:    ui.Hex("#006efe"),
	Success:       ui.Hex("#00ac3a"),
	Warning:       ui.Hex("#ffae00"),
	Error:         ui.Hex("#e2162a"),
	Neutral:       ui.Hex("#8f8f8f"),
	White:         ui.Hex("#ffffff"),
}

type uiStrings struct {
	StatusWaiting      string
	StatusConnecting   string
	StatusReconnecting string
	StatusDisconnected string
	StatusRelayError   string
	StatusConnected    string
	PairTitle          string
	PairSubtitle       string
	CopyLink           string
	Copied             string
	Refresh            string
	Disconnect         string
	SettingsTitle      string
	Language           string
	LangZH             string
	LangEN             string
	Theme              string
	ThemeLight         string
	ThemeDark          string
	ConnectionMode     string
	ModeLAN            string
	ModeRelay          string
	Port               string
	RelayURL           string
	RelayHint          string
	RelayAuthKey       string
	AutoStart          string
	Updates            string
	CheckUpdate        string
	Save               string
	Back               string
	Saved              string
	Refreshed          string
	LinkCopied         string
	QRError            string
}

var stringsZH = uiStrings{
	StatusWaiting:      "等待手机连接",
	StatusConnecting:   "连接中...",
	StatusReconnecting: "中继重连中...",
	StatusDisconnected: "未连接",
	StatusRelayError:   "中继连接错误",
	StatusConnected:    "已连接",
	PairTitle:          "配对设备",
	PairSubtitle:       "使用手机扫描二维码",
	CopyLink:           "复制配对链接",
	Copied:             "已复制",
	Refresh:            "刷新",
	Disconnect:         "断开连接",
	SettingsTitle:      "设置",
	Language:           "语言",
	LangZH:             "中文",
	LangEN:             "English",
	Theme:              "外观",
	ThemeLight:         "浅色",
	ThemeDark:          "深色",
	ConnectionMode:     "连接模式",
	ModeLAN:            "局域网",
	ModeRelay:          "中继 · E2E",
	Port:               "监听端口",
	RelayURL:           "中继服务器地址",
	RelayHint:          "留空使用官方免费中继",
	RelayAuthKey:       "访问密钥（可选）",
	AutoStart:          "开机自启",
	Updates:            "软件更新 (OTA)",
	CheckUpdate:        "检查更新",
	Save:               "保存设置",
	Back:               "返回",
	Saved:              "设置已保存",
	Refreshed:          "配对码已更新",
	LinkCopied:         "配对链接已复制",
	QRError:            "生成二维码失败",
}

var stringsEN = uiStrings{
	StatusWaiting:      "Waiting for phone",
	StatusConnecting:   "Connecting...",
	StatusReconnecting: "Reconnecting relay...",
	StatusDisconnected: "Disconnected",
	StatusRelayError:   "Relay error",
	StatusConnected:    "Connected",
	PairTitle:          "Pair Device",
	PairSubtitle:       "Scan QR code with Airvoice mobile",
	CopyLink:           "Copy Link",
	Copied:             "Copied",
	Refresh:            "Refresh",
	Disconnect:         "Disconnect",
	SettingsTitle:      "Settings",
	Language:           "Language",
	LangZH:             "中文",
	LangEN:             "English",
	Theme:              "Appearance",
	ThemeLight:         "Light",
	ThemeDark:          "Dark",
	ConnectionMode:     "Connection Mode",
	ModeLAN:            "LAN",
	ModeRelay:          "Relay · E2E",
	Port:               "Port",
	RelayURL:           "Relay Server URL",
	RelayHint:          "Leave blank for public relay",
	RelayAuthKey:       "Relay Auth Key (optional)",
	AutoStart:          "Launch at Login",
	Updates:            "App Updates (OTA)",
	CheckUpdate:        "Check",
	Save:               "Save Settings",
	Back:               "Back",
	Saved:              "Settings saved",
	Refreshed:          "Pairing code rotated",
	LinkCopied:         "Pairing link copied",
	QRError:            "Failed to generate QR",
}

func getStrings(lang string) uiStrings {
	if lang == "en-US" {
		return stringsEN
	}
	return stringsZH
}
