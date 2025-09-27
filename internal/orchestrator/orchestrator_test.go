package orchestrator

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gokao-daily/internal/config"
	"gokao-daily/internal/scraper"
)

// MockScraper 是Scraper接口的模拟实现
type MockScraper struct {
	ScrapeFunc   func(targets []config.ScrapeTarget) ([]scraper.Article, error)
	CallCount    int
	LastTargets  []config.ScrapeTarget
}

func (m *MockScraper) Scrape(targets []config.ScrapeTarget) ([]scraper.Article, error) {
	m.CallCount++
	m.LastTargets = targets
	if m.ScrapeFunc != nil {
		return m.ScrapeFunc(targets)
	}
	return []scraper.Article{}, nil
}

// MockStorer 是Storer接口的模拟实现
type MockStorer struct {
	SaveArticlesFunc func(domainID string, articles []scraper.Article) error
	CallCount        int
	LastDomainID     string
	LastArticles     []scraper.Article
}

func (m *MockStorer) SaveArticles(domainID string, articles []scraper.Article) error {
	m.CallCount++
	m.LastDomainID = domainID
	m.LastArticles = articles
	if m.SaveArticlesFunc != nil {
		return m.SaveArticlesFunc(domainID, articles)
	}
	return nil
}

// MockEmailSender 是EmailSender接口的模拟实现
type MockEmailSender struct {
	SendDomainEmailFunc func(domainCfg *config.DomainConfig, articles []scraper.Article) error
	CallCount           int
	LastDomainCfg       *config.DomainConfig
	LastArticles        []scraper.Article
}

func (m *MockEmailSender) SendDomainEmail(domainCfg *config.DomainConfig, articles []scraper.Article) error {
	m.CallCount++
	m.LastDomainCfg = domainCfg
	m.LastArticles = articles
	if m.SendDomainEmailFunc != nil {
		return m.SendDomainEmailFunc(domainCfg, articles)
	}
	return nil
}

