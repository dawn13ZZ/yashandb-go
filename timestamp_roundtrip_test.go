package yasdb

import (
	"testing"
	"time"
	"unsafe"
)

// TestTimestampRoundtripUTCvsLocal 固化 TIMESTAMP（无时区）的时区约定：
// 库里存的是绑定时的墙上时间字面量，读回按本地时区（time.Local）解释。
//   - 传入 Local 时间：往返时刻不变（微秒精度内）；
//   - 传入其它时区（如 UTC）：读回 = 输入的墙上分量按 Local 解释，时刻会偏移相应时差，
//     调用方需自行保证传入本地时间。
//
// 不需要数据库连接，但依赖 yacli 客户端库，例如：
//
//	LD_LIBRARY_PATH=~/yashandb/client2/lib go test -v -run TestTimestampRoundtripUTCvsLocal .
func TestTimestampRoundtripUTCvsLocal(t *testing.T) {
	// 两个转换函数都不依赖连接状态（zone=false 不访问 conn.Env），
	// 但需要先分配 env 触发 yacli 动态库加载（yapiAllocEnv 内 dlopen）
	conn := &YasConn{}
	if err := yapiAllocEnv(&conn.Env); err != nil {
		t.Fatalf("yapiAllocEnv 失败（检查 LD_LIBRARY_PATH 是否指向 yacli 客户端库）: %v", err)
	}
	defer func() { _ = yapiReleaseEnv(conn.Env) }()

	// 截断到微秒：库的 TIMESTAMP 精度为微秒，纳秒部分写入时会被截断
	now := time.Now().Truncate(time.Microsecond)
	utc := now.UTC()

	cases := []struct {
		name  string
		input time.Time
		want  time.Time
	}{
		// Local 输入：往返时刻保持不变
		{"Local", now, now},
		// UTC 输入：存的是 UTC 墙上字面量，读回按 Local 解释（已知约定，调用方自负）
		{"UTC", utc, time.Date(utc.Year(), utc.Month(), utc.Day(),
			utc.Hour(), utc.Minute(), utc.Second(), utc.Nanosecond(), time.Local)},
	}

	for _, c := range cases {
		in := c.input
		ts, err := conn.timeToYapiTimestamp(&in)
		if err != nil {
			t.Fatalf("%s: timeToYapiTimestamp 失败: %v", c.name, err)
		}
		got, err := conn.yapiTimestampToTime(ts, false)
		if err != nil {
			freeFetchRow(&yasRow{Data: unsafe.Pointer(ts), freeType: normalFree})
			t.Fatalf("%s: yapiTimestampToTime 失败: %v", c.name, err)
		}
		freeFetchRow(&yasRow{Data: unsafe.Pointer(ts), freeType: normalFree})

		if !got.Equal(c.want) {
			t.Errorf("%s: 读回 %s, 期望 %s", c.name, got.Format(time.RFC3339Nano), c.want.Format(time.RFC3339Nano))
		}
		if got.Location() != time.Local {
			t.Errorf("%s: 读回时区 %v, 期望 Local", c.name, got.Location())
		}
		t.Logf("%-5s 输入=%s  读回=%s", c.name, in.Format(time.RFC3339Nano), got.Format(time.RFC3339Nano))
	}
}