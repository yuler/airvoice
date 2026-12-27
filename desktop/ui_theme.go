package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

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
	StatusWaiting        string
	StatusConnecting     string
	StatusReconnecting   string
	StatusDisconnected   string
	StatusRelayError     string
	StatusConnected      string
	StatusConnectedCount string
	PairTitle            string
	PairSubtitle         string
	CopyLink             string
	Copied               string
	Refresh              string
	Disconnect           string
	SettingsTitle        string
	Language             string
	LangSystem           string
	LangZH               string
	LangEN               string
	Theme                string
	ThemeLight           string
	ThemeDark            string
	ThemeSystem          string
	EmptyLog             string
	RelaySection         string
	RelayOff             string
	RelayOfficial        string
	RelayCustom          string
	RelayOfficialHint    string
	RelayCustomHint      string
	RelayCopyDeploy      string
	RelayDeployCopied    string
	RelayPillOff          string
	RelayPillConnecting   string
	RelayPillError        string
	RelayRowLabel         string
	RelayTagOfficial      string
	RelayTagCustom        string
	RelayStatusConnecting string
	RelayStatusError      string
	ConnModeLAN           string
	ConnModeRelay         string
	Port                 string
	RelayURL             string
	RelayHint            string
	RelayAuthKey         string
	AutoStart            string
	Updates              string
	CheckUpdate          string
	Save                 string
	Back                 string
	Saved                string
	Refreshed            string
	LinkCopied           string
	QRError              string
	FirewallBlocked      string
	FirewallCopy         string
	FirewallRecheck      string
	FirewallCopied       string
	FirewallStillBlocked string
	FirewallLooksOpen    string
	AccessBanner         string
	AccessTitle          string
	AccessSubtitle       string
	AccessTargetLabel    string
	AccessDragHint       string
	AccessUpdateHint     string
	AccessOpenSettings   string
	AccessLater          string
	AccessGrantedToast   string
	TrayPinHint            string
	TrayPinDismiss         string
	VoiceHotkeySection     string
	VoiceHotkeyPlaceholder string
	VoiceHotkeyRecording   string
	VoiceHotkeyCancel      string
	VoiceHotkeyNeedMod     string
	VoiceHotkeyHint        string
	VoiceHotkeyClear       string
	VoiceHotkeyWaylandHint string
	VoiceHotkeyCopyCmd     string
	VoiceHotkeyCmdCopied   string
	VoiceDeviceLabel       string
	VoiceDeviceAuto        string
	VoiceDeviceOfflineFmt  string
	VoiceDeviceHint        string
	VoiceHotkeyRowLabel    string
	VoiceTargetBadge       string
	VoiceTargetSwitchLabel string
	VoiceTargetSetToastFmt string
	StorageSection         string
	StorageHint            string
	StorageClearBtn        string
	StorageClearConfirm    string
	StorageClearConfirmBtn string
	StorageCancel          string
	StorageClearedToast    string
	StatsTitle             string
	StatsTotalCount        string
	StatsTotalChars        string
	StatsStreak            string
	StatsDaysUnit          string
	StatsTrend             string
	StatsRange7D           string
	StatsRange30D          string
	StatsActiveHours       string
	StatsPeakHourFmt       string
	StatsDevices           string
	StatsEmpty             string
	StatsResetBtn          string
	StatsResetConfirm      string
	StatsResetConfirmBtn   string
	StatsResetDone         string
}

