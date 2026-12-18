# DSN 
`数据源名称(data source name, dsn)`是用来连接YashanDB，具有一定格式的字符串，里面包含了数据库用户名、密码、主机IP地址、端口号、连接参数等信息。  

## FORMAT
`DSN`的格式为：`user/password@host:port[?param1=value1&...&paramN=valueN]`  
- `user`: 数据库用户名，必填项
- `password`: 数据库用户密码，必填项
- `host`: 主机的ip地址，必填项
- `port`: 数据库服务端口，必填项
- `parameters`: 数据库连接参数，非必填项；支持的参数见下方 [PARAMETERS](#parameters) 节

特殊字符说明：
- 如果`user`和`password`中有特殊字符`/`、`@`、`\`，需要使用符号`\`进行转义
- eg: 数据库用户`user`为`s/ys@\`，在`DSN`中使用`s\/ys\@\\`来表示，完整示例参照下一节
- 参数值中的`/`、`@`、`\`同样支持转义写法（如`timezone=Asia\/Shanghai`），解析时会还原

## EXAMPLE
| DSN                                                | user    | password   | host      | port | parameters      |
| -------------------------------------------------- | ------- | ---------- | --------- | ---- | --------------- |
| `sys/yasdb_123@127.0.0.1:1688`                     | sys     | yasdb_123  | 127.0.0.1 | 1688 | -               |
| `sys/yasdb_123@127.0.0.1:1688?autocommit=true`     | sys     | yasdb_123  | 127.0.0.1 | 1688 | autocommit=true |
| `sys/yasdb\@_123@127.0.0.1:1688`                   | sys     | yasdb@_123 | 127.0.0.1 | 1688 | -               |
| `sys\//yasdb\@_123@127.0.0.1:1688`                 | sys/    | yasdb@_123 | 127.0.0.1 | 1688 | -               |
| `sys\/\\/yasdb_123@127.0.0.1:1688?autocommit=true` | `sys/\` | yasdb_123  | 127.0.0.1 | 1688 | autocommit=true |
其中，`-`表示该参数未设置

## PARAMETERS
布尔参数取值 `1`/`true` 为开启（不区分大小写），其余值为关闭；`cli_prepare` 相反，`0`/`false` 为关闭。参数名不区分大小写。

| 参数                  | 说明                                                                                     | 默认值                          |
| --------------------- | ---------------------------------------------------------------------------------------- | ------------------------------- |
| `autocommit`          | 自动提交事务                                                                             | `false`                         |
| `heartbeat_enable`    | 连接心跳                                                                                 | `false`                         |
| `number_as_string`    | NUMBER 类型以字符串返回（否则为 float64；也可用 `Number` 类型无损接收）                    | `false`                         |
| `compat_vector`       | 向量兼容模式，可选 `null`/`yashan`/`mysql`                                                 | 未设置                          |
| `cli_prepare`         | CLI prepare 模式：开启时 SELECT/DML 本地建句柄、执行时直发 SQL；关闭时走服务端 prepare。兼容旧写法 `cliprepare` | `true`                          |
| `ssl_root_cer`        | SSL 根证书路径                                                                           | 未设置                          |
| `login_timeout`       | 登录流程超时时间，单位秒，正整数                                                         | 未设置（使用客户端默认超时）     |
| `timezone`            | 读回无时区日期时间类型（DATE/TIME/SHORTDATE/TIMESTAMP）使用的时区，见下方 [TIMEZONE](#timezone) 节 | `auto`（进程本地时区）          |
| `ukey_name`           | UKey 认证用户名（与 `ukey_pin` 一起附加到连接 URL）                                        | 未设置                          |
| `ukey_pin`            | UKey 认证 PIN                                                                            | 未设置                          |
| `date_format`         | DATE 类型格式                                                                            | `yyyy-mm-dd`                    |
| `time_format`         | TIME 类型格式                                                                            | `hh24:mi:ss.ff`                 |
| `timestamp_format`    | TIMESTAMP 类型格式                                                                       | `yyyy-mm-dd hh24:mi:ss.ff`      |
| `timestamp_tz_format` | TIMESTAMP WITH TIME ZONE 类型格式                                                        | `yyyy-mm-dd hh24:mi:ss.ff tzh:tzm` |
| `ds_interval_format`  | DAY TO SECOND 间隔类型格式                                                               | `dd hh24:mi:ss.ff`              |
| `ym_interval_format`  | YEAR TO MONTH 间隔类型格式                                                               | `yy-mm`                         |

## TIMEZONE

`timezone` 参数指定驱动**读回**无时区日期时间类型时使用的时区，纯客户端行为，不查询数据库会话时区：

| 取值                       | 行为                                                       |
| -------------------------- | ---------------------------------------------------------- |
| 省略 / `auto` / `local`    | 使用进程本地时区 `time.Local`（默认）                      |
| `+08:00` / `-07:30` / `+0800` / `+08` | 使用对应固定偏移的时区（无夏令时概念）          |
| `UTC` / IANA 时区名（如 `Asia/Shanghai`） | 由 Go 标准库 `time.LoadLocation` 解析（IANA 名需要运行环境可加载 tzdata；DSN 中 `/` 建议转义为 `\/`） |
| `server`                   | **不支持**，解析 DSN 时报错                                  |

示例：

```go
// 默认 auto，使用进程本地时区
db, err := sql.Open("yasdb", "user/password@127.0.0.1:1688")

// 显式固定偏移（纯客户端行为）
db, err = sql.Open("yasdb", "user/password@127.0.0.1:1688?timezone=+08:00")

// 使用 IANA 时区名
db, err = sql.Open("yasdb", `user/password@127.0.0.1:1688?timezone=Asia\/Shanghai`)
```

语义与注意事项：

- 只影响读回：`DATE`、`TIME`、`SHORTDATE`、`TIMESTAMP` 及 DATE 的 OUT 绑定读回。`TIMESTAMP WITH TIME ZONE` / `TIMESTAMP WITH LOCAL TIME ZONE` 不受影响，仍按值自身偏移或原有服务端逻辑处理。
- 写入仍按传入 `time.Time` 自身的墙上时间字段存储。若写入值与读回时区不一致，读回后得到的时间可能与原绝对时刻不同，这是无时区类型的固有语义。要使写入和读回完全一致，传入的 `time.Time` 应处于配置的时区，或在绑定前自行转换到该时区。
- 固定偏移没有夏令时；需要夏令时切换的业务请使用 IANA 时区名。
- `auto` 使用进程本地时区，不会查询数据库会话时区；进程时区与数据库会话时区不同时，需显式指定 `timezone`。
- 不提供 `timezone=server`，避免 `ALTER SESSION SET TIME_ZONE` 后缓存失效、连接池中会话时区不一致等问题。