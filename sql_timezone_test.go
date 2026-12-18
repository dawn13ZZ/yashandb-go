package yasdb

import (
	"testing"
	"time"
)

// 读回时区集成测试：需要可连接的 YashanDB 实例（-dsn 指定）。
// timezone 只影响读回无时区类型（DATE/TIME/TIMESTAMP）的时区解释，
// 写入仍按传入 time.Time 的墙上时间字段存储。

func TestTimezoneDefault(t *testing.T) {
	t.Parallel()
	runSqlTest(t, testTimezoneDefault)
}

func testTimezoneDefault(st *sqlTest) {
	// 默认（省略 timezone / auto）：读回按进程本地时区解释
	si := sqlGenInfo{}
	st.sqlGenInfo = &si
	t1 := time.Date(2024, 6, 15, 10, 30, 45, 0, time.Local)
	t2 := time.Date(0, 1, 1, 12, 34, 56, 123456000, time.Local)
	t3 := time.Date(2024, 6, 15, 10, 30, 45, 123456000, time.Local)
	si = sqlGenInfo{
		tableName: "test_timezone_default",
		columnNameType: [][2]string{
			{"c1", "INT"},
			{"c2", "DATE"},
			{"c3", "TIME"},
			{"c4", "TIMESTAMP"},
		},
		execArgs: [][]interface{}{
			{1, t1, t2, t3},
		},
		queryResult: [][]interface{}{
			{int32(1), t1, t2, t3},
		},
	}
	st.genTableTest()
	st.runInsertTest()
	st.runSelectTest()
}

func TestTimezoneFixedOffset(t *testing.T) {
	t.Parallel()
	runSqlTestWithParams(t, "timezone=+05:30", testTimezoneFixedOffset)
}

func testTimezoneFixedOffset(st *sqlTest) {
	// timezone=+05:30：读回按固定偏移 +05:30 解释（纯客户端行为）
	loc := time.FixedZone("+05:30", 5*3600+30*60)
	si := sqlGenInfo{}
	st.sqlGenInfo = &si
	t1 := time.Date(2024, 6, 15, 10, 30, 45, 0, loc)
	t2 := time.Date(0, 1, 1, 12, 34, 56, 123456000, loc)
	t3 := time.Date(2024, 6, 15, 10, 30, 45, 123456000, loc)
	si = sqlGenInfo{
		tableName: "test_timezone_fixed",
		columnNameType: [][2]string{
			{"c1", "INT"},
			{"c2", "DATE"},
			{"c3", "TIME"},
			{"c4", "TIMESTAMP"},
		},
		execArgs: [][]interface{}{
			{1, t1, t2, t3},
		},
		queryResult: [][]interface{}{
			{int32(1), t1, t2, t3},
		},
	}
	st.genTableTest()
	st.runInsertTest()
	st.runSelectTest()

	// 显式验证读回时区偏移确为 +05:30，而非进程本地时区
	var got time.Time
	row := st.DB.QueryRow("select c4 from test_timezone_fixed where c1 = 1")
	if err := row.Scan(&got); err != nil {
		st.Fatalf("scan timestamp failed: %v", err)
	}
	_, offset := got.Zone()
	if offset != 5*3600+30*60 {
		st.Fatalf("read back zone offset = %d, want %d (+05:30)", offset, 5*3600+30*60)
	}
}

func TestTimezoneIANA(t *testing.T) {
	t.Parallel()
	if _, err := time.LoadLocation("Asia/Shanghai"); err != nil {
		t.Skip("tzdata not available:", err)
	}
	runSqlTestWithParams(t, `timezone=Asia\/Shanghai`, testTimezoneIANA)
}

func testTimezoneIANA(st *sqlTest) {
	// IANA 时区名（DSN 中 / 按转义写法传入）：读回按 Asia/Shanghai 解释
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		st.Skip("tzdata not available:", err)
	}
	si := sqlGenInfo{}
	st.sqlGenInfo = &si
	t1 := time.Date(2024, 6, 15, 10, 30, 45, 0, loc)
	t3 := time.Date(2024, 6, 15, 10, 30, 45, 123456000, loc)
	si = sqlGenInfo{
		tableName: "test_timezone_iana",
		columnNameType: [][2]string{
			{"c1", "INT"},
			{"c2", "DATE"},
			{"c4", "TIMESTAMP"},
		},
		execArgs: [][]interface{}{
			{1, t1, t3},
		},
		queryResult: [][]interface{}{
			{int32(1), t1, t3},
		},
	}
	st.genTableTest()
	st.runInsertTest()
	st.runSelectTest()
}
