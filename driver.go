/*
Copyright  2022, YashanDB and/or its affiliates. All rights reserved.
YashanDB Driver for golang is licensed under the terms of the mulan PSL v2.0

License: 	http://license.coscl.org.cn/MulanPSL2
Home page: 	https://www.yashandb.com/
*/

package yasdb

/*
#cgo CFLAGS: -I./yacapi/include

#include "yacapi.h"
#include <stdio.h>
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"database/sql/driver"
	"sync"
	"unsafe"
)

var _ClientDriverName = "YashanDB GO Driver"

func SetClientDriverName(name string) {
	if name == "" {
		return
	}
	_ClientDriverName = name
}

const (
	_DebugMode   = "debug"
	_ReleaseMode = "release"
)

const (
	_DefaultDbTimestampFormat   = "yyyy-mm-dd hh24:mi:ss.ff"
	_DefaultDbDateFormat        = "yyyy-mm-dd"
	_DefaultDbTimeFormat        = "hh24:mi:ss.ff"
	_DefaultDbTimestampTzFormat = "yyyy-mm-dd hh24:mi:ss.ff tzh:tzm"
	_DefaultDbDsIntervalFormat  = "dd hh24:mi:ss.ff"
	_DefaultDbYmIntervalFormat  = "yy-mm"
)

var _Mode = _ReleaseMode

func SetDebugMode() {
	_Mode = _DebugMode
}

type YasdbDriver struct {
	connMu sync.RWMutex
	conn   *YasConn
}

// Open returns a new connection to the database.
func (yasDriver *YasdbDriver) Open(dsnStr string) (driver.Conn, error) {
	conn, err := GenYasconn(dsnStr)
	if err != nil {
		return nil, err
	}
	yasDriver.setConn(conn)
	return conn, nil
}

func (yasDriver *YasdbDriver) setConn(conn *YasConn) {
	yasDriver.connMu.Lock()
	yasDriver.conn = conn
	yasDriver.connMu.Unlock()
}

// OpenConnector implements driver.DriverContext so that database/sql passes
// the caller's context to Connect.
// Note: the DSN is not validated here, keeping sql.Open's legacy lazy behavior
// (parse errors surface at Connect/Ping time, not at sql.Open).
func (yasDriver *YasdbDriver) OpenConnector(dsnStr string) (driver.Connector, error) {
	return &yasConnector{dsn: dsnStr, driver: yasDriver}, nil
}

type yasConnector struct {
	dsn    string
	driver *YasdbDriver
}

func (c *yasConnector) Driver() driver.Driver {
	return c.driver
}

// Connect establishes a connection honoring ctx. The underlying C connect
// call cannot be interrupted, so it runs in a goroutine: on ctx cancellation
// the caller returns immediately, and the goroutine closes the orphaned
// connection once the C call finishes (bounded by the login_timeout DSN
// parameter, or the client default of 300s).
func (c *yasConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if ctx.Done() == nil {
		conn, err := GenYasconn(c.dsn)
		if err != nil {
			return nil, err
		}
		c.driver.setConn(conn)
		return conn, nil
	}

	type connResult struct {
		conn *YasConn
		err  error
	}
	ch := make(chan connResult)
	go func() {
		conn, err := GenYasconn(c.dsn)
		if err != nil {
			select {
			case ch <- connResult{err: err}:
			case <-ctx.Done():
			}
			return
		}
		select {
		case ch <- connResult{conn: conn}:
		case <-ctx.Done():
			// Caller already returned; release the orphaned connection.
			// Note: Close itself may block while the server is unresponsive.
			_ = conn.Close()
		}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		c.driver.setConn(r.conn)
		return r.conn, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (yasDriver *YasdbDriver) Conn() *YasConn {
	// 需要实际连接才会有conn，仅Open时为nil
	yasDriver.connMu.RLock()
	defer yasDriver.connMu.RUnlock()
	return yasDriver.conn
}

func GenYasconn(dsnStr string) (*YasConn, error) {
	dsn, err := ParseDSN(dsnStr)
	if err != nil {
		return nil, err
	}

	// 读回无时区日期时间类型使用的时区，默认 time.Local（纯客户端行为）
	timezone, err := parseTimeZoneLocation(dsn.timezone)
	if err != nil {
		return nil, err
	}

	var env *C.YapiEnv
	if err := yapiAllocEnv(&env); err != nil {
		return nil, err
	}
	if dsn.DataPath != "" {
		dataPath := stringToYasChar(dsn.DataPath)
		defer C.free(unsafe.Pointer(dataPath))

		dpLen := intToYacInt32(len(dsn.DataPath))
		if err := yapiSetEnvAttr(env, C.YAPI_ATTR_DATA_PATH, unsafe.Pointer(dataPath), dpLen); err != nil {
			_ = releaseEnv(env)
			return nil, err
		}
	}

	charset := C.YAPI_CHARSET_UTF8
	if err := yapiSetEnvAttr(env, C.YAPI_ATTR_CHARSET_CODE, unsafe.Pointer(&charset), 4); err != nil {
		_ = releaseEnv(env)
		return nil, err
	}

	driverName := stringToYasChar(_ClientDriverName)
	driverNameLen := intToYacInt32(len(_ClientDriverName))
	defer C.free(unsafe.Pointer(driverName))
	C.yapiSetEnvAttr(env, C.YAPI_ATTR_CLIENT_DRIVER, unsafe.Pointer(driverName), driverNameLen)

	var conn *C.YapiConnect

	url := stringToYasChar(dsn.Url)
	defer C.free(unsafe.Pointer(url))
	user := stringToYasChar(dsn.User)
	defer C.free(unsafe.Pointer(user))
	password := stringToYasChar(dsn.Password)
	defer C.free(unsafe.Pointer(password))
	urlLen := intToYacInt16(len(dsn.Url))
	userLen := intToYacInt16(len(dsn.User))
	pwLen := intToYacInt16(len(dsn.Password))

	if err := yapiAllocConnect(env, &conn); err != nil {
		_ = releaseEnv(env)
		return nil, err
	}

	yasConn := &YasConn{
		Env:               env,
		Conn:              conn,
		numberAsString:    dsn.numberAsString,
		cliPrepare:        dsn.cliPrepare,
		autocommit:        dsn.IsAutoCommit,
		dateFormat:        dsn.dateFormat,
		timeFormat:        dsn.timeFormat,
		timestampFormat:   dsn.timestampFormat,
		timestampTzFormat: dsn.timestampTzFormat,
		dsIntervalFormat:  dsn.dsIntervalFormat,
		ymIntervalFormat:  dsn.ymIntervalFormat,
		compatVector:      dsn.compatVector,
		timezone:          timezone,
	}

	if err := yasConn.setCompatVector(dsn.compatVector); err != nil {
		_ = yasConn.Close()
		return nil, err
	}

	if err := yasConn.setSslRootCer(dsn.sslRootCer); err != nil {
		_ = yasConn.Close()
		return nil, err
	}

	if err := yasConn.setHeartbeatEnable(dsn.heartbeatEnable); err != nil {
		_ = yasConn.Close()
		return nil, err
	}

	if err := yasConn.setLoginTimeout(dsn.loginTimeout); err != nil {
		_ = yasConn.Close()
		return nil, err
	}

	if err := yapiConnect2(conn, url, urlLen, user, userLen, password, pwLen); err != nil {
		_ = releaseEnv(env)
		return nil, err
	}

	if err := yasConn.setAutoCommit(dsn.IsAutoCommit); err != nil {
		_ = yasConn.Close()
		return nil, err
	}
	yasConn.autocommit = dsn.IsAutoCommit

	if err := yasConn.getConnAttr(); err != nil {
		_ = yasConn.Close()
		return nil, err
	}

	return yasConn, nil
}

type YasTx struct {
	Conn *YasConn
}

// Commit transaction commit
func (tx *YasTx) Commit() error {
	return tx.Conn.yacCommit()
}

// Rollback transaction rollback
func (tx *YasTx) Rollback() error {
	return tx.Conn.yacRollback()
}
