# AGENTS.md

This file provides guidance to AI coding agents (Claude Code, etc.) when working with code in this repository.

## Project Overview

**yashandb-go** 是 YashanDB（崖山数据库）的官方 Go 语言驱动，实现了 Go 的 `database/sql` 接口。该项目采用混合架构：Go 代码通过 CGO 绑定 C 库 yacapi 来与 YashanDB 通信。

- 模块路径：`github.com/yashan-technologies/yashandb-go`

## Common Commands

```bash
# 运行测试（需要可连接的 YashanDB 实例，通过 -dsn 指定连接串）
go test -v ./... -dsn "user/password@host:port"

# 最小验证：只测连接
go test -v -run TestConnect . -dsn "user/password@host:port"

# 构建所有包和示例
go build ./...

# 打包源码
python build.py package -o <output_path>

# 运行单个示例
go run ./_examples/simple/main.go -dsn "user/pass@host:port"

# 更新 yacapi（C 库，git subtree 管理）
git subtree pull --prefix=yacapi https://github.com/yashan-technologies/yashandb-yacapi.git master --squash
```

测试环境准备与常见失败原因（数据库/C 客户端版本不匹配等）见 [docs/testing.md](docs/testing.md)。

## Architecture

### 代码结构

```
yashandb-go/
├── yasdb.go          # 驱动入口，注册 "yasdb" driver
├── driver.go         # 实现 driver.Driver 接口
├── connection.go     # 实现 driver.Conn 接口
├── statement.go      # 实现 driver.Stmt 接口
├── rows.go           # 实现 driver.Rows 接口
├── dsn.go            # DSN 解析
├── types.go          # Go 与 YashanDB 类型转换（CGO 绑定）
├── number.go         # NUMBER 类型无损映射（Number 类型及绑定/读取转换）
├── vector.go         # Vector 向量类型
├── plsql_debug.go    # PL/SQL 调试支持
├── time_format.go    # 日期/时间格式处理
├── commons.go        # 公共工具（bindInfo、类型名映射等）
├── errors.go         # 错误类型定义
├── require.go        # build tag=require 时引入 yacapi 源码（供 go mod vendor）
├── yacapi/           # C API 子树（git subtree）
├── yacapi.go.h       # CGO 头文件（包含所有 C 源文件）
├── docs/             # 安装/测试文档
├── assert/           # 测试断言辅助包
└── _examples/        # 使用示例
```

### 数据流

```
Go Application → database/sql → yashandb-go → CGO → yacapi (C) → YashanDB
```

### 核心接口实现

- `YasdbDriver` - 驱动结构，注册到 `database/sql`
- `YasConn` - 数据库连接，实现线程安全（mutex）
- `YasStmt` - SQL 语句，支持预处理
- `YasRows` - 查询结果集
- `YasTx` - 事务

### DSN 格式

```
user/password@host:port[?param1=value1&...]
```

常用参数（定义见 [dsn.go](dsn.go)）：
- `autocommit` - 自动提交
- `number_as_string` - NUMBER 类型以字符串返回（默认 float64）
- `heartbeat_enable` - 连接心跳
- `compat_vector` - 向量兼容模式（null/yashan/mysql）
- `cli_prepare` - CLI prepare 模式
- `ssl_root_cer` - SSL 根证书路径
- `login_timeout` - 登录流程超时（秒，正整数；未设置时不设置该属性，使用客户端默认超时）
- `timezone` - 读回无时区日期时间类型（DATE/TIME/SHORTDATE/TIMESTAMP）的时区：`auto`/`local`（默认，进程本地时区）、固定偏移（`+08:00`/`+0800`/`+08`）、`UTC` 或 IANA 时区名（如 `Asia/Shanghai`）；纯客户端行为，不支持 `server`
- `date_format`, `time_format`, `timestamp_format`, `timestamp_tz_format`, `ds_interval_format`, `ym_interval_format` - 日期/时间/间隔格式

完整说明见 [DSNFormat.md](DSNFormat.md)。

### 关键文件

| 文件 | 职责 |
|------|------|
| [yasdb.go](yasdb.go) | 驱动注册 |
| [driver.go](driver.go) | 创建连接 |
| [connection.go](connection.go) | 连接管理、事务 |
| [statement.go](statement.go) | SQL 执行、参数绑定（IN/OUT/IN OUT） |
| [rows.go](rows.go) | 结果集遍历 |
| [types.go](types.go) | 类型映射 |
| [dsn.go](dsn.go) | 连接字符串解析 |
| [number.go](number.go) | NUMBER 无损转换 |
| [vector.go](vector.go) | Vector 类型 |