func TestOrchestrator_RunDomain(t *testing.T) {
	// TC-ORC-01: 成功执行完整流程
	t.Run("TC-ORC-01: 成功执行完整流程", func(t *testing.T) {
		// 创建模拟实现
		mockScraper := &MockScraper{}
		mockStorer := &MockStorer{}
		mockEmailSender := &MockEmailSender{}

		// 配置Scraper返回有效数据
		testArticles := []scraper.Article{
			{
				Title:           "测试文章1",
				OriginalURL:     "http://example.com/article1",
				PublicationDate: time.Now(),
				MarkdownContent: "# 测试文章1内容",
				Assets:          []scraper.DownloadedAsset{},
			},
			{
				Title:           "测试文章2",
				OriginalURL:     "http://example.com/article2",
				PublicationDate: time.Now(),
				MarkdownContent: "# 测试文章2内容",
				Assets:          []scraper.DownloadedAsset{},
			},
		}

		mockScraper.ScrapeFunc = func(targets []config.ScrapeTarget) ([]scraper.Article, error) {
			return testArticles, nil
		}

		// 创建编排器
		orchestrator := NewOrchestrator(mockScraper, mockStorer, mockEmailSender)

		// 创建测试配置
		domainCfg := &config.DomainConfig{
			DomainID:     "testdomain",
			DomainName:   "测试领域",
			TemplateFile: "test.tmpl",
			ScrapeTargets: []config.ScrapeTarget{
				{
					URL:                    "http://example.com/list",
					ListItemSelector:       ".item",
					LinkSelector:           "a",
					TitleSelector:          ".title",
					DateSelector:           ".date",
					ArticleContentSelector: ".content",
				},
			},
			Subscribers: []string{"test@example.com"},
		}

		// 执行领域处理
		ctx := context.Background()
		err := orchestrator.RunDomain(ctx, domainCfg)

		// 验收标准
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		// 验证Scraper.Scrape被调用1次
		if mockScraper.CallCount != 1 {
			t.Errorf("Expected Scraper.Scrape to be called 1 time, got %d", mockScraper.CallCount)
		}

		// 验证Storer.SaveArticles被调用1次
		if mockStorer.CallCount != 1 {
			t.Errorf("Expected Storer.SaveArticles to be called 1 time, got %d", mockStorer.CallCount)
		}

		// 验证EmailSender.SendDomainEmail被调用1次
		if mockEmailSender.CallCount != 1 {
			t.Errorf("Expected EmailSender.SendDomainEmail to be called 1 time, got %d", mockEmailSender.CallCount)
		}

		// 验证传递的参数正确
		if mockStorer.LastDomainID != "testdomain" {
			t.Errorf("Expected domain ID 'testdomain', got '%s'", mockStorer.LastDomainID)
		}

		if len(mockStorer.LastArticles) != 2 {
			t.Errorf("Expected 2 articles passed to storer, got %d", len(mockStorer.LastArticles))
		}

		if mockEmailSender.LastDomainCfg != domainCfg {
			t.Error("Expected domain config to be passed to email sender")
		}

		if len(mockEmailSender.LastArticles) != 2 {
			t.Errorf("Expected 2 articles passed to email sender, got %d", len(mockEmailSender.LastArticles))
		}
	})

	// TC-ORC-02: 抓取无数据提前退出
	t.Run("TC-ORC-02: 抓取无数据提前退出", func(t *testing.T) {
		// 创建模拟实现
		mockScraper := &MockScraper{}
		mockStorer := &MockStorer{}
		mockEmailSender := &MockEmailSender{}

		// 配置Mock Scraper返回空切片
		mockScraper.ScrapeFunc = func(targets []config.ScrapeTarget) ([]scraper.Article, error) {
			return []scraper.Article{}, nil
		}

		// 创建编排器
		orchestrator := NewOrchestrator(mockScraper, mockStorer, mockEmailSender)

		// 创建测试配置
		domainCfg := &config.DomainConfig{
			DomainID:     "emptydomain",
			DomainName:   "空领域",
			TemplateFile: "test.tmpl",
			ScrapeTargets: []config.ScrapeTarget{
				{
					URL:                    "http://example.com/empty",
					ListItemSelector:       ".item",
					LinkSelector:           "a",
					TitleSelector:          ".title",
					DateSelector:           ".date",
					ArticleContentSelector: ".content",
				},
			},
			Subscribers: []string{"test@example.com"},
		}

		// 执行领域处理
		ctx := context.Background()
		err := orchestrator.RunDomain(ctx, domainCfg)

		// 验收标准
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		// 验证Scraper.Scrape被调用1次
		if mockScraper.CallCount != 1 {
			t.Errorf("Expected Scraper.Scrape to be called 1 time, got %d", mockScraper.CallCount)
		}

		// 验证Storer.SaveArticles不被调用
		if mockStorer.CallCount != 0 {
			t.Errorf("Expected Storer.SaveArticles to not be called, got %d calls", mockStorer.CallCount)
		}

		// 验证EmailSender.SendDomainEmail不被调用
		if mockEmailSender.CallCount != 0 {
			t.Errorf("Expected EmailSender.SendDomainEmail to not be called, got %d calls", mockEmailSender.CallCount)
		}
	})

	// 测试Scraper错误处理
	t.Run("Scraper error handling", func(t *testing.T) {
		mockScraper := &MockScraper{}
		mockStorer := &MockStorer{}
		mockEmailSender := &MockEmailSender{}

		// 配置Scraper返回错误
		mockScraper.ScrapeFunc = func(targets []config.ScrapeTarget) ([]scraper.Article, error) {
			return nil, fmt.Errorf("抓取失败")
		}

		orchestrator := NewOrchestrator(mockScraper, mockStorer, mockEmailSender)

		domainCfg := &config.DomainConfig{
			DomainID:      "errordomain",
			DomainName:    "错误领域",
			ScrapeTargets: []config.ScrapeTarget{{}},
			Subscribers:   []string{"test@example.com"},
		}

		ctx := context.Background()
		err := orchestrator.RunDomain(ctx, domainCfg)

		// 应该返回错误
		if err == nil {
			t.Error("Expected error from scraper, got nil")
		}

		// 后续步骤不应该被调用
		if mockStorer.CallCount != 0 {
			t.Error("Expected storer not to be called after scraper error")
		}

		if mockEmailSender.CallCount != 0 {
			t.Error("Expected email sender not to be called after scraper error")
		}
	})

	// 测试Storer错误处理
	t.Run("Storer error handling", func(t *testing.T) {
		mockScraper := &MockScraper{}
		mockStorer := &MockStorer{}
		mockEmailSender := &MockEmailSender{}

		// 配置Scraper返回有效数据
		mockScraper.ScrapeFunc = func(targets []config.ScrapeTarget) ([]scraper.Article, error) {
			return []scraper.Article{
				{
					Title:           "测试文章",
					OriginalURL:     "http://example.com/article",
					PublicationDate: time.Now(),
					MarkdownContent: "# 测试内容",
				},
			}, nil
		}

		// 配置Storer返回错误
		mockStorer.SaveArticlesFunc = func(domainID string, articles []scraper.Article) error {
			return fmt.Errorf("存储失败")
		}

		orchestrator := NewOrchestrator(mockScraper, mockStorer, mockEmailSender)

		domainCfg := &config.DomainConfig{
			DomainID:      "storererrordomain",
			DomainName:    "存储错误领域",
			ScrapeTargets: []config.ScrapeTarget{{}},
			Subscribers:   []string{"test@example.com"},
		}

		ctx := context.Background()
		err := orchestrator.RunDomain(ctx, domainCfg)

		// 应该返回错误
		if err == nil {
			t.Error("Expected error from storer, got nil")
		}

		// Scraper应该被调用
		if mockScraper.CallCount != 1 {
			t.Error("Expected scraper to be called")
		}

		// Storer应该被调用
		if mockStorer.CallCount != 1 {
			t.Error("Expected storer to be called")
		}

		// EmailSender不应该被调用
		if mockEmailSender.CallCount != 0 {
			t.Error("Expected email sender not to be called after storer error")
		}
	})

	// 测试EmailSender错误处理
	t.Run("EmailSender error handling", func(t *testing.T) {
		mockScraper := &MockScraper{}
		mockStorer := &MockStorer{}
		mockEmailSender := &MockEmailSender{}

		// 配置前两个组件正常工作
		mockScraper.ScrapeFunc = func(targets []config.ScrapeTarget) ([]scraper.Article, error) {
			return []scraper.Article{
				{
					Title:           "测试文章",
					OriginalURL:     "http://example.com/article",
					PublicationDate: time.Now(),
					MarkdownContent: "# 测试内容",
				},
			}, nil
		}

		// 配置EmailSender返回错误
		mockEmailSender.SendDomainEmailFunc = func(domainCfg *config.DomainConfig, articles []scraper.Article) error {
			return fmt.Errorf("邮件发送失败")
		}

		orchestrator := NewOrchestrator(mockScraper, mockStorer, mockEmailSender)

		domainCfg := &config.DomainConfig{
			DomainID:      "emailerrordomain",
			DomainName:    "邮件错误领域",
			ScrapeTargets: []config.ScrapeTarget{{}},
			Subscribers:   []string{"test@example.com"},
		}

		ctx := context.Background()
		err := orchestrator.RunDomain(ctx, domainCfg)

		// 应该返回错误
		if err == nil {
			t.Error("Expected error from email sender, got nil")
		}

		// 前面的步骤都应该被调用
		if mockScraper.CallCount != 1 {
			t.Error("Expected scraper to be called")
		}

		if mockStorer.CallCount != 1 {
			t.Error("Expected storer to be called")
		}

		if mockEmailSender.CallCount != 1 {
			t.Error("Expected email sender to be called")
		}
	})
}

func TestNewOrchestrator(t *testing.T) {
	mockScraper := &MockScraper{}
	mockStorer := &MockStorer{}
	mockEmailSender := &MockEmailSender{}

	orchestrator := NewOrchestrator(mockScraper, mockStorer, mockEmailSender)

	if orchestrator == nil {
		t.Fatal("Expected orchestrator to be created, got nil")
	}

	if orchestrator.Scraper != mockScraper {
		t.Error("Expected scraper to be set correctly")
	}

	if orchestrator.Storer != mockStorer {
		t.Error("Expected storer to be set correctly")
	}

	if orchestrator.EmailSender != mockEmailSender {
		t.Error("Expected email sender to be set correctly")
	}
}