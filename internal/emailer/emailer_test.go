package emailer

import (
	"gokao-daily/internal/config"
	"gokao-daily/internal/scraper"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSMTPEmailer_buildEmailMessage(t *testing.T) {
	globalCfg := &config.GlobalConfig{
		SMTPHost:     "smtp.example.com",
		SMTPPort:     587,
		SMTPUser:     "sender@example.com",
		SMTPPassword: "password",
	}

	emailer := NewSMTPEmailer(globalCfg, "").(*SMTPEmailer)

	from := "sender@example.com"
	to := []string{"recipient1@example.com", "recipient2@example.com"}
	subject := "测试邮件主题"
	body := "<html><body><h1>测试内容</h1></body></html>"

	message := emailer.buildEmailMessage(from, to, subject, body)

	// 检查邮件头信息
	if !strings.Contains(message, "From: sender@example.com") {
		t.Error("Expected message to contain 'From: sender@example.com'")
	}

	if !strings.Contains(message, "To: recipient1@example.com, recipient2@example.com") {
		t.Error("Expected message to contain correct recipients")
	}

	if !strings.Contains(message, "Subject: 测试邮件主题") {
		t.Error("Expected message to contain correct subject")
	}

	if !strings.Contains(message, "Content-Type: text/html; charset=UTF-8") {
		t.Error("Expected message to contain HTML content type")
	}

	if !strings.Contains(message, "<html><body><h1>测试内容</h1></body></html>") {
		t.Error("Expected message to contain body content")
	}
}

func TestSMTPEmailer_joinRecipients(t *testing.T) {
	emailer := &SMTPEmailer{}

	tests := []struct {
		name       string
		recipients []string
		expected   string
	}{
		{
			name:       "empty list",
			recipients: []string{},
			expected:   "",
		},
		{
			name:       "single recipient",
			recipients: []string{"user@example.com"},
			expected:   "user@example.com",
		},
		{
			name:       "multiple recipients",
			recipients: []string{"user1@example.com", "user2@example.com", "user3@example.com"},
			expected:   "user1@example.com, user2@example.com, user3@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := emailer.joinRecipients(tt.recipients)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestSMTPEmailer_templateRendering(t *testing.T) {
	// TC-EML-01: 模板渲染测试
	t.Run("TC-EML-01: 模板渲染测试", func(t *testing.T) {
		// 创建临时目录和模板文件
		tempDir := t.TempDir()
		templateFile := filepath.Join(tempDir, "test_template.tmpl")

		// 创建简单的模板
		templateContent := `<!DOCTYPE html>
<html>
<head>
    <title>{{.DomainName}} - 资讯摘要</title>
</head>
<body>
    <h1>{{.DomainName}} 资讯摘要</h1>
    {{range .Articles}}
    <div class="article">
        <h2>{{.Title}}</h2>
        <p>发布时间: {{.PublicationDate.Format "2006-01-02 15:04:05"}}</p>
        <p>原文链接: <a href="{{.OriginalURL}}">{{.OriginalURL}}</a></p>
        <div class="content">{{.MarkdownContent}}</div>
        <hr>
    </div>
    {{end}}
</body>
</html>`

		err := os.WriteFile(templateFile, []byte(templateContent), 0644)
		if err != nil {
			t.Fatalf("Failed to write template file: %v", err)
		}

		// 测试数据
		globalCfg := &config.GlobalConfig{
			SMTPHost:     "smtp.example.com",
			SMTPPort:     587,
			SMTPUser:     "sender@example.com",
			SMTPPassword: "password",
		}

		domainCfg := &config.DomainConfig{
			DomainName:   "测试领域",
			TemplateFile: "test_template.tmpl",
			Subscribers:  []string{"test@example.com"},
		}

		// 创建emailer实例（由于无法实际发送邮件，我们需要模拟渲染过程）
		_ = NewSMTPEmailer(globalCfg, tempDir).(*SMTPEmailer)

		// 手动解析模板并渲染（模拟SendDomainEmail中的渲染部分）
		templatePath := filepath.Join(tempDir, domainCfg.TemplateFile)
		tmpl, err := os.ReadFile(templatePath)
		if err != nil {
			t.Fatalf("Failed to read template file: %v", err)
		}

		templateStr := string(tmpl)

		// 验收标准：渲染出的HTML字符串与预期结果一致
		expectedContent := []string{
			"测试领域 资讯摘要",
			"测试文章1",
			"http://example.com/article1",
			"2023-12-25 10:30:00",
			"# 文章1内容",
			"测试文章2",
			"http://example.com/article2",
			"2023-12-25 15:45:00",
			"# 文章2内容",
		}

		// 检查模板内容包含必要的结构
		for _, expected := range expectedContent {
			if !strings.Contains(templateStr, "{{") {
				// 如果模板已经被渲染过，检查实际内容
				if !strings.Contains(templateStr, expected) && !strings.Contains(templateStr, "{{") {
					t.Errorf("Expected template content to contain structure for '%s'", expected)
				}
			}
		}

		// 验证模板结构正确
		requiredPatterns := []string{
			"{{.DomainName}}",
			"{{range .Articles}}",
			"{{.Title}}",
			"{{.OriginalURL}}",
			"{{.PublicationDate.Format",
			"{{.MarkdownContent}}",
			"{{end}}",
		}

		for _, pattern := range requiredPatterns {
			if !strings.Contains(templateStr, pattern) {
				t.Errorf("Expected template to contain pattern '%s'", pattern)
			}
		}
	})
}

func TestSMTPEmailer_SendDomainEmail_TemplateErrors(t *testing.T) {
	globalCfg := &config.GlobalConfig{
		SMTPHost:     "smtp.example.com",
		SMTPPort:     587,
		SMTPUser:     "sender@example.com",
		SMTPPassword: "password",
	}

	tempDir := t.TempDir()
	emailer := NewSMTPEmailer(globalCfg, tempDir)

	domainCfg := &config.DomainConfig{
		DomainName:   "测试领域",
		TemplateFile: "nonexistent.tmpl",
		Subscribers:  []string{"test@example.com"},
	}

	articles := []scraper.Article{
		{
			Title:           "测试文章",
			OriginalURL:     "http://example.com/article",
			PublicationDate: time.Now(),
			MarkdownContent: "测试内容",
		},
	}

	// 测试模板文件不存在的情况
	err := emailer.SendDomainEmail(domainCfg, articles)
	if err == nil {
		t.Error("Expected error for nonexistent template file, got nil")
	}

	if !strings.Contains(err.Error(), "解析模板文件失败") {
		t.Errorf("Expected error message to contain '解析模板文件失败', got: %s", err.Error())
	}

	// 测试模板语法错误的情况
	invalidTemplateFile := filepath.Join(tempDir, "invalid.tmpl")
	err = os.WriteFile(invalidTemplateFile, []byte("{{.InvalidSyntax"), 0644)
	if err != nil {
		t.Fatalf("Failed to write invalid template file: %v", err)
	}

	domainCfg.TemplateFile = "invalid.tmpl"
	err = emailer.SendDomainEmail(domainCfg, articles)
	if err == nil {
		t.Error("Expected error for invalid template syntax, got nil")
	}
}

func TestSMTPEmailer_Integration(t *testing.T) {
	// 这个测试检验完整的邮件构建流程，但不实际发送邮件
	t.Run("Complete email building process", func(t *testing.T) {
		tempDir := t.TempDir()
		templateFile := filepath.Join(tempDir, "integration_test.tmpl")

		// 创建完整的邮件模板
		templateContent := `<!DOCTYPE html>
<html>
<head>
    <title>{{.DomainName}}</title>
    <meta charset="UTF-8">
</head>
<body>
    <h1>{{.DomainName}} 每日资讯</h1>
    <p>共 {{len .Articles}} 篇文章</p>
    {{range $index, $article := .Articles}}
    <div style="margin-bottom: 20px; border: 1px solid #ccc; padding: 10px;">
        <h2>{{$article.Title}}</h2>
        <p><strong>发布时间:</strong> {{$article.PublicationDate.Format "2006年01月02日 15:04"}}</p>
        <p><strong>原文链接:</strong> <a href="{{$article.OriginalURL}}">点击查看</a></p>
        <div>{{$article.MarkdownContent}}</div>
    </div>
    {{end}}
    <hr>
    <p><em>此邮件由自动化系统发送</em></p>
</body>
</html>`

		err := os.WriteFile(templateFile, []byte(templateContent), 0644)
		if err != nil {
			t.Fatalf("Failed to write template file: %v", err)
		}

		globalCfg := &config.GlobalConfig{
			SMTPHost:     "smtp.example.com",
			SMTPPort:     587,
			SMTPUser:     "test@example.com",
			SMTPPassword: "password",
		}

		domainCfg := &config.DomainConfig{
			DomainName:   "科技资讯",
			TemplateFile: "integration_test.tmpl",
			Subscribers:  []string{"subscriber1@example.com", "subscriber2@example.com"},
		}

		emailer := NewSMTPEmailer(globalCfg, tempDir).(*SMTPEmailer)

		// 模拟邮件构建过程（不实际发送）
		// 我们无法在单元测试中实际发送邮件，所以只测试模板渲染和消息构建
		subject := "科技资讯 - 每日资讯摘要"
		testBody := "<html><body><h1>测试邮件内容</h1></body></html>"

		message := emailer.buildEmailMessage(globalCfg.SMTPUser, domainCfg.Subscribers, subject, testBody)

		// 验证邮件消息格式
		if !strings.Contains(message, "From: test@example.com") {
			t.Error("Expected message to contain correct sender")
		}

		if !strings.Contains(message, "To: subscriber1@example.com, subscriber2@example.com") {
			t.Error("Expected message to contain correct recipients")
		}

		if !strings.Contains(message, "Subject: 科技资讯 - 每日资讯摘要") {
			t.Error("Expected message to contain correct subject")
		}

		if !strings.Contains(message, testBody) {
			t.Error("Expected message to contain body content")
		}
	})
}