var stringsZH = uiStrings{
	StatusWaiting:        "等待手机连接",
	StatusConnecting:     "连接中...",
	StatusReconnecting:   "中继重连中...",
	StatusDisconnected:   "未连接",
	StatusRelayError:     "中继连接错误",
	StatusConnected:      "已连接",
	StatusConnectedCount: "已连接 · %d 台设备",
	PairTitle:            "配对设备",
	PairSubtitle:         "使用手机扫描二维码",
	CopyLink:             "复制配对链接",
	Copied:               "已复制",
	Refresh:              "刷新",
	Disconnect:           "断开连接",
	SettingsTitle:        "设置",
	Language:             "语言",
	LangSystem:           "跟随系统",
	LangZH:               "中文",
	LangEN:               "English",
	Theme:                "外观",
	ThemeLight:           "浅色",
	ThemeDark:            "深色",
	ThemeSystem:          "跟随系统",
	EmptyLog:             "暂无记录",
	RelaySection:         "跨网中继（与局域网同时运行）",
	RelayOff:             "关闭",
	RelayOfficial:        "官方中继",
	RelayCustom:          "自建中继",
	RelayOfficialHint:    "官方演示中继 (relay-airvoice.yuler.cc)，仅临时方便、不保证可靠性；日常请自建",
	RelayCustomHint:      "推荐自建：填写你的中继地址（wss://...），扫码自动带入手机端",
	RelayCopyDeploy:      "复制自建部署命令",
	RelayDeployCopied:    "自建部署命令已复制",
	RelayPillOff:          "中继: 关",
	RelayPillConnecting:   "中继连接中",
	RelayPillError:        "中继错误",
	RelayRowLabel:         "中继 · E2E",
	RelayTagOfficial:      "官方",
	RelayTagCustom:        "自定义",
	RelayStatusConnecting: "连接中",
	RelayStatusError:      "错误",
	ConnModeLAN:           "局域网",
	ConnModeRelay:         "中继 · E2E",
	Port:                 "局域网监听端口",
	RelayURL:             "中继服务器地址",
	RelayHint:            "例如 wss://relay.example.com/ws",
	RelayAuthKey:         "访问密钥（可选）",
	AutoStart:            "开机自启",
	Updates:              "软件更新 (OTA)",
	CheckUpdate:          "检查更新",
	Save:                 "保存设置",
	Back:                 "返回",
	Saved:                "设置已保存",
	Refreshed:            "配对码已更新",
	LinkCopied:           "配对链接已复制",
	QRError:              "生成二维码失败",
	FirewallBlocked:      "端口 %d 可能被防火墙（%s）拦截，局域网手机将无法连接。",
	FirewallCopy:         "复制命令",
	FirewallRecheck:      "重新检测",
	FirewallCopied:       "命令已复制",
	FirewallStillBlocked: "端口看起来仍被拦截",
	FirewallLooksOpen:    "端口看起来已放行",
	AccessBanner:         "未开启辅助功能权限 · 点击开启",
	AccessTitle:          "开启辅助功能权限",
	AccessSubtitle:       "自动粘贴文字需要 macOS 辅助功能权限",
	AccessTargetLabel:    "辅助功能",
	AccessDragHint:       "按住左侧图标，拖入系统设置的「辅助功能」列表",
	AccessUpdateHint:     "若更新后仍提示无权限，请在列表中先关闭再重新开启",
	AccessOpenSettings:   "打开系统设置",
	AccessLater:          "稍后再说",
	AccessGrantedToast:   "辅助功能权限已开启",
	TrayPinHint:            "Omarchy 会把没钉住的托盘图标收进箭头里。右键那个箭头，选择 Pin，Airvoice 会一直留在栏上，来消息时的图标变化也才看得见。",
	TrayPinDismiss:         "知道了",
	VoiceHotkeySection:     "远程语音快捷键",
	VoiceHotkeyPlaceholder: "点击录制快捷键",
	VoiceHotkeyRecording:   "请按下快捷键…",
	VoiceHotkeyCancel:      "取消",
	VoiceHotkeyNeedMod:     "请配合修饰键（Ctrl / Alt / Shift / Cmd）使用，或使用 F1–F24",
	VoiceHotkeyHint:        "点击后按下组合键即可设置，按 Esc 取消，Backspace 清空",
	VoiceHotkeyClear:       "清除",
	VoiceHotkeyWaylandHint: "Wayland 不支持应用内注册全局快捷键，请在系统或窗口管理器中自定义快捷键并绑定执行 airvoice trigger",
	VoiceHotkeyCopyCmd:     "复制 airvoice trigger",
	VoiceHotkeyCmdCopied:   "命令已复制",
	VoiceDeviceLabel:       "默认语音设备",
	VoiceDeviceAuto:        "自动（最近活跃）",
	VoiceDeviceOfflineFmt:  "%s（离线）",
	VoiceDeviceHint:        "优先触发所选设备；该设备离线时自动回退到其他在线手机",
	VoiceHotkeyRowLabel:    "远程语音",
	VoiceTargetBadge:       "语音目标",
	VoiceTargetSwitchLabel: "设为语音目标",
	VoiceTargetSetToastFmt: "已将 %s 设为语音目标",
	StorageSection:         "历史与缓存",
	StorageHint:            "清除历史文本与临时缓存，保留配对、设置与使用统计",
	StorageClearBtn:        "清除",
	StorageClearConfirm:    "确认清除历史与缓存？",
	StorageClearConfirmBtn: "确认清除",
	StorageCancel:          "取消",
	StorageClearedToast:    "历史与缓存已清除",
	StatsTitle:             "使用统计",
	StatsTotalCount:        "累计次数",
	StatsTotalChars:        "累计字数",
	StatsStreak:            "连续天数",
	StatsDaysUnit:          "天",
	StatsTrend:             "使用趋势",
	StatsRange7D:           "近 7 天",
	StatsRange30D:          "近 30 天",
	StatsActiveHours:       "活跃时段",
	StatsPeakHourFmt:       "高峰 %02d:00",
	StatsDevices:           "设备分布",
	StatsEmpty:             "暂无使用记录",
	StatsResetBtn:          "重置统计数据",
	StatsResetConfirm:      "确认清空所有统计数据？此操作不可恢复",
	StatsResetConfirmBtn:   "确认重置",
	StatsResetDone:         "统计数据已重置",
}

