package emailer

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"path/filepath"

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