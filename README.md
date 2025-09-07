# MyBlog 项目

## 运行环境

- 操作系统：Windows（也支持 macOS/Linux）
- Go 版本：1.18 及以上
- 数据库：MySQL 5.7+（默认连接配置为 `root:root@tcp(127.0.0.1:3306)/gorm`）

## 依赖安装

1. 安装 Go 环境  
   [Go 官方下载地址](https://golang.org/dl/)

2. 安装 MySQL 并创建数据库  
   数据库名建议为 `gorm`，账号密码可在代码中修改。

3. 克隆项目代码
   ```bash
   git clone https://github.com/yourname/myblog.git cd myblog
   ```
4. 安装依赖包 

## 启动方式

1. 启动 MySQL 服务，并确保连接信息正确。

2. 运行项目
   ```bash
   go run main.go
   ```

3. 默认监听端口为 8080，可通过 Postman 或 curl 进行接口测试。

## 主要依赖

- [gin](https://github.com/gin-gonic/gin)
- [gorm](https://gorm.io/)
- [mysql 驱动](https://github.com/go-sql-driver/mysql)
- [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)
- [jwt](https://github.com/golang-jwt/jwt)

## 其他说明

- 首次启动会自动迁移数据表结构。
- 日志信息和错误会记录到数据库 `LogEntry` 表。
- 详细接口文档请参考代码注释。