## Development Notes

- Go 版本要求 1.18+
- 需要 CGO 支持（依赖 yacapi C 库）；运行时动态加载 YashanDB C 客户端（yacli）
- 动态库加载顺序：先尝试系统路径（直接 `dlopen`/`LoadLibraryA`），失败后再找 `~/.yashandb`（Windows 为 `%USERPROFILE%\.yashandb`）下的客户端库
- 连接和语句使用 mutex 实现线程安全
- 完全支持 `context.Context` 用于取消和超时
- 集成测试需要真实数据库：`go test -v ./... -dsn "user/password@host:port"`；Vector 用例要求数据库 23.5+ 且 C 客户端版本匹配，详见 [docs/testing.md](docs/testing.md)

## NUMBER 类型支持

### 概述

NUMBER 采用无损映射方案（替代旧的 float64 有损转换）：

- 查询读取：默认 `float64`；DSN 加 `number_as_string=true` 时返回字符串；也可用 `Number` 类型接收（实现 `sql.Scanner`/`driver.Valuer`，支持 JSON/Text 编解码）
- `Number` 提供 `Int64()`/`Float64()`/`Text()` 等无损取值方法，见 [number.go](number.go)
- IN 绑定：支持 `Number`、`*Number` 及 `*sql.NullBool`/`*sql.NullFloat64`/`*sql.NullInt64`/`*sql.NullString`（在 `CheckNamedValue` 中识别）
- OUT/IN OUT 绑定目标类型：`*float64`、`*int64`、`*string`、`*Number`；底层统一走 `C.YapiNumber` 二进制格式，文本转换由 `yapiNumberToString`/`stringToYapiNumber` 完成

### 相关文件

| 文件 | 职责 |
|------|------|
| [number.go](number.go) | Number 类型定义、CGO 转换、绑定/读取辅助函数 |
| [statement.go](statement.go) | `CheckNamedValue`、`getInputBindValue`、OUT/IN OUT 绑定与回写 |
| [rows.go](rows.go) | NUMBER/NUMBER_FLOAT 读取（受 `number_as_string` 影响） |
| [commons.go](commons.go) | `bindInfo`（Vector/Number 共用绑定信息结构） |

## Vector 数据类型支持

### 概述

Vector 是 YashanDB 的向量数据类型，用于存储 embeddings/向量数据。Go 驱动需要通过 CGO 调用 yacapi C 库来实现支持。

注意：`Vector.Value()` 返回字符串表示（供 gorm 等 ORM 做日志格式化），**不能返回 Vector 自身**，否则 gorm logger 会无限递归。实际参数绑定由 `CheckNamedValue` 识别 Vector 类型走专用路径，不依赖 `Value()` 返回值。

### 适配要点

1. **新增 C 文件需要添加到 yacapi.go.h**
   - 如果在 yacapi/src/ 下新增 .c 文件，需要在 yacapi.go.h 中添加 `#include`
   - 例如：`#include "yacapi/src/yapi_vector.c"`

2. **C 结构体 union 访问**
   - yacapi 使用 union 存储不同类型的元数据（如 precision/scale 或 vector format）
   - 不能直接访问 union 字段，需要使用 yacapi 提供的辅助函数
   - 例如：使用 `yapiColumnDescGetPrecision()` 而非 `item.precision`

3. **CGO 函数绑定模式**
   ```go
   func yapiXXX(param *C.YapiType) error {
       if param == nil {
           return ErrXXXNil()  // 添加空值检查
       }
       runtime.LockOSThread()
       defer runtime.UnlockOSThread()
       return checkYasError(C.yapiXXX(param))
   }
   ```

4. **新增错误类型**
   - 在 errors.go 中添加对应的错误函数
   - 例如：`func ErrVectorNil() *YasBaseError`

### 相关文件

| 文件 | 职责 |
|------|------|
| [vector.go](vector.go) | Vector 类型定义 |
| [types.go](types.go) | Vector CGO 绑定 |
| [connection.go](connection.go) | vectorRead 方法 |
| [statement.go](statement.go) | Vector 参数绑定 |
| [rows.go](rows.go) | Vector 数据读取 |
| [commons.go](commons.go) | GetDatabaseTypeName, vectorFree |
| [yacapi.go.h](yacapi.go.h) | CGO 头文件（包含所有 C 源文件） |