var stringsEN = uiStrings{
	StatusWaiting:        "Waiting for phone",
	StatusConnecting:     "Connecting...",
	StatusReconnecting:   "Reconnecting relay...",
	StatusDisconnected:   "Disconnected",
	StatusRelayError:     "Relay error",
	StatusConnected:      "Connected",
	StatusConnectedCount: "Connected · %d devices",
	PairTitle:            "Pair Device",
	PairSubtitle:         "Scan QR code with Airvoice mobile",
	CopyLink:             "Copy Link",
	Copied:               "Copied",
	Refresh:              "Refresh",
	Disconnect:           "Disconnect",
	SettingsTitle:        "Settings",
	Language:             "Language",
	LangSystem:           "System",
	LangZH:               "中文",
	LangEN:               "English",
	Theme:                "Appearance",
	ThemeLight:           "Light",
	ThemeDark:            "Dark",
	ThemeSystem:          "System",
	EmptyLog:             "No activity",
	RelaySection:         "Relay (runs alongside LAN)",
	RelayOff:             "Off",
	RelayOfficial:        "Official",
	RelayCustom:          "Custom",
	RelayOfficialHint:    "Demo official relay (relay-airvoice.yuler.cc) — temporary convenience only, no reliability guarantee; prefer self-hosting",
	RelayCustomHint:      "Recommended: enter your self-hosted relay URL (wss://...); embedded in QR for phone",
	RelayCopyDeploy:      "Copy self-host command",
	RelayDeployCopied:    "Self-host command copied",
	RelayPillOff:          "Relay: Off",
	RelayPillConnecting:   "Relay…",
	RelayPillError:        "Relay error",
	RelayRowLabel:         "Relay · E2E",
	RelayTagOfficial:      "Official",
	RelayTagCustom:        "Custom",
	RelayStatusConnecting: "Connecting",
	RelayStatusError:      "Error",
	ConnModeLAN:           "LAN",
	ConnModeRelay:         "Relay · E2E",
	Port:                 "LAN Port",
	RelayURL:             "Relay Server URL",
	RelayHint:            "e.g. wss://relay.example.com/ws",
	RelayAuthKey:         "Relay Auth Key (optional)",
	AutoStart:            "Launch at Login",
	Updates:              "App Updates (OTA)",
	CheckUpdate:          "Check",
	Save:                 "Save Settings",
	Back:                 "Back",
	Saved:                "Settings saved",
	Refreshed:            "Pairing code rotated",
	LinkCopied:           "Pairing link copied",
	QRError:              "Failed to generate QR",
	FirewallBlocked:      "Port %d may be blocked by your firewall (%s). Phones on your LAN won't connect until you allow it.",
	FirewallCopy:         "Copy command",
	FirewallRecheck:      "Recheck",
	FirewallCopied:       "Command copied",
	FirewallStillBlocked: "Port still looks blocked",
	FirewallLooksOpen:    "Port looks open",
	AccessBanner:         "Accessibility required · Setup",
	AccessTitle:          "Enable Accessibility",
	AccessSubtitle:       "macOS Accessibility is needed to auto-paste text",
	AccessTargetLabel:    "Accessibility",
	AccessDragHint:       "Drag the app icon into the Accessibility list",
	AccessUpdateHint:     "After an update, toggle Airvoice off and back on if needed",
	AccessOpenSettings:   "Open System Settings",
	AccessLater:          "Later",
	AccessGrantedToast:   "Accessibility enabled",
	TrayPinHint:            "Omarchy tucks unpinned tray icons behind the arrow. Right-click that arrow and choose Pin so Airvoice stays on the bar. Its icon change on a new message shows only then.",
	TrayPinDismiss:         "Got it",
	VoiceHotkeySection:     "Remote Voice Hotkey",
	VoiceHotkeyPlaceholder: "Click to record shortcut",
	VoiceHotkeyRecording:   "Press shortcut…",
	VoiceHotkeyCancel:      "Cancel",
	VoiceHotkeyNeedMod:     "Include a modifier (Ctrl / Alt / Shift / Cmd), or use F1–F24",
	VoiceHotkeyHint:        "Click and press a key combo to set. Esc cancels, Backspace clears.",
	VoiceHotkeyClear:       "Clear",
	VoiceHotkeyWaylandHint: "Wayland doesn't support in-app global shortcuts. Bind a custom shortcut in your WM/DE to run airvoice trigger.",
	VoiceHotkeyCopyCmd:     "Copy airvoice trigger",
	VoiceHotkeyCmdCopied:   "Command copied",
	VoiceDeviceLabel:       "Preferred Voice Device",
	VoiceDeviceAuto:        "Auto (most recent)",
	VoiceDeviceOfflineFmt:  "%s (offline)",
	VoiceDeviceHint:        "Prioritizes this phone; falls back to another connected phone if offline.",
	VoiceHotkeyRowLabel:    "Remote Voice",
	VoiceTargetBadge:       "Voice",
	VoiceTargetSwitchLabel: "Set as voice target",
	VoiceTargetSetToastFmt: "Voice target set to %s",
	StorageSection:         "History & Cache",
	StorageHint:            "Clears saved text history and cache. Keeps pairing, settings, and usage stats.",
	StorageClearBtn:        "Clear",
	StorageClearConfirm:    "Clear history and cache?",
	StorageClearConfirmBtn: "Clear",
	StorageCancel:          "Cancel",
	StorageClearedToast:    "History & cache cleared",
	StatsTitle:             "Usage Stats",
	StatsTotalCount:        "Total Sends",
	StatsTotalChars:        "Characters",
	StatsStreak:            "Streak",
	StatsDaysUnit:          "d",
	StatsTrend:             "Usage Trend",
	StatsRange7D:           "7 Days",
	StatsRange30D:          "30 Days",
	StatsActiveHours:       "Active Hours",
	StatsPeakHourFmt:       "Peak %02d:00",
	StatsDevices:           "Devices",
	StatsEmpty:             "No usage data yet",
	StatsResetBtn:          "Reset Statistics",
	StatsResetConfirm:      "Reset all usage statistics? This cannot be undone.",
	StatsResetConfirmBtn:   "Reset",
	StatsResetDone:         "Statistics reset",
}

