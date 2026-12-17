package yasdb

import (
	"database/sql"
	"testing"
	"time"
)

// TestTimestampStorageLiteral 验证服务端对 TIMESTAMP/DATE 实际存储的内容：
// 同一时刻分别以 UTC 和 Local 绑定写入，用 TO_CHAR 读出存储字面量对比。
// 需要数据库连接（默认 DSN 或 -dsn 指定）。
func TestTimestampStorageLiteral(t *testing.T) {
	db, err := sql.Open("yasdb", testDsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	table := "gosqltest_ts_storage"
	_, _ = db.Exec("drop table " + table)
	if _, err := db.Exec("create table " + table + " (id int, ts timestamp, d date)"); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	defer func() { _, _ = db.Exec("drop table " + table) }()

	now := time.Now().Truncate(time.Microsecond)
	nowSec := now.Truncate(time.Second)
	// id=1: UTC 表示；id=2: Local 表示（同一时刻）
	if _, err := db.Exec("insert into "+table+" values(?, ?, ?)", 1, now.UTC(), nowSec.UTC()); err != nil {
		t.Fatalf("插入 UTC 失败: %v", err)
	}
	if _, err := db.Exec("insert into "+table+" values(?, ?, ?)", 2, now, nowSec); err != nil {
		t.Fatalf("插入 Local 失败: %v", err)
	}

	t.Logf("输入时刻: UTC=%s  Local=%s", now.UTC().Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	rows, err := db.Query("select id, to_char(ts, 'YYYY-MM-DD HH24:MI:SS.FF6'), to_char(d, 'YYYY-MM-DD HH24:MI:SS'), ts, d from " + table + " order by id")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var tsLit, dLit string
		var tsVal, dVal time.Time
		if err := rows.Scan(&id, &tsLit, &dLit, &tsVal, &dVal); err != nil {
			t.Fatalf("扫描失败: %v", err)
		}
		label := "UTC  "
		if id == 2 {
			label = "Local"
		}
		t.Logf("%s 输入 -> 存储字面量: TIMESTAMP=%s  DATE=%s | 驱动读回: ts=%s d=%s",
			label, tsLit, dLit, tsVal.Format(time.RFC3339Nano), dVal.Format(time.RFC3339Nano))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}