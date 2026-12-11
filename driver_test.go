package yasdb

import (
	"context"
	"testing"
	"time"
)

func TestOpenConnectorInvalidDsn(t *testing.T) {
	d := &YasdbDriver{}
	// sql.Open 保持惰性：OpenConnector 不校验 DSN，错误推迟到 Connect
	c, err := d.OpenConnector("")
	if err != nil {
		t.Fatalf("OpenConnector should not validate dsn, got %v", err)
	}
	if _, err := c.Connect(context.Background()); err == nil {
		t.Fatal("expected parse error from Connect for empty dsn")
	}
}

func TestConnectCanceledContext(t *testing.T) {
	d := &YasdbDriver{}
	c, err := d.OpenConnector("sys/yasdb_123@127.0.0.1:1688")
	if err != nil {
		t.Fatal(err)
	}
	if c.Driver() != d {
		t.Fatal("connector returned unexpected driver")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Connect(ctx); err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	ctx2, cancel2 := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel2()
	if _, err := c.Connect(ctx2); err != context.DeadlineExceeded {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}