func mygoTheme(dark bool) *ui.Theme {
	pal := lightPalette
	base := ui.LightTheme()
	hover, pressed := ui.Hex("#f0f0f0"), ui.Hex("#e4e4e4")
	if dark {
		pal = darkPalette
		base = ui.DarkTheme()
		hover, pressed = ui.Hex("#1a1b24"), ui.Hex("#262838")
	}
	t := *base
	t.Background = pal.BgPrimary
	t.Surface = pal.BgSecondary
	t.SurfaceHover = hover
	t.SurfacePressed = pressed
	t.Border = pal.Border
	t.Text = pal.PrimaryText
	t.TextMuted = pal.SecondaryText
	t.Accent = pal.AccentBlue
	t.AccentHover = ui.Hex("#1a82ff")
	t.AccentPressed = ui.Hex("#0058cc")
	t.AccentText = pal.White
	t.Danger = pal.Error
	t.Success = pal.Success
	t.Warning = pal.Warning
	return &t
}

func normalizeTheme(theme string) string {
	switch theme {
	case "light", "dark", "system":
		return theme
	default:
		return "system"
	}
}

func themeIndex(theme string) int {
	switch normalizeTheme(theme) {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func themeFromIndex(idx int) string {
	switch idx {
	case 1:
		return "light"
	case 2:
		return "dark"
	default:
		return "system"
	}
}

func getStrings(lang string) uiStrings {
	if lang == "en-US" {
		return stringsEN
	}
	return stringsZH
}

// displayLang resolves a saved "system" choice from the window locale.
func displayLang(chosen, locale string) string {
	switch chosen {
	case "en-US", "zh-CN":
		return chosen
	}
	if strings.HasPrefix(strings.ToLower(locale), "en") {
		return "en-US"
	}
	return "zh-CN"
}
