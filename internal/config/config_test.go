package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadGlobalConfig(t *testing.T) {
	// 创建临时配置文件
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "config.yaml")

	// 测试用例1: 有效配置
	validConfig := `smtp_host: smtp.gmail.com
smtp_port: 587
smtp_user: test@gmail.com
smtp_password: testpassword`

	err := os.WriteFile(configFile, []byte(validConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config file: %v", err)
	}

	config, err := LoadGlobalConfig(configFile)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if config.SMTPHost != "smtp.gmail.com" {
		t.Errorf("Expected SMTPHost 'smtp.gmail.com', got '%s'", config.SMTPHost)
	}
	if config.SMTPPort != 587 {
		t.Errorf("Expected SMTPPort 587, got %d", config.SMTPPort)
	}
	if config.SMTPUser != "test@gmail.com" {
		t.Errorf("Expected SMTPUser 'test@gmail.com', got '%s'", config.SMTPUser)
	}
	if config.SMTPPassword != "testpassword" {
		t.Errorf("Expected SMTPPassword 'testpassword', got '%s'", config.SMTPPassword)
	}

	// 测试用例2: 文件不存在
	_, err = LoadGlobalConfig(filepath.Join(tempDir, "nonexistent.yaml"))
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}

	// 测试用例3: 无效YAML
	invalidYamlFile := filepath.Join(tempDir, "invalid.yaml")
	err = os.WriteFile(invalidYamlFile, []byte("invalid: yaml: content: ["), 0644)
	if err != nil {
		t.Fatalf("Failed to write invalid yaml file: %v", err)
	}

	_, err = LoadGlobalConfig(invalidYamlFile)
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}

	// 测试用例4: 缺少必填字段
	incompleteConfig := `smtp_host: smtp.gmail.com
smtp_port: 587`

	incompleteFile := filepath.Join(tempDir, "incomplete.yaml")
	err = os.WriteFile(incompleteFile, []byte(incompleteConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write incomplete config file: %v", err)
	}

	_, err = LoadGlobalConfig(incompleteFile)
	if err == nil {
		t.Error("Expected validation error for incomplete config, got nil")
	}
}

func TestGlobalConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  GlobalConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: GlobalConfig{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     587,
				SMTPUser:     "test@gmail.com",
				SMTPPassword: "password",
			},
			wantErr: false,
		},
		{
			name: "missing smtp_host",
			config: GlobalConfig{
				SMTPPort:     587,
				SMTPUser:     "test@gmail.com",
				SMTPPassword: "password",
			},
			wantErr: true,
			errMsg:  "smtp_host is required",
		},
		{
			name: "invalid smtp_port",
			config: GlobalConfig{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     0,
				SMTPUser:     "test@gmail.com",
				SMTPPassword: "password",
			},
			wantErr: true,
			errMsg:  "smtp_port must be greater than 0",
		},
		{
			name: "missing smtp_user",
			config: GlobalConfig{
				SMTPHost:     "smtp.gmail.com",
				SMTPPort:     587,
				SMTPPassword: "password",
			},
			wantErr: true,
			errMsg:  "smtp_user is required",
		},
		{
			name: "missing smtp_password",
			config: GlobalConfig{
				SMTPHost: "smtp.gmail.com",
				SMTPPort: 587,
				SMTPUser: "test@gmail.com",
			},
			wantErr: true,
			errMsg:  "smtp_password is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				} else if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestDiscoverAndLoadDomains(t *testing.T) {
	tempDir := t.TempDir()

	// TC-CFG-01: 成功加载多领域
	t.Run("TC-CFG-01: 成功加载多领域", func(t *testing.T) {
		domainsDir := filepath.Join(tempDir, "domains1")
		err := os.MkdirAll(domainsDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create domains directory: %v", err)
		}

		// 创建gongkao.yaml
		gongkaoConfig := `domain_name: "公考资讯"
template_file: "gongkao_daily.tmpl"
scrape_targets:
  - url: "http://example.com/gongkao"
    list_item_selector: ".news-item"
    link_selector: "a"
    title_selector: ".title"
    date_selector: ".date"
    article_content_selector: ".content"
subscribers:
  - "test1@example.com"
  - "test2@example.com"`

		err = os.WriteFile(filepath.Join(domainsDir, "gongkao.yaml"), []byte(gongkaoConfig), 0644)
		if err != nil {
			t.Fatalf("Failed to write gongkao.yaml: %v", err)
		}

		// 创建tech.yaml
		techConfig := `domain_name: "科技新闻"
template_file: "tech_weekly.tmpl"
scrape_targets:
  - url: "http://example.com/tech"
    list_item_selector: ".article"
    link_selector: "h2 a"
    title_selector: "h2"
    date_selector: ".publish-date"
    article_content_selector: ".article-body"
subscribers:
  - "tech@example.com"`

		err = os.WriteFile(filepath.Join(domainsDir, "tech.yaml"), []byte(techConfig), 0644)
		if err != nil {
			t.Fatalf("Failed to write tech.yaml: %v", err)
		}

		configs, errors := DiscoverAndLoadDomains(domainsDir)

		// 验收标准
		if len(errors) != 0 {
			t.Errorf("Expected no errors, got %d errors: %v", len(errors), errors)
		}

		if len(configs) != 2 {
			t.Errorf("Expected 2 configs, got %d", len(configs))
		}

		// 检查DomainID是否正确设置
		foundGongkao := false
		foundTech := false
		for _, config := range configs {
			if config.DomainID == "gongkao" {
				foundGongkao = true
				if config.DomainName != "公考资讯" {
					t.Errorf("Expected DomainName '公考资讯' for gongkao, got '%s'", config.DomainName)
				}
			} else if config.DomainID == "tech" {
				foundTech = true
				if config.DomainName != "科技新闻" {
					t.Errorf("Expected DomainName '科技新闻' for tech, got '%s'", config.DomainName)
				}
			}
		}

		if !foundGongkao {
			t.Error("Expected to find gongkao config")
		}
		if !foundTech {
			t.Error("Expected to find tech config")
		}
	})

	// TC-CFG-02: 部分失败容错
	t.Run("TC-CFG-02: 部分失败容错", func(t *testing.T) {
		domainsDir := filepath.Join(tempDir, "domains2")
		err := os.MkdirAll(domainsDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create domains directory: %v", err)
		}

		// 创建有效的gongkao.yaml
		gongkaoConfig := `domain_name: "公考资讯"
template_file: "gongkao_daily.tmpl"
scrape_targets:
  - url: "http://example.com/gongkao"
    list_item_selector: ".news-item"
    link_selector: "a"
    title_selector: ".title"
    date_selector: ".date"
    article_content_selector: ".content"
subscribers:
  - "test1@example.com"`

		err = os.WriteFile(filepath.Join(domainsDir, "gongkao.yaml"), []byte(gongkaoConfig), 0644)
		if err != nil {
			t.Fatalf("Failed to write gongkao.yaml: %v", err)
		}

		// 创建语法错误的bad.yaml
		badConfig := `domain_name: "测试"
template_file: [invalid yaml syntax`

		err = os.WriteFile(filepath.Join(domainsDir, "bad.yaml"), []byte(badConfig), 0644)
		if err != nil {
			t.Fatalf("Failed to write bad.yaml: %v", err)
		}

		configs, errors := DiscoverAndLoadDomains(domainsDir)

		// 验收标准
		if len(configs) != 1 {
			t.Errorf("Expected 1 config (only gongkao), got %d", len(configs))
		}

		if len(errors) != 1 {
			t.Errorf("Expected 1 error, got %d errors: %v", len(errors), errors)
		}

		if len(errors) > 0 {
			errorMsg := errors[0].Error()
			if !strings.Contains(errorMsg, "bad.yaml") {
				t.Errorf("Expected error message to contain 'bad.yaml', got '%s'", errorMsg)
			}
		}

		if len(configs) > 0 && configs[0].DomainID != "gongkao" {
			t.Errorf("Expected remaining config to be 'gongkao', got '%s'", configs[0].DomainID)
		}
	})

	// TC-CFG-03: 领域配置校验失败
	t.Run("TC-CFG-03: 领域配置校验失败", func(t *testing.T) {
		domainsDir := filepath.Join(tempDir, "domains3")
		err := os.MkdirAll(domainsDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create domains directory: %v", err)
		}

		// 创建缺少subscribers字段的gongkao.yaml
		gongkaoConfig := `domain_name: "公考资讯"
template_file: "gongkao_daily.tmpl"
scrape_targets:
  - url: "http://example.com/gongkao"
    list_item_selector: ".news-item"
    link_selector: "a"
    title_selector: ".title"
    date_selector: ".date"
    article_content_selector: ".content"`

		err = os.WriteFile(filepath.Join(domainsDir, "gongkao.yaml"), []byte(gongkaoConfig), 0644)
		if err != nil {
			t.Fatalf("Failed to write gongkao.yaml: %v", err)
		}

		configs, errors := DiscoverAndLoadDomains(domainsDir)

		// 验收标准
		if len(configs) != 0 {
			t.Errorf("Expected 0 configs, got %d", len(configs))
		}

		if len(errors) != 1 {
			t.Errorf("Expected 1 error, got %d errors: %v", len(errors), errors)
		}

		if len(errors) > 0 {
			errorMsg := errors[0].Error()
			if !strings.Contains(errorMsg, "validation failed") {
				t.Errorf("Expected error message to contain 'validation failed', got '%s'", errorMsg)
			}
		}
	})
}

func TestDomainConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  DomainConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: DomainConfig{
				DomainName:   "测试领域",
				TemplateFile: "test.tmpl",
				ScrapeTargets: []ScrapeTarget{
					{
						URL:                    "http://example.com",
						ListItemSelector:       ".item",
						LinkSelector:           "a",
						TitleSelector:          ".title",
						DateSelector:           ".date",
						ArticleContentSelector: ".content",
					},
				},
				Subscribers: []string{"test@example.com"},
			},
			wantErr: false,
		},
		{
			name: "missing domain_name",
			config: DomainConfig{
				TemplateFile: "test.tmpl",
				ScrapeTargets: []ScrapeTarget{
					{
						URL:                    "http://example.com",
						ListItemSelector:       ".item",
						LinkSelector:           "a",
						TitleSelector:          ".title",
						DateSelector:           ".date",
						ArticleContentSelector: ".content",
					},
				},
				Subscribers: []string{"test@example.com"},
			},
			wantErr: true,
			errMsg:  "domain_name is required",
		},
		{
			name: "missing template_file",
			config: DomainConfig{
				DomainName: "测试领域",
				ScrapeTargets: []ScrapeTarget{
					{
						URL:                    "http://example.com",
						ListItemSelector:       ".item",
						LinkSelector:           "a",
						TitleSelector:          ".title",
						DateSelector:           ".date",
						ArticleContentSelector: ".content",
					},
				},
				Subscribers: []string{"test@example.com"},
			},
			wantErr: true,
			errMsg:  "template_file is required",
		},
		{
			name: "empty scrape_targets",
			config: DomainConfig{
				DomainName:    "测试领域",
				TemplateFile:  "test.tmpl",
				ScrapeTargets: []ScrapeTarget{},
				Subscribers:   []string{"test@example.com"},
			},
			wantErr: true,
			errMsg:  "scrape_targets cannot be empty",
		},
		{
			name: "empty subscribers",
			config: DomainConfig{
				DomainName:   "测试领域",
				TemplateFile: "test.tmpl",
				ScrapeTargets: []ScrapeTarget{
					{
						URL:                    "http://example.com",
						ListItemSelector:       ".item",
						LinkSelector:           "a",
						TitleSelector:          ".title",
						DateSelector:           ".date",
						ArticleContentSelector: ".content",
					},
				},
				Subscribers: []string{},
			},
			wantErr: true,
			errMsg:  "subscribers cannot be empty",
		},
		{
			name: "invalid scrape target - missing url",
			config: DomainConfig{
				DomainName:   "测试领域",
				TemplateFile: "test.tmpl",
				ScrapeTargets: []ScrapeTarget{
					{
						ListItemSelector:       ".item",
						LinkSelector:           "a",
						TitleSelector:          ".title",
						DateSelector:           ".date",
						ArticleContentSelector: ".content",
					},
				},
				Subscribers: []string{"test@example.com"},
			},
			wantErr: true,
			errMsg:  "scrape_targets[0].url is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				} else if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}