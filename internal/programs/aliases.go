package programs

import "strings"

// aliases are the common names people search programs by that their Start
// Menu names don't contain, keyed by the lower-case Start Menu name: the
// short name, the executable's name or the name in another language. A
// name the fuzzy or acronym match already finds, as "chrome" for Google
// Chrome or "vsc" for Visual Studio Code, needs no alias.
var aliases = map[string][]string{
	// Editors and development tools.
	"visual studio code":            {"vscode", "vs code"},
	"visual studio code - insiders": {"vscode insiders", "code insiders"},
	"sublime text":                  {"subl"},
	"notepad++":                     {"npp", "notepad plus plus"},
	"github desktop":                {"git desktop"},
	"docker desktop":                {"docker"},
	"windows powershell":            {"ps", "pwsh"},
	"powershell 7":                  {"pwsh", "ps7"},
	"powershell 7 (x64)":            {"pwsh", "ps7"},
	"terminal":                      {"windows terminal", "wt"},
	"terminal preview":              {"windows terminal preview", "wt preview"},
	"windows terminal":              {"wt"},
	"command prompt":                {"cmd"},
	"windows subsystem for linux":   {"wsl"},

	// Windows tools, by their executables' names.
	"file explorer":             {"explorer"},
	"calculator":                {"calc"},
	"paint":                     {"mspaint"},
	"task manager":              {"taskmgr"},
	"registry editor":           {"regedit"},
	"control panel":             {"control"},
	"remote desktop connection": {"mstsc", "rdp"},
	"device manager":            {"devmgmt"},
	"event viewer":              {"eventvwr"},
	"services":                  {"services.msc"},
	"system information":        {"msinfo32"},
	"computer management":       {"compmgmt"},
	"disk cleanup":              {"cleanmgr"},
	"resource monitor":          {"resmon"},
	"system configuration":      {"msconfig"},
	"settings":                  {"ms-settings"},
	"windows security":          {"defender", "antivirus"},
	"snipping tool":             {"screenshot"},
	"microsoft store":           {"ms store", "app store"},

	// Office and everyday apps.
	"word":                 {"winword"},
	"microsoft word":       {"winword"},
	"powerpoint":           {"ppt"},
	"microsoft powerpoint": {"ppt"},
	"outlook":              {"mail", "email"},
	"microsoft edge":       {"msedge", "browser"},
	"google chrome":        {"browser"},
	"firefox":              {"browser"},
	"mozilla firefox":      {"browser"},
	"microsoft teams":      {"msteams"},

	// Chinese apps, by their English and pinyin names.
	"微信":         {"wechat", "weixin"},
	"企业微信":       {"wecom", "wxwork", "qiyeweixin"},
	"钉钉":         {"dingtalk", "dingding"},
	"飞书":         {"feishu", "lark"},
	"腾讯会议":       {"tencent meeting", "wemeet", "tengxunhuiyi"},
	"网易云音乐":      {"netease cloud music", "cloudmusic", "wangyiyun"},
	"qq音乐":       {"qqmusic"},
	"百度网盘":       {"baidu netdisk", "baidupan", "baiduwangpan"},
	"阿里云盘":       {"aliyundrive", "aliyunpan"},
	"夸克":         {"quark"},
	"wps office": {"wps"},
}

// Aliases returns the common names the program called name is also found
// by, or nil.
func Aliases(name string) []string { return aliases[strings.ToLower(name)] }
