# gokao-daily - 多领域信息聚合服务

这是一个高度自动化、可扩展的信息聚合与分发系统，能够动态发现并处理不同信息领域，对每个领域进行内容抓取、处理、归档，并通过邮件分发。

## 项目特点

- **动态领域发现**: 无需修改代码，仅通过配置文件即可增加新的信息领域
- **并行处理**: 每个领域任务在独立的Goroutine中并发执行
- **严格测试**: 包含详尽的单元测试和质量测试
- **依赖注入**: 核心业务逻辑依赖于抽象接口，实现模块解耦

## 项目结构

```
gokao-daily/
├── main.go                 # 程序主入口
├── go.mod
├── go.sum
├── configs/
│   ├── config.yaml         # 全局配置 (SMTP设置)
│   └── domains/            # 领域配置目录
│       ├── gongkao.yaml    # "公考"领域定义
│       └── tech.yaml       # "科技"领域定义
├── internal/
│   ├── config/             # 配置加载与解析模块
│   ├── scraper/            # 内容抓取、处理与资源下载模块
│   ├── storage/            # 结构化存储模块
│   ├── emailer/            # 邮件发送模块
│   └── orchestrator/       # 核心业务流程编排器
├── data/                   # 持久化数据存储目录 (程序自动创建)
└── templates/              # 邮件模板目录
    ├── gongkao_daily.tmpl
    └── tech_weekly.tmpl
```

## 安装和使用

### 1. 克隆项目

```bash
git clone <repository-url>
cd gokao-daily
```

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置设置

#### 全局配置 (configs/config.yaml)

```yaml
smtp_host: smtp.gmail.com
smtp_port: 587
smtp_user: your-email@gmail.com
smtp_password: your-app-password  # 使用应用专用密码，非普通密码
```

#### 领域配置 (configs/domains/*.yaml)

每个YAML文件代表一个信息领域。文件名将成为领域ID。

示例 - `configs/domains/gongkao.yaml`:

```yaml
domain_name: "公考资讯"
template_file: "gongkao_daily.tmpl"
scrape_targets:
  - url: "http://www.gov.cn/xinwen/"
    list_item_selector: ".news_box .list li"
    link_selector: "a"
    title_selector: "a"
    date_selector: ".date"
    article_content_selector: ".pages_content"
subscribers:
  - "subscriber1@example.com"
  - "subscriber2@example.com"
```

### 4. 运行程序

```bash
go run main.go
```

## 测试

### 运行单元测试

```bash
go test ./...
```

### 运行质量测试

质量测试会对真实的政府网站进行抓取测试：

```bash
go test -v ./... -tags=quality
```

## 工作流程

1. **启动**: 程序加载全局配置和所有领域配置
2. **发现领域**: 扫描 `configs/domains/` 目录中的所有YAML文件
3. **并发处理**: 为每个领域启动独立的Goroutine进行处理
4. **三步流程**:
   - 抓取: 从配置的目标网站抓取今日新文章
   - 存储: 将文章和相关资源保存到本地文件系统
   - 邮件: 根据模板生成并发送邮件给订阅者

## 添加新领域

要添加新的信息领域，只需要：

1. 在 `configs/domains/` 目录下创建新的YAML配置文件
2. 在 `templates/` 目录下创建对应的邮件模板
3. 重新运行程序

无需修改任何代码！

## 邮件模板

邮件模板使用Go的 `html/template` 包。模板中可用的数据：

```go
type TemplateData struct {
    DomainName string
    Articles   []Article
}

type Article struct {
    Title           string
    OriginalURL     string
    PublicationDate time.Time
    MarkdownContent string
    Assets          []DownloadedAsset
}
```

## 故障排除

### 常见问题

1. **SMTP认证失败**:
   - 确保使用应用专用密码而非普通密码
   - 检查SMTP服务器设置

2. **抓取失败**:
   - 网站结构可能已变化，需要更新选择器
   - 检查网络连接

3. **配置错误**:
   - 验证YAML语法正确性
   - 确保所有必填字段已填写

### 日志

程序会输出详细的日志信息，包括：
- 配置加载状态
- 每个领域的处理进度
- 错误和警告信息

## 开发

### 代码架构

项目采用清洁架构模式：
- `internal/config`: 配置管理
- `internal/scraper`: 内容抓取
- `internal/storage`: 数据存储
- `internal/emailer`: 邮件发送
- `internal/orchestrator`: 业务编排

### 测试策略

- 单元测试: 每个模块都有完整的单元测试
- 集成测试: `orchestrator` 模块使用Mock对象进行集成测试
- 质量测试: 针对真实网站的端到端测试

## 许可证

[在此添加许可证信息]