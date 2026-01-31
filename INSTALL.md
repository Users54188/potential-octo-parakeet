# CloudQuantBot 安装和部署指南

本文档提供 CloudQuantBot 的详细安装和部署说明。

## 目录

- [系统要求](#系统要求)
- [本地安装](#本地安装)
- [Docker 部署](#docker-部署)
- [云服务器部署](#云服务器部署)
- [配置指南](#配置指南)
- [常见问题](#常见问题)

## 系统要求

### 最低要求
- CPU: 2核
- 内存: 2GB
- 磁盘: 10GB 可用空间
- 网络: 稳定的互联网连接

### 推荐配置
- CPU: 4核+
- 内存: 4GB+
- 磁盘: 50GB+ SSD
- 网络: 低延迟连接

## 本地安装

### 1. 安装 Go

#### macOS
```bash
brew install go
```

#### Linux (Ubuntu/Debian)
```bash
wget https://go.dev/dl/go1.24.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
```

#### Windows
从 https://go.dev/dl/ 下载安装包并运行。

### 2. 克隆项目
```bash
git clone https://github.com/yourusername/CloudQuantBot.git
cd CloudQuantBot
```

### 3. 安装依赖
```bash
go mod download
```

### 4. 安装 SQLite (可选)
系统通常会自动处理。如果需要手动安装：

```bash
# Ubuntu/Debian
sudo apt-get install sqlite3

# macOS
brew install sqlite

# Windows
从 https://www.sqlite.org/download.html 下载
```

### 5. 配置环境变量
```bash
# 编辑 .bashrc 或 .zshrc
export DEEPSEEK_API_KEY="your_api_key_here"
```

### 6. 运行程序
```bash
# 直接运行
go run cmd/main.go

# 或者编译后运行
go build -o cloudquantbot ./cmd/main.go
./cloudquantbot
```

## Docker 部署

### 1. 安装 Docker

#### Ubuntu/Debian
```bash
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
```

#### macOS
下载并安装 Docker Desktop for Mac

#### Windows
下载并安装 Docker Desktop for Windows

### 2. 配置环境变量
创建 `.env` 文件：
```bash
echo "DEEPSEEK_API_KEY=your_api_key_here" > .env
```

### 3. 构建镜像
```bash
docker build -t cloudquantbot:latest .
```

### 4. 运行容器
```bash
# 使用 docker-compose
docker-compose up -d

# 或使用 docker run
docker run -d \
  --name cloudquantbot \
  -p 8080:8080 \
  -e DEEPSEEK_API_KEY="your_api_key_here" \
  -v $(pwd)/data:/app/data \
  -v $(pwd)/config:/app/config \
  --restart unless-stopped \
  cloudquantbot:latest
```

### 5. 查看日志
```bash
docker-compose logs -f cloudquantbot
# 或
docker logs -f cloudquantbot
```

### 6. 停止服务
```bash
docker-compose down
# 或
docker stop cloudquantbot
docker rm cloudquantbot
```

## 云服务器部署

### AWS EC2

1. **启动实例**
   - 选择 Ubuntu 22.04 LTS AMI
   - 实例类型: t3.medium 或更高
   - 安全组: 开放 8080 端口

2. **连接到实例**
   ```bash
   ssh -i your-key.pem ubuntu@your-instance-ip
   ```

3. **安装 Docker**
   ```bash
   curl -fsSL https://get.docker.com -o get-docker.sh
   sudo sh get-docker.sh
   sudo usermod -aG docker ubuntu
   ```

4. **部署应用**
   ```bash
   git clone https://github.com/yourusername/CloudQuantBot.git
   cd CloudQuantBot
   
   echo "DEEPSEEK_API_KEY=your_api_key_here" > .env
   docker-compose up -d
   ```

### 阿里云 ECS

1. **创建 ECS 实例**
   - 镜像: Ubuntu 22.04
   - 实例规格: 2核4GB 或更高
   - 安全组: 开放 8080 端口

2. **部署步骤**
   同 AWS EC2

### 腾讯云 CVM

1. **创建云服务器**
   - 镜像: Ubuntu 22.04
   - 实例规格: 2核4GB 或更高
   - 安全组: 开放 8080 端口

2. **部署步骤**
   同 AWS EC2

## 配置指南

### 基本配置

编辑 `config.yaml`:

```yaml
# 监控的股票列表
symbols:
  - sh600000  # 平安银行
  - sh601398  # 工商银行
  # ... 添加更多

# DeepSeek 配置
llm:
  api_key: "${DEEPSEEK_API_KEY}"
  model: "deepseek-chat"
```

### 高级配置

#### 数据库配置
```yaml
db:
  type: "sqlite"
  path: "./data/quant.db"
  max_connections: 10
```

#### 风险管理配置
```yaml
risk:
  max_loss_per_trade: 5.0
  max_position_size: 50.0
  daily_loss_limit: 20.0
  stop_loss_ratio: 0.02
  take_profit_ratio: 0.05
```

#### HTTP API 配置
```yaml
http:
  listen: "0.0.0.0:8080"
  timeout: 30s
  cors_enabled: true
  cors_origins:
    - "*"
```

详细配置说明请参考 [CONFIG.md](CONFIG.md)。

## 常见问题

### 1. Go 编译错误

**问题**: `go: command not found`

**解决**: 确保已安装 Go 并设置 PATH

```bash
which go
go version
```

### 2. SQLite 驱动错误

**问题**: `no such package "github.com/mattn/go-sqlite3"`

**解决**: 
```bash
go mod tidy
go mod download
```

### 3. DeepSeek API 连接失败

**问题**: API 请求失败或超时

**解决**:
- 检查 API Key 是否正确
- 确认网络连接
- 增加超时时间配置

### 4. Docker 容器无法启动

**问题**: 容器启动后立即退出

**解决**:
```bash
# 查看日志
docker logs cloudquantbot

# 检查配置文件
cat config.yaml
```

### 5. 数据库文件权限错误

**问题**: `database is locked`

**解决**:
```bash
chmod 666 ./data/quant.db
```

### 6. 端口已被占用

**问题**: `bind: address already in use`

**解决**:
```bash
# 查找占用端口的进程
lsof -i :8080

# 或者修改配置文件中的端口
http:
  listen: "0.0.0.0:8081"
```

### 7. 内存不足

**问题**: 程序因 OOM (Out of Memory) 被杀死

**解决**:
- 减少监控的股票数量
- 缩短 K 线缓存时间
- 增加系统内存

## 验证安装

运行以下命令验证安装是否成功：

```bash
# 检查服务健康状态
curl http://localhost:8080/api/health

# 预期响应
{
  "status": "ok",
  "timestamp": "2024-01-31T10:30:00Z"
}
```

## 更新升级

### 本地更新
```bash
git pull origin main
go mod download
go build -o cloudquantbot ./cmd/main.go
```

### Docker 更新
```bash
docker-compose pull
docker-compose down
docker-compose up -d
```

## 监控和日志

### 查看实时日志
```bash
# 本地运行
tail -f /var/log/cloudquantbot.log

# Docker
docker logs -f cloudquantbot
```

### 系统资源监控
```bash
# CPU 和内存
top

# 磁盘使用
df -h

# 网络连接
netstat -tulpn | grep 8080
```

## 性能优化

### 1. 数据库优化
- 定期清理历史数据
- 添加适当的索引
- 使用内存数据库（Redis）

### 2. 网络优化
- 使用 CDN 加速 API 访问
- 启用 HTTP/2
- 配置连接池

### 3. 应用优化
- 调整并发数量
- 优化指标计算算法
- 使用缓存

## 安全建议

1. **API Key 保护**
   - 不要将 API Key 提交到版本控制
   - 使用环境变量存储
   - 定期轮换密钥

2. **网络安全**
   - 配置防火墙规则
   - 使用 HTTPS
   - 限制 API 访问频率

3. **数据安全**
   - 定期备份数据库
   - 加密敏感数据
   - 实施访问控制

## 获取帮助

如果遇到问题：

1. 查看 [README.md](README.md) 了解项目概况
2. 查看 [DEVELOPMENT.md](DEVELOPMENT.md) 了解开发指南
3. 提交 [Issue](https://github.com/yourusername/CloudQuantBot/issues)
4. 加入社区讨论

## 许可证

MIT License
