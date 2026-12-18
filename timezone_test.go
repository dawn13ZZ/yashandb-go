package yasdb

import (
	"testing"
	"time"
)

func TestNormalizeTimeZoneParam(t *testing.T) {
	_, tzErr := time.LoadLocation("Asia/Shanghai")

	tests := []struct {
		value   string
		want    string
		wantErr bool
		needsTz bool // 依赖运行环境 tzdata
	}{
		{"", "auto", false, false},
		{"auto", "auto", false, false},
		{"AUTO", "auto", false, false},
		{"local", "auto", false, false},
		{"Local", "auto", false, false},
		{" auto ", "auto", false, false},
		{"utc", "UTC", false, false},
		{"UTC", "UTC", false, false},
		{"+08:00", "+08:00", false, false},
		{"-07:30", "-07:30", false, false},
		{"+0800", "+0800", false, false},
		{"+08", "+08", false, false},
		{"-05", "-05", false, false},
		{"+00:00", "+00:00", false, false},
		{"+14:00", "+14:00", false, false},
		{"Asia/Shanghai", "Asia/Shanghai", false, true},
		{"America/New_York", "America/New_York", false, true},
		// 非法值
		{"server", "", true, false},
		{"SERVER", "", true, false},
		{"+25:00", "", true, false},
		{"+08:60", "", true, false},
		{"+14:30", "", true, false},
		{"8:00", "", true, false},
		{"++08", "", true, false},
		{"+08:000", "", true, false},
		{"not_a_zone", "", true, false},
		{"Bad/Zone", "", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			if tt.needsTz && tzErr != nil {
				t.Skip("tzdata not available:", tzErr)
			}
			got, err := normalizeTimeZoneParam(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeTimeZoneParam(%q) expected error, got %q", tt.value, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeTimeZoneParam(%q) unexpected error: %v", tt.value, err)
			}
			if got != tt.want {
				t.Fatalf("normalizeTimeZoneParam(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestParseTimeZoneLocation(t *testing.T) {
	_, tzErr := time.LoadLocation("Asia/Shanghai")

	tests := []struct {
		value      string
		wantLocal  bool
		wantOffset int // 秒
		needsTz    bool
	}{
		{"", true, 0, false},
		{"auto", true, 0, false},
		{"local", true, 0, false},
		{"+08:00", false, 8 * 3600, false},
		{"-07:30", false, -(7*3600 + 30*60), false},
		{"+0800", false, 8 * 3600, false},
		{"+08", false, 8 * 3600, false},
		{"-05", false, -5 * 3600, false},
		{"+05:30", false, 5*3600 + 30*60, false},
		{"UTC", false, 0, false},
		{"Asia/Shanghai", false, 8 * 3600, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			if tt.needsTz && tzErr != nil {
				t.Skip("tzdata not available:", tzErr)
			}
			loc, err := parseTimeZoneLocation(tt.value)
			if err != nil {
				t.Fatalf("parseTimeZoneLocation(%q) unexpected error: %v", tt.value, err)
			}
			if tt.wantLocal {
				if loc != time.Local {
					t.Fatalf("parseTimeZoneLocation(%q) = %v, want time.Local", tt.value, loc)
				}
				return
			}
			// 用 2024-06-15（北半球夏季）检验偏移；固定偏移与 IANA 名均按该日期的实际偏移比较
			probe := time.Date(2024, 6, 15, 12, 0, 0, 0, loc)
			_, offset := probe.Zone()
			if tt.value == "Asia/Shanghai" {
				if offset != tt.wantOffset {
					t.Fatalf("Asia/Shanghai offset = %d, want %d", offset, tt.wantOffset)
				}
				return
			}
			if offset != tt.wantOffset {
				t.Fatalf("parseTimeZoneLocation(%q) offset = %d, want %d", tt.value, offset, tt.wantOffset)
			}
		})
	}
}

func TestParseDsnTimezone(t *testing.T) {
	_, tzErr := time.LoadLocation("Asia/Shanghai")

	tests := []struct {
		dsn     string
		want    string
		wantErr bool
		needsTz bool
	}{
		{"sys/yasdb_123@127.0.0.1:1688", "", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=auto", "auto", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=local", "auto", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=+08:00", "+08:00", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=-07:30", "-07:30", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=+0800", "+0800", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=UTC", "UTC", false, false},
		{"sys/yasdb_123@127.0.0.1:1688?autocommit=true&timezone=+05:30", "+05:30", false, false},
		// IANA 时区名：转义与非转义写法均应可用
		{`sys/yasdb_123@127.0.0.1:1688?timezone=Asia\/Shanghai`, "Asia/Shanghai", false, true},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=Asia/Shanghai", "Asia/Shanghai", false, true},
		// 非法值在解析 DSN 阶段报错
		{"sys/yasdb_123@127.0.0.1:1688?timezone=server", "", true, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=+25:00", "", true, false},
		{"sys/yasdb_123@127.0.0.1:1688?timezone=Bad/Zone", "", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.dsn, func(t *testing.T) {
			if tt.needsTz && tzErr != nil {
				t.Skip("tzdata not available:", tzErr)
			}
			dsn, err := ParseDSN(tt.dsn)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseDSN(%q) expected error, got timezone=%q", tt.dsn, dsn.timezone)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseDSN(%q) unexpected error: %v", tt.dsn, err)
			}
			if dsn.timezone != tt.want {
				t.Fatalf("ParseDSN(%q) timezone = %q, want %q", tt.dsn, dsn.timezone, tt.want)
			}
		})
	}
}

// TestDsnParamValueRecovery 验证 query 参数值中被转义的 /、\、@ 能正确还原
func TestDsnParamValueRecovery(t *testing.T) {
	dsn, err := ParseDSN(`sys/yasdb_123@127.0.0.1:1688?ukey_pin=a\/b\@c\\d`)
	if err != nil {
		t.Fatalf("ParseDSN unexpected error: %v", err)
	}
	if dsn.ukeyPin != `a/b@c\d` {
		t.Fatalf("ukeyPin = %q, want %q", dsn.ukeyPin, `a/b@c\d`)
	}
}
