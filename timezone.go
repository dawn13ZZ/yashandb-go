/*
Copyright  2022, YashanDB and/or its affiliates. All rights reserved.
YashanDB Driver for golang is licensed under the terms of the mulan PSL v2.0

License: 	http://license.coscl.org.cn/MulanPSL2
Home page: 	https://www.yashandb.com/
*/

package yasdb

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 固定偏移时区形式：+08:00、-07:30、+0800、+08
var timeZoneOffsetRegExpr = regexp.MustCompile(`^([+-])(\d{1,2})(?::?(\d{2}))?$`)

// normalizeTimeZoneParam 规范化并校验 DSN 的 timezone 参数，非法值在解析 DSN 阶段报错。
//
// 支持的取值：
//   - 省略、空值、auto、local：进程本地时区 time.Local（默认行为）
//   - 固定偏移：+08:00、-07:30、+0800、+08
//   - UTC 及 IANA 时区名（如 Asia/Shanghai），由 time.LoadLocation 解析
//
// timezone=server 明确不支持（避免 ALTER SESSION、连接池会话时区不一致等问题）。
// 纯客户端行为，不查询数据库会话时区。
func normalizeTimeZoneParam(value string) (string, error) {
	v := strings.TrimSpace(value)
	switch strings.ToLower(v) {
	case "", "auto", "local":
		return "auto", nil
	case "server":
		return "", fmt.Errorf("timezone=server is not supported, use auto/local, a fixed offset (e.g. +08:00) or an IANA name (e.g. Asia/Shanghai)")
	case "utc":
		return "UTC", nil
	}
	if _, err := parseTimeZoneLocation(v); err != nil {
		return "", err
	}
	return v, nil
}

// parseTimeZoneLocation 将 timezone 参数解析为 *time.Location。
// auto/local（或空值）返回 time.Local；固定偏移返回 time.FixedZone；
// 其余按 IANA 时区名交给 time.LoadLocation（需要运行环境可加载 tzdata）。
func parseTimeZoneLocation(value string) (*time.Location, error) {
	switch strings.ToLower(value) {
	case "", "auto", "local":
		return time.Local, nil
	}
	if strings.HasPrefix(value, "+") || strings.HasPrefix(value, "-") {
		return parseFixedOffsetZone(value)
	}
	loc, err := time.LoadLocation(value)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone %q: %v", value, err)
	}
	return loc, nil
}

// parseFixedOffsetZone 解析 +08:00、-07:30、+0800、+08 形式的固定偏移。
// 固定偏移没有夏令时概念；偏移范围限制在 ±14:00（现实时区偏移的最大范围）。
func parseFixedOffsetZone(value string) (*time.Location, error) {
	match := timeZoneOffsetRegExpr.FindStringSubmatch(value)
	if match == nil {
		return nil, fmt.Errorf("invalid timezone offset %q, expect forms like +08:00, -07:30, +0800 or +08", value)
	}
	hour, _ := strconv.Atoi(match[2])
	minute := 0
	if match[3] != "" {
		minute, _ = strconv.Atoi(match[3])
	}
	if hour > 14 || minute > 59 || (hour == 14 && minute != 0) {
		return nil, fmt.Errorf("invalid timezone offset %q, out of range (max ±14:00)", value)
	}
	offset := hour*3600 + minute*60
	if match[1] == "-" {
		offset = -offset
	}
	return time.FixedZone(value, offset), nil
}
