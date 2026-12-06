package region

import (
	"fmt"
	"strings"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

// Preset combines OS localization metadata with representative coordinates and naming pools.
type Preset struct {
	store.LocaleConfig
	City            string   `json:"city"`
	Latitude        float64  `json:"latitude"`
	Longitude       float64  `json:"longitude"`
	Timezones       []string `json:"timezones"`
	HostnamePrefix  []string `json:"hostname_prefix"`
	UsernamePool    []string `json:"username_pool"`
	ClaudeSupported bool     `json:"claude_supported"`
	Notes           string   `json:"notes,omitempty"`
}

var catalog = []Preset{
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "US-CA", CountryCode: "US", CountryName: "United States (West / California)", NativeName: "English (United States)", Flag: "🇺🇸",
			Timezone: "America/Los_Angeles", Locale: "en_US.UTF-8", LanguageEnv: "en_US:en",
			LCTime: "en_US.UTF-8", LCMonetary: "en_US.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_US.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-US,en;q=0.9", BrowserLang: "en-US",
			NTPServers:     []string{"0.us.pool.ntp.org", "1.us.pool.ntp.org", "2.us.pool.ntp.org"},
			APTMirror:      "http://ftp.us.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core", "fonts-roboto"},
			LocalePackages: []string{"locales", "hunspell-en-us"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "San Jose", Latitude: 37.3382, Longitude: -121.8863,
		Timezones:       []string{"America/Los_Angeles", "America/Phoenix", "America/Anchorage", "Pacific/Honolulu"},
		HostnamePrefix:  []string{"bayview", "pacific", "sierra", "redwood", "oakland", "devbox"},
		UsernamePool:    []string{"alex", "jordan", "taylor", "morgan", "casey", "devon", "ethan"},
		ClaudeSupported: true, Notes: "美西低延迟节点首选，Letter 纸张、12h 制、美式英语。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "US-NY", CountryCode: "US", CountryName: "United States (East / New York)", NativeName: "English (United States)", Flag: "🇺🇸",
			Timezone: "America/New_York", Locale: "en_US.UTF-8", LanguageEnv: "en_US:en",
			LCTime: "en_US.UTF-8", LCMonetary: "en_US.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_US.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-US,en;q=0.9", BrowserLang: "en-US",
			NTPServers:     []string{"0.us.pool.ntp.org", "1.us.pool.ntp.org", "time.nist.gov"},
			APTMirror:      "http://ftp.us.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core", "fonts-roboto"},
			LocalePackages: []string{"locales", "hunspell-en-us"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "New York", Latitude: 40.7128, Longitude: -74.0060,
		Timezones:       []string{"America/New_York", "America/Detroit", "America/Indiana/Indianapolis"},
		HostnamePrefix:  []string{"hudson", "brooklyn", "liberty", "midtown", "metro", "workstation"},
		UsernamePool:    []string{"daniel", "ryan", "claire", "nathan", "hannah", "lucas"},
		ClaudeSupported: true, Notes: "美东节点（纽约/弗吉尼亚/迈阿密/波士顿），EST/EDT 时区。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "US-IL", CountryCode: "US", CountryName: "United States (Central / Chicago)", NativeName: "English (United States)", Flag: "🇺🇸",
			Timezone: "America/Chicago", Locale: "en_US.UTF-8", LanguageEnv: "en_US:en",
			LCTime: "en_US.UTF-8", LCMonetary: "en_US.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_US.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-US,en;q=0.9", BrowserLang: "en-US",
			NTPServers:     []string{"0.us.pool.ntp.org", "1.us.pool.ntp.org"},
			APTMirror:      "http://ftp.us.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-us"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Chicago", Latitude: 41.8781, Longitude: -87.6298,
		Timezones:       []string{"America/Chicago", "America/Denver"},
		HostnamePrefix:  []string{"lakeshore", "midwest", "prairie", "austin", "dallas"},
		UsernamePool:    []string{"mason", "logan", "olivia", "caleb", "grace"},
		ClaudeSupported: true, Notes: "美中节点（芝加哥/达拉斯/休斯顿/奥斯汀），CST/CDT 时区。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "US-WA", CountryCode: "US", CountryName: "United States (Seattle)", NativeName: "English (United States)", Flag: "🇺🇸",
			Timezone: "America/Los_Angeles", Locale: "en_US.UTF-8", LanguageEnv: "en_US:en",
			LCTime: "en_US.UTF-8", LCMonetary: "en_US.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_US.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-US,en;q=0.9", BrowserLang: "en-US",
			NTPServers:     []string{"0.us.pool.ntp.org", "1.us.pool.ntp.org"},
			APTMirror:      "http://ftp.us.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-us"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Seattle", Latitude: 47.6062, Longitude: -122.3321,
		Timezones:       []string{"America/Los_Angeles"},
		HostnamePrefix:  []string{"cascade", "rainier", "puget", "emerald", "olympia"},
		UsernamePool:    []string{"owen", "aaron", "chloe", "isaac", "maya"},
		ClaudeSupported: true, Notes: "西雅图/波特兰节点。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "JP", CountryCode: "JP", CountryName: "Japan", NativeName: "日本語 (日本)", Flag: "🇯🇵",
			Timezone: "Asia/Tokyo", Locale: "ja_JP.UTF-8", LanguageEnv: "ja_JP:ja",
			LCTime: "ja_JP.UTF-8", LCMonetary: "ja_JP.UTF-8", LCNumeric: "ja_JP.UTF-8", LCPaper: "ja_JP.UTF-8",
			KeyboardLayout: "jp", AcceptLanguage: "ja,en-US;q=0.9,en;q=0.8", BrowserLang: "ja",
			NTPServers:     []string{"ntp.nict.jp", "0.jp.pool.ntp.org", "1.jp.pool.ntp.org"},
			APTMirror:      "http://ftp.jp.debian.org/debian",
			FontPackages:   []string{"fonts-noto-cjk", "fonts-ipafont-gothic", "fonts-ipafont-mincho", "fonts-liberation"},
			LocalePackages: []string{"locales", "task-japanese", "manpages-ja"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://dns.google/dns-query"},
		},
		City: "Tokyo", Latitude: 35.6762, Longitude: 139.6503,
		Timezones:       []string{"Asia/Tokyo"},
		HostnamePrefix:  []string{"shibuya", "minato", "kanto", "sakura", "asahi", "hinata"},
		UsernamePool:    []string{"kenji", "haruto", "yuki", "ren", "sora", "daiki", "kaito"},
		ClaudeSupported: true, Notes: "日本原生环境（预装 IPA / Noto CJK 日文字体、NICT NTP、JP 键盘）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "SG", CountryCode: "SG", CountryName: "Singapore", NativeName: "English (Singapore)", Flag: "🇸🇬",
			Timezone: "Asia/Singapore", Locale: "en_SG.UTF-8", LanguageEnv: "en_SG:en_GB:en",
			LCTime: "en_SG.UTF-8", LCMonetary: "en_SG.UTF-8", LCNumeric: "en_SG.UTF-8", LCPaper: "en_SG.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-SG,en-GB;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "en-SG",
			NTPServers:     []string{"0.sg.pool.ntp.org", "1.sg.pool.ntp.org"},
			APTMirror:      "http://ftp.sg.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-gb"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Singapore", Latitude: 1.3521, Longitude: 103.8198,
		Timezones:       []string{"Asia/Singapore"},
		HostnamePrefix:  []string{"marina", "orchard", "sentosa", "lioncity", "bugis"},
		UsernamePool:    []string{"weiming", "darren", "rachel", "junjie", "marcus", "elaine"},
		ClaudeSupported: true, Notes: "新加坡节点（UTC+8，A4 纸张，新式/英式英语）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "GB", CountryCode: "GB", CountryName: "United Kingdom", NativeName: "English (United Kingdom)", Flag: "🇬🇧",
			Timezone: "Europe/London", Locale: "en_GB.UTF-8", LanguageEnv: "en_GB:en",
			LCTime: "en_GB.UTF-8", LCMonetary: "en_GB.UTF-8", LCNumeric: "en_GB.UTF-8", LCPaper: "en_GB.UTF-8",
			KeyboardLayout: "gb", AcceptLanguage: "en-GB,en;q=0.9", BrowserLang: "en-GB",
			NTPServers:     []string{"0.uk.pool.ntp.org", "1.uk.pool.ntp.org"},
			APTMirror:      "http://ftp.uk.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-gb"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://9.9.9.9/dns-query"},
		},
		City: "London", Latitude: 51.5072, Longitude: -0.1276,
		Timezones:       []string{"Europe/London"},
		HostnamePrefix:  []string{"thames", "camden", "oxford", "albion", "soho"},
		UsernamePool:    []string{"oliver", "harry", "charlie", "george", "amelia", "sophie"},
		ClaudeSupported: true, Notes: "英国伦敦节点（GMT/BST，A4 纸张，en_GB 拼写与货币 GBP）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "TW", CountryCode: "TW", CountryName: "Taiwan", NativeName: "繁體中文 (台灣)", Flag: "🇹🇼",
			Timezone: "Asia/Taipei", Locale: "zh_TW.UTF-8", LanguageEnv: "zh_TW:zh:en",
			LCTime: "zh_TW.UTF-8", LCMonetary: "zh_TW.UTF-8", LCNumeric: "zh_TW.UTF-8", LCPaper: "zh_TW.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "zh-TW,zh;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "zh-TW",
			NTPServers:     []string{"tick.stdtime.gov.tw", "tock.stdtime.gov.tw", "0.tw.pool.ntp.org"},
			APTMirror:      "http://ftp.tw.debian.org/debian",
			FontPackages:   []string{"fonts-noto-cjk", "fonts-liberation", "fonts-dejavu-core"},
			LocalePackages: []string{"locales", "task-chinese-t"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://dns.twnic.tw/dns-query"},
		},
		City: "Taipei", Latitude: 25.0330, Longitude: 121.5654,
		Timezones:       []string{"Asia/Taipei"},
		HostnamePrefix:  []string{"formosa", "xinyi", "daan", "tamsui", "yushan"},
		UsernamePool:    []string{"yuchen", "kuanting", "pinhan", "weiting", "jason", "emily"},
		ClaudeSupported: true, Notes: "台湾繁体原生环境（stdtime.gov.tw NTP、zh_TW Locale）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "KR", CountryCode: "KR", CountryName: "South Korea", NativeName: "한국어 (대한민국)", Flag: "🇰🇷",
			Timezone: "Asia/Seoul", Locale: "ko_KR.UTF-8", LanguageEnv: "ko_KR:ko:en",
			LCTime: "ko_KR.UTF-8", LCMonetary: "ko_KR.UTF-8", LCNumeric: "ko_KR.UTF-8", LCPaper: "ko_KR.UTF-8",
			KeyboardLayout: "kr", AcceptLanguage: "ko-KR,ko;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "ko",
			NTPServers:     []string{"0.kr.pool.ntp.org", "1.kr.pool.ntp.org", "time.bora.net"},
			APTMirror:      "http://ftp.kr.debian.org/debian",
			FontPackages:   []string{"fonts-nanum", "fonts-noto-cjk", "fonts-liberation"},
			LocalePackages: []string{"locales", "task-korean"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Seoul", Latitude: 37.5665, Longitude: 126.9780,
		Timezones:       []string{"Asia/Seoul"},
		HostnamePrefix:  []string{"gangnam", "hanriver", "namsan", "pangyo", "seoulbox"},
		UsernamePool:    []string{"minjun", "seojun", "jihoon", "hyunwoo", "jiyoon", "minseo"},
		ClaudeSupported: true, Notes: "韩国首尔原生环境（Nanum / Noto 韩文字体、ko_KR Locale）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "DE", CountryCode: "DE", CountryName: "Germany", NativeName: "Deutsch (Deutschland)", Flag: "🇩🇪",
			Timezone: "Europe/Berlin", Locale: "de_DE.UTF-8", LanguageEnv: "de_DE:de",
			LCTime: "de_DE.UTF-8", LCMonetary: "de_DE.UTF-8", LCNumeric: "de_DE.UTF-8", LCPaper: "de_DE.UTF-8",
			KeyboardLayout: "de", AcceptLanguage: "de-DE,de;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "de",
			NTPServers:     []string{"ptbtime1.ptb.de", "0.de.pool.ntp.org", "1.de.pool.ntp.org"},
			APTMirror:      "http://ftp.de.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "task-german", "hunspell-de-de"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Frankfurt", Latitude: 50.1109, Longitude: 8.6821,
		Timezones:       []string{"Europe/Berlin"},
		HostnamePrefix:  []string{"rhein", "elbe", "spandau", "taunus", "nordlicht"},
		UsernamePool:    []string{"lukas", "leon", "jonas", "felix", "hannah", "anna", "max"},
		ClaudeSupported: true, Notes: "德国法兰克福/柏林（QWERTZ 键盘、PTB NTP、de_DE 德语）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "FR", CountryCode: "FR", CountryName: "France", NativeName: "Français (France)", Flag: "🇫🇷",
			Timezone: "Europe/Paris", Locale: "fr_FR.UTF-8", LanguageEnv: "fr_FR:fr",
			LCTime: "fr_FR.UTF-8", LCMonetary: "fr_FR.UTF-8", LCNumeric: "fr_FR.UTF-8", LCPaper: "fr_FR.UTF-8",
			KeyboardLayout: "fr", AcceptLanguage: "fr-FR,fr;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "fr",
			NTPServers:     []string{"0.fr.pool.ntp.org", "1.fr.pool.ntp.org"},
			APTMirror:      "http://ftp.fr.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "task-french", "hunspell-fr"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Paris", Latitude: 48.8566, Longitude: 2.3522,
		Timezones:       []string{"Europe/Paris"},
		HostnamePrefix:  []string{"seine", "lumiere", "marais", "lyonbox", "loire"},
		UsernamePool:    []string{"louis", "gabriel", "leo", "arthur", "camille", "julien"},
		ClaudeSupported: true, Notes: "法国巴黎（AZERTY 键盘、fr_FR 法语）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "CA", CountryCode: "CA", CountryName: "Canada (English)", NativeName: "English (Canada)", Flag: "🇨🇦",
			Timezone: "America/Toronto", Locale: "en_CA.UTF-8", LanguageEnv: "en_CA:en",
			LCTime: "en_CA.UTF-8", LCMonetary: "en_CA.UTF-8", LCNumeric: "en_CA.UTF-8", LCPaper: "en_CA.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-CA,en;q=0.9,fr-CA;q=0.7", BrowserLang: "en-CA",
			NTPServers:     []string{"0.ca.pool.ntp.org", "1.ca.pool.ntp.org"},
			APTMirror:      "http://ftp.ca.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-ca"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Toronto", Latitude: 43.6532, Longitude: -79.3832,
		Timezones:       []string{"America/Toronto", "America/Vancouver", "America/Edmonton", "America/Winnipeg", "America/Halifax"},
		HostnamePrefix:  []string{"maple", "ontario", "aurora", "pacificca", "northstar"},
		UsernamePool:    []string{"liam", "noah", "benjamin", "emma", "sarah", "jacob"},
		ClaudeSupported: true, Notes: "加拿大英语区（多伦多/温哥华自动对齐时区）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "CA-QC", CountryCode: "CA", CountryName: "Canada (Québec / Français)", NativeName: "Français (Canada)", Flag: "🇨🇦",
			Timezone: "America/Toronto", Locale: "fr_CA.UTF-8", LanguageEnv: "fr_CA:fr:en_CA",
			LCTime: "fr_CA.UTF-8", LCMonetary: "fr_CA.UTF-8", LCNumeric: "fr_CA.UTF-8", LCPaper: "fr_CA.UTF-8",
			KeyboardLayout: "ca", AcceptLanguage: "fr-CA,fr;q=0.9,en-CA;q=0.8", BrowserLang: "fr-CA",
			NTPServers:     []string{"0.ca.pool.ntp.org", "1.ca.pool.ntp.org"},
			APTMirror:      "http://ftp.ca.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-fr"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Montreal", Latitude: 45.5017, Longitude: -73.5673,
		Timezones:       []string{"America/Toronto", "America/Montreal"},
		HostnamePrefix:  []string{"montreal", "laurent", "quebec", "plateau"},
		UsernamePool:    []string{"antoine", "mathieu", "thomas", "lea", "felix"},
		ClaudeSupported: true, Notes: "加拿大魁北克/蒙特利尔法语区。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "AU", CountryCode: "AU", CountryName: "Australia", NativeName: "English (Australia)", Flag: "🇦🇺",
			Timezone: "Australia/Sydney", Locale: "en_AU.UTF-8", LanguageEnv: "en_AU:en",
			LCTime: "en_AU.UTF-8", LCMonetary: "en_AU.UTF-8", LCNumeric: "en_AU.UTF-8", LCPaper: "en_AU.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-AU,en;q=0.9", BrowserLang: "en-AU",
			NTPServers:     []string{"0.au.pool.ntp.org", "1.au.pool.ntp.org"},
			APTMirror:      "http://ftp.au.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-au"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Sydney", Latitude: -33.8688, Longitude: 151.2093,
		Timezones:       []string{"Australia/Sydney", "Australia/Melbourne", "Australia/Brisbane", "Australia/Perth", "Australia/Adelaide"},
		HostnamePrefix:  []string{"harbour", "tasman", "yarra", "koala", "bondi"},
		UsernamePool:    []string{"jack", "lachlan", "cooper", "charlotte", "ruby"},
		ClaudeSupported: true, Notes: "澳大利亚（悉尼/墨尔本/珀斯）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "NL", CountryCode: "NL", CountryName: "Netherlands", NativeName: "Nederlands (Nederland)", Flag: "🇳🇱",
			Timezone: "Europe/Amsterdam", Locale: "nl_NL.UTF-8", LanguageEnv: "nl_NL:nl:en",
			LCTime: "nl_NL.UTF-8", LCMonetary: "nl_NL.UTF-8", LCNumeric: "nl_NL.UTF-8", LCPaper: "nl_NL.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "nl-NL,nl;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "nl",
			NTPServers:     []string{"0.nl.pool.ntp.org", "1.nl.pool.ntp.org"},
			APTMirror:      "http://ftp.nl.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-nl"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Amsterdam", Latitude: 52.3676, Longitude: 4.9041,
		Timezones:       []string{"Europe/Amsterdam"},
		HostnamePrefix:  []string{"amstel", "gracht", "delft", "utrecht", "polder"},
		UsernamePool:    []string{"daan", "bram", "sem", "milan", "sophie", "julia"},
		ClaudeSupported: true, Notes: "荷兰阿姆斯特丹（NL 通用 US International 键盘）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "CH", CountryCode: "CH", CountryName: "Switzerland", NativeName: "Deutsch (Schweiz)", Flag: "🇨🇭",
			Timezone: "Europe/Zurich", Locale: "de_CH.UTF-8", LanguageEnv: "de_CH:de:fr_CH:en",
			LCTime: "de_CH.UTF-8", LCMonetary: "de_CH.UTF-8", LCNumeric: "de_CH.UTF-8", LCPaper: "de_CH.UTF-8",
			KeyboardLayout: "ch", AcceptLanguage: "de-CH,de;q=0.9,fr-CH;q=0.8,en;q=0.7", BrowserLang: "de-CH",
			NTPServers:     []string{"0.ch.pool.ntp.org", "1.ch.pool.ntp.org"},
			APTMirror:      "http://ftp.ch.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-de-ch"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Zurich", Latitude: 47.3769, Longitude: 8.5417,
		Timezones:       []string{"Europe/Zurich"},
		HostnamePrefix:  []string{"alpen", "limmat", "helvetia", "zuri", "basel"},
		UsernamePool:    []string{"noah", "luca", "matteo", "elena", "nico"},
		ClaudeSupported: true, Notes: "瑞士苏黎世（隐私友好节点，CHF 货币）。",
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "SE", CountryCode: "SE", CountryName: "Sweden", NativeName: "Svenska (Sverige)", Flag: "🇸🇪",
			Timezone: "Europe/Stockholm", Locale: "sv_SE.UTF-8", LanguageEnv: "sv_SE:sv:en",
			LCTime: "sv_SE.UTF-8", LCMonetary: "sv_SE.UTF-8", LCNumeric: "sv_SE.UTF-8", LCPaper: "sv_SE.UTF-8",
			KeyboardLayout: "se", AcceptLanguage: "sv-SE,sv;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "sv",
			NTPServers:     []string{"0.se.pool.ntp.org", "1.se.pool.ntp.org"},
			APTMirror:      "http://ftp.se.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-sv"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Stockholm", Latitude: 59.3293, Longitude: 18.0686,
		Timezones:       []string{"Europe/Stockholm"},
		HostnamePrefix:  []string{"nordic", "svea", "malmo", "fjord", "kista"},
		UsernamePool:    []string{"oskar", "william", "filip", "astrid", "maja"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "IE", CountryCode: "IE", CountryName: "Ireland", NativeName: "English (Ireland)", Flag: "🇮🇪",
			Timezone: "Europe/Dublin", Locale: "en_IE.UTF-8", LanguageEnv: "en_IE:en",
			LCTime: "en_IE.UTF-8", LCMonetary: "en_IE.UTF-8", LCNumeric: "en_IE.UTF-8", LCPaper: "en_IE.UTF-8",
			KeyboardLayout: "ie", AcceptLanguage: "en-IE,en;q=0.9", BrowserLang: "en-IE",
			NTPServers:     []string{"0.ie.pool.ntp.org", "1.ie.pool.ntp.org"},
			APTMirror:      "http://ftp.ie.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-gb"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://9.9.9.9/dns-query"},
		},
		City: "Dublin", Latitude: 53.3498, Longitude: -6.2603,
		Timezones:       []string{"Europe/Dublin"},
		HostnamePrefix:  []string{"liffey", "eire", "celtic", "galway", "wicklow"},
		UsernamePool:    []string{"sean", "conor", "cian", "aoife", "niamh"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "ES", CountryCode: "ES", CountryName: "Spain", NativeName: "Español (España)", Flag: "🇪🇸",
			Timezone: "Europe/Madrid", Locale: "es_ES.UTF-8", LanguageEnv: "es_ES:es",
			LCTime: "es_ES.UTF-8", LCMonetary: "es_ES.UTF-8", LCNumeric: "es_ES.UTF-8", LCPaper: "es_ES.UTF-8",
			KeyboardLayout: "es", AcceptLanguage: "es-ES,es;q=0.9,en;q=0.8", BrowserLang: "es",
			NTPServers:     []string{"0.es.pool.ntp.org", "1.es.pool.ntp.org"},
			APTMirror:      "http://ftp.es.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-es"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://9.9.9.9/dns-query"},
		},
		City: "Madrid", Latitude: 40.4168, Longitude: -3.7038,
		Timezones:       []string{"Europe/Madrid", "Atlantic/Canary"},
		HostnamePrefix:  []string{"iberia", "retiro", "catalan", "solaris"},
		UsernamePool:    []string{"hugo", "mateo", "pablo", "lucia", "sofia"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "IT", CountryCode: "IT", CountryName: "Italy", NativeName: "Italiano (Italia)", Flag: "🇮🇹",
			Timezone: "Europe/Rome", Locale: "it_IT.UTF-8", LanguageEnv: "it_IT:it",
			LCTime: "it_IT.UTF-8", LCMonetary: "it_IT.UTF-8", LCNumeric: "it_IT.UTF-8", LCPaper: "it_IT.UTF-8",
			KeyboardLayout: "it", AcceptLanguage: "it-IT,it;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "it",
			NTPServers:     []string{"0.it.pool.ntp.org", "1.it.pool.ntp.org"},
			APTMirror:      "http://ftp.it.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-it"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://9.9.9.9/dns-query"},
		},
		City: "Milan", Latitude: 45.4642, Longitude: 9.1900,
		Timezones:       []string{"Europe/Rome"},
		HostnamePrefix:  []string{"navigli", "brera", "arno", "veneto"},
		UsernamePool:    []string{"marco", "lorenzo", "alessandro", "giulia", "chiara"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "BR", CountryCode: "BR", CountryName: "Brazil", NativeName: "Português (Brasil)", Flag: "🇧🇷",
			Timezone: "America/Sao_Paulo", Locale: "pt_BR.UTF-8", LanguageEnv: "pt_BR:pt:en",
			LCTime: "pt_BR.UTF-8", LCMonetary: "pt_BR.UTF-8", LCNumeric: "pt_BR.UTF-8", LCPaper: "pt_BR.UTF-8",
			KeyboardLayout: "br", AcceptLanguage: "pt-BR,pt;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "pt-BR",
			NTPServers:     []string{"a.st1.ntp.br", "b.st1.ntp.br", "0.br.pool.ntp.org"},
			APTMirror:      "http://ftp.br.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-pt-br"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "São Paulo", Latitude: -23.5505, Longitude: -46.6333,
		Timezones:       []string{"America/Sao_Paulo", "America/Manaus", "America/Fortaleza"},
		HostnamePrefix:  []string{"paulista", "ipanema", "cerrado", "atlantica"},
		UsernamePool:    []string{"miguel", "arthur", "rafael", "helena", "beatriz"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "IN", CountryCode: "IN", CountryName: "India", NativeName: "English (India)", Flag: "🇮🇳",
			Timezone: "Asia/Kolkata", Locale: "en_IN.UTF-8", LanguageEnv: "en_IN:en",
			LCTime: "en_IN.UTF-8", LCMonetary: "en_IN.UTF-8", LCNumeric: "en_IN.UTF-8", LCPaper: "en_IN.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-IN,en-GB;q=0.9,en-US;q=0.8,hi;q=0.6", BrowserLang: "en-IN",
			NTPServers:     []string{"0.in.pool.ntp.org", "1.in.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Mumbai", Latitude: 19.0760, Longitude: 72.8777,
		Timezones:       []string{"Asia/Kolkata"},
		HostnamePrefix:  []string{"deccan", "malabar", "indiranagar", "koramangala"},
		UsernamePool:    []string{"aarav", "rohan", "vikram", "ananya", "priya"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "NZ", CountryCode: "NZ", CountryName: "New Zealand", NativeName: "English (New Zealand)", Flag: "🇳🇿",
			Timezone: "Pacific/Auckland", Locale: "en_NZ.UTF-8", LanguageEnv: "en_NZ:en",
			LCTime: "en_NZ.UTF-8", LCMonetary: "en_NZ.UTF-8", LCNumeric: "en_NZ.UTF-8", LCPaper: "en_NZ.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-NZ,en;q=0.9", BrowserLang: "en-NZ",
			NTPServers:     []string{"0.nz.pool.ntp.org", "1.nz.pool.ntp.org"},
			APTMirror:      "http://ftp.nz.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-en-gb"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Auckland", Latitude: -36.8485, Longitude: 174.7633,
		Timezones:       []string{"Pacific/Auckland"},
		HostnamePrefix:  []string{"aotearoa", "waitemata", "kiwi", "cookstrait"},
		UsernamePool:    []string{"oliver", "nikau", "sam", "isla", "mia"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "FI", CountryCode: "FI", CountryName: "Finland", NativeName: "Suomi (Suomi)", Flag: "🇫🇮",
			Timezone: "Europe/Helsinki", Locale: "fi_FI.UTF-8", LanguageEnv: "fi_FI:fi:en",
			LCTime: "fi_FI.UTF-8", LCMonetary: "fi_FI.UTF-8", LCNumeric: "fi_FI.UTF-8", LCPaper: "fi_FI.UTF-8",
			KeyboardLayout: "fi", AcceptLanguage: "fi-FI,fi;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "fi",
			NTPServers:     []string{"0.fi.pool.ntp.org", "1.fi.pool.ntp.org"},
			APTMirror:      "http://ftp.fi.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Helsinki", Latitude: 60.1699, Longitude: 24.9384,
		Timezones:       []string{"Europe/Helsinki"},
		HostnamePrefix:  []string{"suomi", "kallio", "espoo", "saimaa"},
		UsernamePool:    []string{"mikko", "eetu", "onni", "aino", "venla"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "NO", CountryCode: "NO", CountryName: "Norway", NativeName: "Norsk bokmål (Norge)", Flag: "🇳🇴",
			Timezone: "Europe/Oslo", Locale: "nb_NO.UTF-8", LanguageEnv: "nb_NO:nb:no:en",
			LCTime: "nb_NO.UTF-8", LCMonetary: "nb_NO.UTF-8", LCNumeric: "nb_NO.UTF-8", LCPaper: "nb_NO.UTF-8",
			KeyboardLayout: "no", AcceptLanguage: "nb-NO,nb;q=0.9,no;q=0.8,en;q=0.7", BrowserLang: "nb",
			NTPServers:     []string{"0.no.pool.ntp.org", "1.no.pool.ntp.org"},
			APTMirror:      "http://ftp.no.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Oslo", Latitude: 59.9139, Longitude: 10.7522,
		Timezones:       []string{"Europe/Oslo"},
		HostnamePrefix:  []string{"oslofjord", "bergen", "nordmark", "aker"},
		UsernamePool:    []string{"henrik", "jakob", "emil", "nora", "ingrid"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "DK", CountryCode: "DK", CountryName: "Denmark", NativeName: "Dansk (Danmark)", Flag: "🇩🇰",
			Timezone: "Europe/Copenhagen", Locale: "da_DK.UTF-8", LanguageEnv: "da_DK:da:en",
			LCTime: "da_DK.UTF-8", LCMonetary: "da_DK.UTF-8", LCNumeric: "da_DK.UTF-8", LCPaper: "da_DK.UTF-8",
			KeyboardLayout: "dk", AcceptLanguage: "da-DK,da;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "da",
			NTPServers:     []string{"0.dk.pool.ntp.org", "1.dk.pool.ntp.org"},
			APTMirror:      "http://ftp.dk.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Copenhagen", Latitude: 55.6761, Longitude: 12.5683,
		Timezones:       []string{"Europe/Copenhagen"},
		HostnamePrefix:  []string{"nyhavn", "oresund", "aarhus", "skagen"},
		UsernamePool:    []string{"mikkel", "kasper", "emil", "freja", "clara"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "PL", CountryCode: "PL", CountryName: "Poland", NativeName: "Polski (Polska)", Flag: "🇵🇱",
			Timezone: "Europe/Warsaw", Locale: "pl_PL.UTF-8", LanguageEnv: "pl_PL:pl:en",
			LCTime: "pl_PL.UTF-8", LCMonetary: "pl_PL.UTF-8", LCNumeric: "pl_PL.UTF-8", LCPaper: "pl_PL.UTF-8",
			KeyboardLayout: "pl", AcceptLanguage: "pl-PL,pl;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "pl",
			NTPServers:     []string{"0.pl.pool.ntp.org", "1.pl.pool.ntp.org"},
			APTMirror:      "http://ftp.pl.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-pl"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://9.9.9.9/dns-query"},
		},
		City: "Warsaw", Latitude: 52.2297, Longitude: 21.0122,
		Timezones:       []string{"Europe/Warsaw"},
		HostnamePrefix:  []string{"wisla", "mazowsze", "krakow", "gdansk"},
		UsernamePool:    []string{"jakub", "kacper", "piotr", "zofia", "maja"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "AT", CountryCode: "AT", CountryName: "Austria", NativeName: "Deutsch (Österreich)", Flag: "🇦🇹",
			Timezone: "Europe/Vienna", Locale: "de_AT.UTF-8", LanguageEnv: "de_AT:de:en",
			LCTime: "de_AT.UTF-8", LCMonetary: "de_AT.UTF-8", LCNumeric: "de_AT.UTF-8", LCPaper: "de_AT.UTF-8",
			KeyboardLayout: "at", AcceptLanguage: "de-AT,de;q=0.9,en;q=0.8", BrowserLang: "de-AT",
			NTPServers:     []string{"0.at.pool.ntp.org", "1.at.pool.ntp.org"},
			APTMirror:      "http://ftp.at.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-de-at"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Vienna", Latitude: 48.2082, Longitude: 16.3738,
		Timezones:       []string{"Europe/Vienna"},
		HostnamePrefix:  []string{"donau", "wienbox", "tirol", "graz"},
		UsernamePool:    []string{"paul", "david", "tobias", "marie", "laura"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "BE", CountryCode: "BE", CountryName: "Belgium", NativeName: "Nederlands / Français (België)", Flag: "🇧🇪",
			Timezone: "Europe/Brussels", Locale: "nl_BE.UTF-8", LanguageEnv: "nl_BE:fr_BE:en",
			LCTime: "nl_BE.UTF-8", LCMonetary: "nl_BE.UTF-8", LCNumeric: "nl_BE.UTF-8", LCPaper: "nl_BE.UTF-8",
			KeyboardLayout: "be", AcceptLanguage: "nl-BE,nl;q=0.9,fr-BE;q=0.8,en;q=0.7", BrowserLang: "nl-BE",
			NTPServers:     []string{"0.be.pool.ntp.org", "1.be.pool.ntp.org"},
			APTMirror:      "http://ftp.be.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
		},
		City: "Brussels", Latitude: 50.8503, Longitude: 4.3517,
		Timezones:       []string{"Europe/Brussels"},
		HostnamePrefix:  []string{"brabant", "gent", "antwerp", "flanders"},
		UsernamePool:    []string{"thomas", "lucas", "arthur", "olivia", "elise"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "PT", CountryCode: "PT", CountryName: "Portugal", NativeName: "Português (Portugal)", Flag: "🇵🇹",
			Timezone: "Europe/Lisbon", Locale: "pt_PT.UTF-8", LanguageEnv: "pt_PT:pt:en",
			LCTime: "pt_PT.UTF-8", LCMonetary: "pt_PT.UTF-8", LCNumeric: "pt_PT.UTF-8", LCPaper: "pt_PT.UTF-8",
			KeyboardLayout: "pt", AcceptLanguage: "pt-PT,pt;q=0.9,en;q=0.8", BrowserLang: "pt-PT",
			NTPServers:     []string{"0.pt.pool.ntp.org", "1.pt.pool.ntp.org"},
			APTMirror:      "http://ftp.pt.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-pt-pt"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://9.9.9.9/dns-query"},
		},
		City: "Lisbon", Latitude: 38.7223, Longitude: -9.1393,
		Timezones:       []string{"Europe/Lisbon"},
		HostnamePrefix:  []string{"tejo", "alfama", "douro", "sintra"},
		UsernamePool:    []string{"tiago", "diogo", "joao", "ines", "maria"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "MX", CountryCode: "MX", CountryName: "Mexico", NativeName: "Español (México)", Flag: "🇲🇽",
			Timezone: "America/Mexico_City", Locale: "es_MX.UTF-8", LanguageEnv: "es_MX:es:en",
			LCTime: "es_MX.UTF-8", LCMonetary: "es_MX.UTF-8", LCNumeric: "es_MX.UTF-8", LCPaper: "es_MX.UTF-8",
			KeyboardLayout: "latam", AcceptLanguage: "es-MX,es;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "es-MX",
			NTPServers:     []string{"0.mx.pool.ntp.org", "1.mx.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales", "hunspell-es"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Mexico City", Latitude: 19.4326, Longitude: -99.1332,
		Timezones:       []string{"America/Mexico_City", "America/Monterrey", "America/Tijuana"},
		HostnamePrefix:  []string{"azteca", "condesa", "polanco", "jalisco"},
		UsernamePool:    []string{"santiago", "diego", "carlos", "valentina", "camila"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "MY", CountryCode: "MY", CountryName: "Malaysia", NativeName: "English / Bahasa Melayu (Malaysia)", Flag: "🇲🇾",
			Timezone: "Asia/Kuala_Lumpur", Locale: "en_MY.UTF-8", LanguageEnv: "en_MY:en_GB:ms_MY:en",
			LCTime: "en_GB.UTF-8", LCMonetary: "ms_MY.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_GB.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-MY,en;q=0.9,ms;q=0.8", BrowserLang: "en-MY",
			NTPServers:     []string{"0.asia.pool.ntp.org", "1.asia.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Kuala Lumpur", Latitude: 3.1390, Longitude: 101.6869,
		Timezones:       []string{"Asia/Kuala_Lumpur"},
		HostnamePrefix:  []string{"klang", "petaling", "penang", "cyberjaya"},
		UsernamePool:    []string{"amir", "daniel", "kevin", "aisyah", "mei"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "IL", CountryCode: "IL", CountryName: "Israel", NativeName: "עברית / English (ישראל)", Flag: "🇮🇱",
			Timezone: "Asia/Jerusalem", Locale: "en_IL.UTF-8", LanguageEnv: "en_IL:he_IL:en",
			LCTime: "he_IL.UTF-8", LCMonetary: "he_IL.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_GB.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "he-IL,he;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "he",
			NTPServers:     []string{"0.il.pool.ntp.org", "1.il.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Tel Aviv", Latitude: 32.0853, Longitude: 34.7818,
		Timezones:       []string{"Asia/Jerusalem"},
		HostnamePrefix:  []string{"carmel", "yarkon", "negev", "galil"},
		UsernamePool:    []string{"noam", "uri", "ori", "maya", "tamar"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "TH", CountryCode: "TH", CountryName: "Thailand", NativeName: "ไทย (ประเทศไทย)", Flag: "🇹🇭",
			Timezone: "Asia/Bangkok", Locale: "th_TH.UTF-8", LanguageEnv: "th_TH:th:en",
			LCTime: "th_TH.UTF-8", LCMonetary: "th_TH.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_GB.UTF-8",
			KeyboardLayout: "th", AcceptLanguage: "th-TH,th;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "th",
			NTPServers:     []string{"0.th.pool.ntp.org", "1.th.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-noto-core", "fonts-tlwg-garuda", "fonts-liberation"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Bangkok", Latitude: 13.7563, Longitude: 100.5018,
		Timezones:       []string{"Asia/Bangkok"},
		HostnamePrefix:  []string{"siam", "sukhumvit", "chaophraya", "lanna"},
		UsernamePool:    []string{"ton", "beam", "non", "ploy", "mint"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "ID", CountryCode: "ID", CountryName: "Indonesia", NativeName: "Bahasa Indonesia", Flag: "🇮🇩",
			Timezone: "Asia/Jakarta", Locale: "id_ID.UTF-8", LanguageEnv: "id_ID:id:en",
			LCTime: "id_ID.UTF-8", LCMonetary: "id_ID.UTF-8", LCNumeric: "id_ID.UTF-8", LCPaper: "id_ID.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7", BrowserLang: "id",
			NTPServers:     []string{"0.id.pool.ntp.org", "1.id.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Jakarta", Latitude: -6.2088, Longitude: 106.8456,
		Timezones:       []string{"Asia/Jakarta", "Asia/Makassar"},
		HostnamePrefix:  []string{"nusantara", "menteng", "bandung", "senayan"},
		UsernamePool:    []string{"rizky", "budi", "fajar", "putri", "nadia"},
		ClaudeSupported: true,
	},
	{
		LocaleConfig: store.LocaleConfig{
			RegionCode: "PH", CountryCode: "PH", CountryName: "Philippines", NativeName: "English (Philippines)", Flag: "🇵🇭",
			Timezone: "Asia/Manila", Locale: "en_PH.UTF-8", LanguageEnv: "en_PH:en_US:en",
			LCTime: "en_PH.UTF-8", LCMonetary: "en_PH.UTF-8", LCNumeric: "en_US.UTF-8", LCPaper: "en_US.UTF-8",
			KeyboardLayout: "us", AcceptLanguage: "en-PH,en-US;q=0.9,en;q=0.8,fil;q=0.6", BrowserLang: "en-PH",
			NTPServers:     []string{"0.asia.pool.ntp.org", "1.asia.pool.ntp.org"},
			APTMirror:      "http://deb.debian.org/debian",
			FontPackages:   []string{"fonts-liberation", "fonts-dejavu-core", "fonts-noto-core"},
			LocalePackages: []string{"locales"},
			DNSUpstream:    []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
		},
		City: "Manila", Latitude: 14.5995, Longitude: 120.9842,
		Timezones:       []string{"Asia/Manila"},
		HostnamePrefix:  []string{"makati", "luzon", "taguig", "cebu"},
		UsernamePool:    []string{"miguel", "paolo", "carlo", "bea", "andrea"},
		ClaudeSupported: true,
	},
}

// List returns all built-in region presets.
func List() []Preset {
	out := make([]Preset, len(catalog))
	copy(out, catalog)
	return out
}

// Get finds a region preset by exact region code (e.g. "US-CA", "JP") or country code ("US" -> "US-CA").
func Get(code string) (Preset, bool) {
	c := strings.ToUpper(strings.TrimSpace(code))
	if c == "" {
		return catalog[0], false
	}
	if c == "UK" {
		c = "GB"
	}
	for _, p := range catalog {
		if strings.EqualFold(p.RegionCode, c) {
			return p, true
		}
	}
	for _, p := range catalog {
		if strings.EqualFold(p.CountryCode, c) {
			return p, true
		}
	}
	return catalog[0], false
}

// Default returns the default US-CA preset.
func Default() Preset {
	return catalog[0]
}

// ResolveFromGeo matches observed GeoIP fields to the closest native OS localization preset,
// preserving the exact IANA timezone and city coordinates returned by GeoIP when present.
func ResolveFromGeo(geo *store.GeoInfo) Preset {
	if geo == nil {
		return Default()
	}
	cc := strings.ToUpper(strings.TrimSpace(geo.CountryCode))
	reg := strings.ToUpper(strings.TrimSpace(geo.RegionCode + " " + geo.Region + " " + geo.City))
	tz := strings.TrimSpace(geo.Timezone)

	var matched Preset
	var ok bool

	switch cc {
	case "US":
		switch {
		case strings.Contains(tz, "New_York") || strings.Contains(tz, "Detroit") ||
			containsAny(reg, "NY", "NEW YORK", "VA", "VIRGINIA", "ASHBURN", "NJ", "NEWARK", "MA", "BOSTON", "FL", "MIAMI", "GA", "ATLANTA", "DC"):
			matched, ok = Get("US-NY")
		case strings.Contains(tz, "Chicago") || strings.Contains(tz, "Denver") ||
			containsAny(reg, "IL", "CHICAGO", "TX", "TEXAS", "DALLAS", "HOUSTON", "AUSTIN", "CO", "DENVER", "MO", "MN"):
			matched, ok = Get("US-IL")
		case containsAny(reg, "WA", "SEATTLE", "WASHINGTON", "OR", "PORTLAND"):
			matched, ok = Get("US-WA")
		default:
			matched, ok = Get("US-CA")
		}
	case "CA":
		if containsAny(reg, "QC", "QUEBEC", "QUÉBEC", "MONTREAL", "MONTRÉAL") {
			matched, ok = Get("CA-QC")
		} else {
			matched, ok = Get("CA")
		}
	default:
		matched, ok = Get(cc)
	}

	if !ok {
		matched = Default()
		if len(cc) == 2 {
			matched.CountryCode = cc
			if geo.CountryName != "" {
				matched.CountryName = geo.CountryName
			}
			matched.RegionCode = cc
		}
	}
	if tz != "" && strings.Contains(tz, "/") {
		matched.Timezone = tz
	}
	if geo.City != "" {
		matched.City = geo.City
	}
	if geo.Latitude != 0 || geo.Longitude != 0 {
		matched.Latitude = geo.Latitude
		matched.Longitude = geo.Longitude
	}
	return matched
}

// GuessFromNodeName attempts to infer a region preset from proxy node remarks/flags/keywords.
func GuessFromNodeName(name string) (Preset, bool) {
	u := strings.ToUpper(name)
	rules := []struct {
		code string
		keys []string
	}{
		{"JP", []string{"🇯🇵", "JAPAN", "TOKYO", "OSAKA", "日本", "东京", "大阪", "JP"}},
		{"SG", []string{"🇸🇬", "SINGAPORE", "新加坡", "狮城", "SG"}},
		{"TW", []string{"🇹🇼", "TAIWAN", "TAIPEI", "台湾", "台灣", "台北", "HINET", "TW"}},
		{"KR", []string{"🇰🇷", "KOREA", "SEOUL", "韩国", "韓國", "首尔", "KR"}},
		{"US-NY", []string{"NEW YORK", "NEWYORK", "NYC", "ASHBURN", "VIRGINIA", "MIAMI", "BOSTON", "纽约", "美东", "弗吉尼亚", "迈阿密"}},
		{"US-IL", []string{"CHICAGO", "DALLAS", "HOUSTON", "AUSTIN", "TEXAS", "芝加哥", "达拉斯", "德州", "美中"}},
		{"US-WA", []string{"SEATTLE", "PORTLAND", "西雅图"}},
		{"US-CA", []string{"🇺🇸", "UNITED STATES", "USA", "SAN JOSE", "LOS ANGELES", "SILICON", "CALIFORNIA", "LA", "SJC", "LAX", "美国", "美國", "美西", "洛杉矶", "圣何塞", "硅谷", "US"}},
		{"GB", []string{"🇬🇧", "UNITED KINGDOM", "LONDON", "MANCHESTER", "英国", "英國", "伦敦", "UK", "GB"}},
		{"DE", []string{"🇩🇪", "GERMANY", "FRANKFURT", "BERLIN", "德国", "德國", "法兰克福", "柏林", "DE"}},
		{"FR", []string{"🇫🇷", "FRANCE", "PARIS", "MARSEILLE", "法国", "法國", "巴黎", "FR"}},
		{"CA-QC", []string{"MONTREAL", "QUEBEC", "蒙特利尔", "魁北克"}},
		{"CA", []string{"🇨🇦", "CANADA", "TORONTO", "VANCOUVER", "加拿大", "多伦多", "温哥华", "CA"}},
		{"AU", []string{"🇦🇺", "AUSTRALIA", "SYDNEY", "MELBOURNE", "澳大利亚", "澳洲", "悉尼", "墨尔本", "AU"}},
		{"NL", []string{"🇳🇱", "NETHERLANDS", "AMSTERDAM", "荷兰", "荷蘭", "阿姆斯特丹", "NL"}},
		{"CH", []string{"🇨🇭", "SWITZERLAND", "ZURICH", "GENEVA", "瑞士", "苏黎世", "CH"}},
		{"SE", []string{"🇸🇪", "SWEDEN", "STOCKHOLM", "瑞典", "斯德哥尔摩", "SE"}},
		{"IE", []string{"🇮🇪", "IRELAND", "DUBLIN", "爱尔兰", "都柏林", "IE"}},
		{"ES", []string{"🇪🇸", "SPAIN", "MADRID", "BARCELONA", "西班牙", "马德里", "ES"}},
		{"IT", []string{"🇮🇹", "ITALY", "MILAN", "ROME", "意大利", "米兰", "罗马", "IT"}},
		{"BR", []string{"🇧🇷", "BRAZIL", "SAO PAULO", "巴西", "圣保罗", "BR"}},
		{"IN", []string{"🇮🇳", "INDIA", "MUMBAI", "DELHI", "BANGALORE", "印度", "孟买", "IN"}},
		{"NZ", []string{"🇳🇿", "NEW ZEALAND", "AUCKLAND", "新西兰", "奥克兰", "NZ"}},
		{"FI", []string{"🇫🇮", "FINLAND", "HELSINKI", "芬兰", "赫尔辛基", "FI"}},
		{"NO", []string{"🇳🇴", "NORWAY", "OSLO", "挪威", "奥斯陆", "NO"}},
		{"DK", []string{"🇩🇰", "DENMARK", "COPENHAGEN", "丹麦", "哥本哈根", "DK"}},
		{"PL", []string{"🇵🇱", "POLAND", "WARSAW", "波兰", "华沙", "PL"}},
		{"AT", []string{"🇦🇹", "AUSTRIA", "VIENNA", "奥地利", "维也纳", "AT"}},
		{"BE", []string{"🇧🇪", "BELGIUM", "BRUSSELS", "比利时", "布鲁塞尔", "BE"}},
		{"PT", []string{"🇵🇹", "PORTUGAL", "LISBON", "葡萄牙", "里斯本", "PT"}},
		{"MX", []string{"🇲🇽", "MEXICO", "墨西哥", "MX"}},
		{"MY", []string{"🇲🇾", "MALAYSIA", "KUALA LUMPUR", "马来西亚", "吉隆坡", "MY"}},
		{"TH", []string{"🇹🇭", "THAILAND", "BANGKOK", "泰国", "曼谷", "TH"}},
		{"ID", []string{"🇮🇩", "INDONESIA", "JAKARTA", "印尼", "印度尼西亚", "雅加达", "ID"}},
		{"PH", []string{"🇵🇭", "PHILIPPINES", "MANILA", "菲律宾", "马尼拉", "PH"}},
		{"IL", []string{"🇮🇱", "ISRAEL", "TEL AVIV", "以色列", "特拉维夫", "IL"}},
	}
	for _, r := range rules {
		for _, k := range r.keys {
			if len(k) == 2 && k[0] >= 'A' && k[0] <= 'Z' {
				if hasWordToken(u, k) {
					return Get(r.code)
				}
			} else if strings.Contains(u, k) {
				return Get(r.code)
			}
		}
	}
	return Default(), false
}

func hasWordToken(s, tok string) bool {
	tokens := strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'A' && r <= 'Z')
	})
	for _, t := range tokens {
		if t == tok {
			return true
		}
	}
	return false
}

func containsAny(haystack string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(haystack, n) {
			return true
		}
	}
	return false
}

// GenerateLocaleScript creates a standalone, idempotent bash script to align a Debian/Ubuntu host
// completely with the target region's timezone, locale, keyboard, NTP, and native fonts.
func GenerateLocaleScript(p Preset) string {
	var b strings.Builder
	b.WriteString("#!/usr/bin/env bash\n")
	b.WriteString("set -euo pipefail\n")
	b.WriteString(fmt.Sprintf("# HaizhuClaudeVM Native OS Localization Script — %s %s (%s)\n", p.Flag, p.CountryName, p.RegionCode))
	b.WriteString("# Generated for exit-node aligned Linux VMs / SSH servers.\n\n")
	b.WriteString("if [ \"$(id -u)\" -ne 0 ]; then\n  echo 'Please run as root (sudo bash ...)' >&2\n  exit 1\nfi\n\n")
	b.WriteString("export DEBIAN_FRONTEND=noninteractive\n\n")

	b.WriteString(fmt.Sprintf("echo '[1/6] Setting timezone -> %s'\n", p.Timezone))
	b.WriteString(fmt.Sprintf("if command -v timedatectl >/dev/null 2>&1; then\n  timedatectl set-timezone '%s' || true\nfi\n", p.Timezone))
	b.WriteString(fmt.Sprintf("ln -snf '/usr/share/zoneinfo/%s' /etc/localtime\n", p.Timezone))
	b.WriteString(fmt.Sprintf("echo '%s' > /etc/timezone\n\n", p.Timezone))

	b.WriteString(fmt.Sprintf("echo '[2/6] Generating & applying system locale -> %s'\n", p.Locale))
	b.WriteString("if command -v apt-get >/dev/null 2>&1; then\n  apt-get update -qq\n  apt-get install -y -qq locales tzdata fontconfig >/dev/null\nfi\n")
	b.WriteString(fmt.Sprintf("if [ -f /etc/locale.gen ]; then\n  sed -i -E 's/^#\\s*(%s UTF-8)/\\1/' /etc/locale.gen\n  grep -qE '^%s UTF-8' /etc/locale.gen || echo '%s UTF-8' >> /etc/locale.gen\n  locale-gen '%s' || locale-gen\nfi\n", p.Locale, p.Locale, p.Locale, p.Locale))
	b.WriteString("cat > /etc/default/locale <<'EOF'\n")
	b.WriteString(fmt.Sprintf("LANG=%s\n", p.Locale))
	b.WriteString(fmt.Sprintf("LANGUAGE=%s\n", p.LanguageEnv))
	b.WriteString(fmt.Sprintf("LC_ALL=%s\n", p.Locale))
	b.WriteString(fmt.Sprintf("LC_TIME=%s\n", p.LCTime))
	b.WriteString(fmt.Sprintf("LC_MONETARY=%s\n", p.LCMonetary))
	b.WriteString(fmt.Sprintf("LC_NUMERIC=%s\n", p.LCNumeric))
	b.WriteString(fmt.Sprintf("LC_PAPER=%s\n", p.LCPaper))
	b.WriteString("EOF\n")
	b.WriteString("cat > /etc/profile.d/haizhu-claude-locale.sh <<'EOF'\n")
	b.WriteString(fmt.Sprintf("export TZ=\"%s\"\n", p.Timezone))
	b.WriteString(fmt.Sprintf("export LANG=\"%s\"\n", p.Locale))
	b.WriteString(fmt.Sprintf("export LANGUAGE=\"%s\"\n", p.LanguageEnv))
	b.WriteString(fmt.Sprintf("export LC_ALL=\"%s\"\n", p.Locale))
	b.WriteString(fmt.Sprintf("export LC_TIME=\"%s\"\n", p.LCTime))
	b.WriteString(fmt.Sprintf("export LC_MONETARY=\"%s\"\n", p.LCMonetary))
	b.WriteString(fmt.Sprintf("export LC_NUMERIC=\"%s\"\n", p.LCNumeric))
	b.WriteString(fmt.Sprintf("export LC_PAPER=\"%s\"\n", p.LCPaper))
	b.WriteString("EOF\nchmod 0644 /etc/profile.d/haizhu-claude-locale.sh\n\n")

	b.WriteString(fmt.Sprintf("echo '[3/6] Configuring keyboard layout -> %s'\n", p.KeyboardLayout))
	b.WriteString("mkdir -p /etc/default\ncat > /etc/default/keyboard <<'EOF'\n")
	b.WriteString("XKBMODEL=\"pc105\"\n")
	b.WriteString(fmt.Sprintf("XKBLAYOUT=\"%s\"\n", p.KeyboardLayout))
	b.WriteString(fmt.Sprintf("XKBVARIANT=\"%s\"\n", p.KeyboardVar))
	b.WriteString("XKBOPTIONS=\"\"\nBACKSPACE=\"guess\"\nEOF\n\n")

	b.WriteString(fmt.Sprintf("echo '[4/6] Configuring regional NTP -> %s'\n", strings.Join(p.NTPServers, " ")))
	b.WriteString("if [ -d /etc/systemd ]; then\n  mkdir -p /etc/systemd/timesyncd.conf.d\n  cat > /etc/systemd/timesyncd.conf.d/99-haizhu-region.conf <<'EOF'\n[Time]\n")
	b.WriteString(fmt.Sprintf("NTP=%s\n", strings.Join(p.NTPServers, " ")))
	b.WriteString("EOF\n  systemctl restart systemd-timesyncd 2>/dev/null || true\n  timedatectl set-ntp true 2>/dev/null || true\nfi\n\n")

	b.WriteString(fmt.Sprintf("echo '[5/6] Installing native system fonts -> %s'\n", strings.Join(p.FontPackages, " ")))
	if len(p.FontPackages) > 0 {
		b.WriteString(fmt.Sprintf("if command -v apt-get >/dev/null 2>&1; then\n  apt-get install -y -qq %s 2>/dev/null || true\n  fc-cache -f || true\nfi\n\n", strings.Join(p.FontPackages, " ")))
	}

	b.WriteString("echo '[6/6] Writing Chromium/Chrome managed region & WebRTC policy'\n")
	b.WriteString("for pdir in /etc/chromium/policies/managed /etc/opt/chrome/policies/managed; do\n  mkdir -p \"$pdir\"\n  cat > \"$pdir/haizhu-claude-vm.json\" <<'EOF'\n{\n")
	b.WriteString("  \"WebRtcIPHandlingPolicy\": \"disable_non_proxied_udp\",\n")
	b.WriteString(fmt.Sprintf("  \"ApplicationLocaleValue\": \"%s\",\n", p.BrowserLang))
	b.WriteString(fmt.Sprintf("  \"ForcedLanguages\": [\"%s\"],\n", p.BrowserLang))
	b.WriteString("  \"BuiltInDnsClientEnabled\": false,\n")
	b.WriteString("  \"QuicAllowed\": false\n}\nEOF\ndone\n\n")
	b.WriteString(fmt.Sprintf("echo 'Done! System localized to %s (%s / %s). Re-login to refresh shell env.'\n", p.RegionCode, p.Locale, p.Timezone))
	return b.String()
}
