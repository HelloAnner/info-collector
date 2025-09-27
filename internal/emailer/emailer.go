package emailer

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"os"
	"path/filepath"
	"time"

	"gokao-daily/internal/config"
	"gokao-daily/internal/scraper"
)

// EmailSender 是邮件发送器的抽象接口。
type EmailSender interface {
	SendDomainEmail(domainCfg *config.DomainConfig, articles []scraper.Article) error
}

// SMTPEmailer 基于SMTP的邮件发送器实现。
type SMTPEmailer struct {
	globalCfg    *config.GlobalConfig
	templatePath string
}

// NewSMTPEmailer 创建一个基于SMTP的邮件发送器实例。
func NewSMTPEmailer(globalCfg *config.GlobalConfig, templatePath string) EmailSender {
	return &SMTPEmailer{
		globalCfg:    globalCfg,
		templatePath: templatePath,
	}
}

// SendDomainEmail 发送领域邮件。
func (s *SMTPEmailer) SendDomainEmail(domainCfg *config.DomainConfig, articles []scraper.Article) error {
	// 加载并解析模板
	templateFile := filepath.Join(s.templatePath, domainCfg.TemplateFile)
	tmpl, err := template.ParseFiles(templateFile)
	if err != nil {
		return fmt.Errorf("解析模板文件失败 %s: %w", templateFile, err)
	}

	// 准备模板数据
	templateData := struct {
		DomainName string
		Articles   []scraper.Article
	}{
		DomainName: domainCfg.DomainName,
		Articles:   articles,
	}

	// 渲染模板
	var emailBody bytes.Buffer
	if err := tmpl.Execute(&emailBody, templateData); err != nil {
		return fmt.Errorf("渲染邮件模板失败: %w", err)
	}

	// 构建邮件消息
	subject := fmt.Sprintf("%s - 每日资讯摘要", domainCfg.DomainName)
	message := s.buildEmailMessage(s.globalCfg.SMTPUser, domainCfg.Subscribers, subject, emailBody.String())

	// 发送邮件
	if err := s.sendEmail(message, domainCfg.Subscribers); err != nil {
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	return nil
}

// buildEmailMessage 构建邮件消息。
func (s *SMTPEmailer) buildEmailMessage(from string, to []string, subject, body string) string {
	var message bytes.Buffer

	// 添加邮件头
	message.WriteString(fmt.Sprintf("From: %s\r\n", from))
	message.WriteString(fmt.Sprintf("To: %s\r\n", s.joinRecipients(to)))
	message.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	message.WriteString("MIME-Version: 1.0\r\n")
	message.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	message.WriteString("\r\n")

	// 添加邮件正文
	message.WriteString(body)

	return message.String()
}

// joinRecipients 将收件人列表连接为字符串。
func (s *SMTPEmailer) joinRecipients(recipients []string) string {
	if len(recipients) == 0 {
		return ""
	}

	result := recipients[0]
	for i := 1; i < len(recipients); i++ {
		result += ", " + recipients[i]
	}
	return result
}

// sendEmail 发送邮件。
func (s *SMTPEmailer) sendEmail(message string, recipients []string) error {
	// 创建SMTP认证
	auth := smtp.PlainAuth("", s.globalCfg.SMTPUser, s.globalCfg.SMTPPassword, s.globalCfg.SMTPHost)

	// 构建服务器地址
	addr := fmt.Sprintf("%s:%d", s.globalCfg.SMTPHost, s.globalCfg.SMTPPort)

	// 发送邮件
	err := smtp.SendMail(addr, auth, s.globalCfg.SMTPUser, recipients, []byte(message))
	if err != nil {
		return fmt.Errorf("SMTP发送失败: %w", err)
	}

	return nil
}

// TestEmailer 测试模式的邮件发送器，将邮件内容保存到文件而不实际发送
type TestEmailer struct {
	templatePath string
	outputDir    string
}

// NewTestEmailer 创建一个测试模式的邮件发送器实例
func NewTestEmailer(templatePath, outputDir string) EmailSender {
	return &TestEmailer{
		templatePath: templatePath,
		outputDir:    outputDir,
	}
}

// SendDomainEmail 生成邮件内容并保存到文件
func (t *TestEmailer) SendDomainEmail(domainCfg *config.DomainConfig, articles []scraper.Article) error {
	// 加载并解析模板
	templateFile := filepath.Join(t.templatePath, domainCfg.TemplateFile)
	tmpl, err := template.ParseFiles(templateFile)
	if err != nil {
		return fmt.Errorf("解析模板文件失败 %s: %w", templateFile, err)
	}

	// 准备模板数据
	templateData := struct {
		DomainName string
		Articles   []scraper.Article
	}{
		DomainName: domainCfg.DomainName,
		Articles:   articles,
	}

	// 渲染模板
	var emailBody bytes.Buffer
	if err := tmpl.Execute(&emailBody, templateData); err != nil {
		return fmt.Errorf("渲染邮件模板失败: %w", err)
	}

	// 创建输出目录
	if err := os.MkdirAll(t.outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 生成文件名
	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("%s_%s.html", domainCfg.DomainID, timestamp)
	outputPath := filepath.Join(t.outputDir, filename)

	// 保存邮件内容到文件
	if err := os.WriteFile(outputPath, emailBody.Bytes(), 0644); err != nil {
		return fmt.Errorf("保存邮件文件失败: %w", err)
	}

	// 同时保存一个包含完整邮件信息的版本
	subject := fmt.Sprintf("%s - 每日资讯摘要", domainCfg.DomainName)
	fullEmailContent := fmt.Sprintf(`Subject: %s
To: %s
Generated: %s
Articles Count: %d

%s`, subject,
		joinRecipientsStatic(domainCfg.Subscribers),
		time.Now().Format("2006-01-02 15:04:05"),
		len(articles),
		emailBody.String())

	fullFilename := fmt.Sprintf("%s_%s_full.txt", domainCfg.DomainID, timestamp)
	fullOutputPath := filepath.Join(t.outputDir, fullFilename)

	if err := os.WriteFile(fullOutputPath, []byte(fullEmailContent), 0644); err != nil {
		return fmt.Errorf("保存完整邮件文件失败: %w", err)
	}

	fmt.Printf("📧 邮件内容已保存: %s\n", outputPath)
	fmt.Printf("📄 完整邮件信息已保存: %s\n", fullOutputPath)

	return nil
}

// joinRecipientsStatic 静态方法版本的joinRecipients
func joinRecipientsStatic(recipients []string) string {
	if len(recipients) == 0 {
		return ""
	}

	result := recipients[0]
	for i := 1; i < len(recipients); i++ {
		result += ", " + recipients[i]
	}
	return result
}