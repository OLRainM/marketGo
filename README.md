# 电脑商城管理系统后端

基于 Go + Gin + sqlx + Redis 构建的高性能电商后端系统

---

## 🚀 快速开始

### 环境要求
- Go 1.21+
- MySQL 8.0+
- Redis 5.0+

### 安装依赖
```bash
go mod tidy
```

### 配置数据库
1. 执行数据库初始化脚本
```bash
mysql -u root -p < database_init.sql
mysql -u root -p < database_test_data.sql
```

2. 修改配置文件 `config/config.yaml`
```yaml
mysql:
  username: root
  password: your_password
  database: computer_mall
```

### 启动服务
```bash
go run cmd/api/main.go
```

---

## 📚 项目文档

- [项目架构说明](./PROJECT_STRUCTURE.md)
- [数据库设计文档](./docs/README.md)
- [SQL使用说明](./SQL_USAGE.md)

---

## 🏗️ 技术栈

| 组件 | 技术选型 | 说明 |
|------|---------|------|
| 语言 | Go 1.21+ | 高性能编程语言 |
| Web框架 | Gin | 轻量级高性能框架 |
| 数据库 | MySQL 8.0 | 关系型数据库 |
| 缓存 | Redis | 内存数据库 |
| ORM | sqlx + squirrel | 原生SQL控制 |
| 配置 | Viper | YAML配置管理 |
| 日志 | Zap + Lumberjack | 高性能日志系统 |
| 认证 | JWT | Token认证 |

---

## 📂 目录结构

```
marketGo/
├── cmd/api/              # 应用入口
├── config/               # 配置文件
├── internal/             # 内部代码
│   ├── config/          # 配置结构体
│   ├── controller/      # 控制器层
│   ├── service/         # 业务逻辑层
│   ├── repository/      # 数据访问层
│   ├── model/           # 数据模型
│   ├── middleware/      # 中间件
│   └── router/          # 路由
├── pkg/                  # 公共包
│   └── response/        # 响应封装
├── docs/                 # 技术文档
├── logs/                 # 日志目录
└── database_*.sql        # 数据库脚本
```

---

## 🎯 核心功能

### 已完成
- ✅ 项目骨架搭建
- ✅ 配置管理（Viper）
- ✅ 日志系统（Zap）
- ✅ 统一响应封装
- ✅ 数据库表设计
- ✅ 完整技术文档

### 开发中
- ⏳ 数据库连接池
- ⏳ Redis客户端
- ⏳ JWT中间件
- ⏳ 用户模块
- ⏳ 商品模块
- ⏳ 订单模块

---

## 🔐 API响应格式

所有API统一返回JSON格式：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {...}
}
```

**响应码说明：**
- `0` - 成功
- `10001` - 参数错误
- `10002` - 未授权
- `10005` - 服务器错误

---

## 📊 数据库设计

### 核心表
- `user` - 用户表
- `category` - 商品分类表
- `product_spu` - 商品SPU表
- `product_sku` - 商品SKU表
- `order_info` - 订单主表
- `order_item` - 订单明细表

详细设计见 [数据库文档](./docs/01_database_design.md)

---

## 🛠️ 开发指南

### 代码规范
- 遵循Go官方代码规范
- 使用`gofmt`格式化代码
- 每个公开函数需要注释

### 分支管理
- `main` - 主分支（稳定版本）
- `dev` - 开发分支
- `feature/*` - 功能分支

### 提交规范
```
feat: 新增功能
fix: 修复bug
docs: 文档更新
style: 代码格式调整
refactor: 重构代码
test: 测试相关
chore: 构建/工具链
```

---

## 📞 联系方式

如有问题，请查阅项目文档或提交Issue。

---

## 📄 许可证

MIT License

---

**Happy Coding! 🎉**
