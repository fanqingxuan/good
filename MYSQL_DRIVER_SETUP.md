# MySQL 驱动配置说明

## 问题描述

在运行 GoFrame v2 项目时，如果遇到以下错误：

```
cannot find database driver for specified database type "mysql"
```

这是因为 GoFrame v2.x 将数据库驱动从核心框架中分离出来了，需要单独导入。

## 解决方案

项目已经配置好 MySQL 驱动，包含以下修改：

### 1. go.mod 文件

添加了 MySQL 驱动依赖：

```go
require (
	github.com/gogf/gf/contrib/drivers/mysql/v2 v2.9.5
	github.com/gogf/gf/v2 v2.9.5
)
```

### 2. main.go 文件

在 main.go 中导入驱动（使用空导入）：

```go
package main

import (
	_ "demo/internal/packed"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"  // MySQL 驱动

	"github.com/gogf/gf/v2/os/gctx"
	"demo/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
```

## 为什么使用空导入？

使用 `_ "github.com/gogf/gf/contrib/drivers/mysql/v2"` 的原因：

1. **空导入（Blank Import）** - 使用 `_` 前缀表示只执行包的 `init()` 函数
2. **驱动注册** - MySQL 驱动在其 `init()` 函数中会自动注册到 GoFrame 的数据库驱动管理器
3. **无需显式调用** - 不需要在代码中显式使用这个包的任何函数

## 其他数据库驱动

如果需要使用其他数据库，可以导入相应的驱动：

### PostgreSQL
```go
_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
```

### SQLite
```go
_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
```

### SQL Server
```go
_ "github.com/gogf/gf/contrib/drivers/mssql/v2"
```

### Oracle
```go
_ "github.com/gogf/gf/contrib/drivers/oracle/v2"
```

## 验证驱动是否正确加载

启动应用后，查看日志输出。如果没有驱动错误，说明配置正确。

你也可以在代码中验证：

```go
package main

import (
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	ctx := gctx.New()

	// 测试数据库连接
	db := gdb.Instance()
	if db == nil {
		fmt.Println("数据库实例创建失败")
		return
	}

	// 测试 Ping
	err := db.PingMaster()
	if err != nil {
		fmt.Printf("数据库连接失败: %v\n", err)
		return
	}

	fmt.Println("数据库连接成功！")
}
```

## 常见问题

### Q: 为什么不使用 `import "github.com/go-sql-driver/mysql"`？

A: 虽然 `go-sql-driver/mysql` 是底层的 MySQL 驱动，但 GoFrame 使用了自己的驱动封装，提供了更多功能和更好的集成。GoFrame 的 MySQL 驱动内部会使用 `go-sql-driver/mysql`。

### Q: 可以同时导入多个数据库驱动吗？

A: 可以！你可以同时导入多个驱动，GoFrame 会根据配置文件中的连接字符串自动选择合适的驱动：

```go
import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
)
```

### Q: 驱动版本必须和 GoFrame 版本一致吗？

A: 是的，建议保持驱动版本和 GoFrame 版本一致，以避免兼容性问题。例如，如果使用 GoFrame v2.9.5，驱动也应该使用 v2.9.5。

## 参考链接

- [GoFrame 数据库驱动官方文档](https://github.com/gogf/gf/tree/master/contrib/drivers)
- [GoFrame MySQL 驱动](https://github.com/gogf/gf/tree/master/contrib/drivers/mysql)
- [GoFrame 数据库配置](https://goframe.org/docs/core/gdb-config)

## 更新日志

- 2025-01-03: 初始版本，添加 MySQL 驱动配置
