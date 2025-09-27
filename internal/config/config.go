package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// GlobalConfig 定义了全局共享的配置。
type GlobalConfig struct {
	SMTPHost     string `yaml:"smtp_host"`
	SMTPPort     int    `yaml:"smtp_port"`
	SMTPUser     string `yaml:"smtp_user"`
	SMTPPassword string `yaml:"smtp_password"`
}

// Validate 校验GlobalConfig的必填字段。
func (gc *GlobalConfig) Validate() error {
	if gc.SMTPHost == "" {
		return fmt.Errorf("smtp_host is required")
	}
	if gc.SMTPPort <= 0 {
		return fmt.Errorf("smtp_port must be greater than 0")
	}
	if gc.SMTPUser == "" {
		return fmt.Errorf("smtp_user is required")
	}
	if gc.SMTPPassword == "" {
		return fmt.Errorf("smtp_password is required")
	}
	return nil
}

// ScrapeTarget 定义了抓取目标，包含列表页和详情页的选择器。
type ScrapeTarget struct {
	URL                    string `yaml:"url"`                      // 列表页URL
	ListItemSelector       string `yaml:"list_item_selector"`       // 列表页中包含文章条目的选择器
	LinkSelector           string `yaml:"link_selector"`            // 在ListItem中提取文章链接的选择器
	TitleSelector          string `yaml:"title_selector"`           // 在ListItem中提取标题的选择器
	DateSelector           string `yaml:"date_selector"`            // 在ListItem中提取日期的选择器
	ArticleContentSelector string `yaml:"article_content_selector"` // 文章详情页中正文内容的主体选择器
}

// DomainConfig 定义了一个独立的任务领域。
type DomainConfig struct {
	DomainName    string         `yaml:"domain_name"`
	TemplateFile  string         `yaml:"template_file"`
	ScrapeTargets []ScrapeTarget `yaml:"scrape_targets"`
	Subscribers   []string       `yaml:"subscribers"`
	DomainID      string         `yaml:"-"` // 从文件名动态填充
}

// Validate 校验DomainConfig的必填字段。
func (dc *DomainConfig) Validate() error {
	if dc.DomainName == "" {
		return fmt.Errorf("domain_name is required")
	}
	if dc.TemplateFile == "" {
		return fmt.Errorf("template_file is required")
	}
	if len(dc.ScrapeTargets) == 0 {
		return fmt.Errorf("scrape_targets cannot be empty")
	}
	if len(dc.Subscribers) == 0 {
		return fmt.Errorf("subscribers cannot be empty")
	}

	// 验证每个ScrapeTarget
	for i, target := range dc.ScrapeTargets {
		if target.URL == "" {
			return fmt.Errorf("scrape_targets[%d].url is required", i)
		}
		if target.ListItemSelector == "" {
			return fmt.Errorf("scrape_targets[%d].list_item_selector is required", i)
		}
		if target.LinkSelector == "" {
			return fmt.Errorf("scrape_targets[%d].link_selector is required", i)
		}
		if target.TitleSelector == "" {
			return fmt.Errorf("scrape_targets[%d].title_selector is required", i)
		}
		if target.DateSelector == "" {
			return fmt.Errorf("scrape_targets[%d].date_selector is required", i)
		}
		if target.ArticleContentSelector == "" {
			return fmt.Errorf("scrape_targets[%d].article_content_selector is required", i)
		}
	}

	return nil
}

// LoadGlobalConfig 从指定路径加载全局配置。
func LoadGlobalConfig(path string) (*GlobalConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read global config file %s: %w", path, err)
	}

	var config GlobalConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse global config file %s: %w", path, err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("global config validation failed: %w", err)
	}

	return &config, nil
}

// DiscoverAndLoadDomains 并发地扫描目录，加载所有领域配置。
func DiscoverAndLoadDomains(dirPath string) ([]*DomainConfig, []error) {
	var wg sync.WaitGroup
	resultCh := make(chan *DomainConfig, 100)
	errorCh := make(chan error, 100)

	err := filepath.WalkDir(dirPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // 忽略目录访问错误，继续处理其他文件
		}

		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".yaml") {
			return nil
		}

		wg.Add(1)
		go func(filePath, fileName string) {
			defer wg.Done()

			// 从文件名提取DomainID
			domainID := strings.TrimSuffix(fileName, ".yaml")

			// 读取并解析文件
			data, err := os.ReadFile(filePath)
			if err != nil {
				errorCh <- fmt.Errorf("failed to read domain config file %s: %w", filePath, err)
				return
			}

			var config DomainConfig
			if err := yaml.Unmarshal(data, &config); err != nil {
				errorCh <- fmt.Errorf("failed to parse domain config file %s: %w", filePath, err)
				return
			}

			// 设置DomainID
			config.DomainID = domainID

			// 验证配置
			if err := config.Validate(); err != nil {
				errorCh <- fmt.Errorf("domain config validation failed for %s: %w", filePath, err)
				return
			}

			resultCh <- &config
		}(path, d.Name())

		return nil
	})

	// 启动一个goroutine等待所有工作完成
	go func() {
		wg.Wait()
		close(resultCh)
		close(errorCh)
	}()

	// 如果WalkDir本身失败，直接返回错误
	if err != nil {
		return nil, []error{fmt.Errorf("failed to walk directory %s: %w", dirPath, err)}
	}

	// 收集结果
	var configs []*DomainConfig
	var errors []error

	// 从channels中收集所有结果
	for resultCh != nil || errorCh != nil {
		select {
		case config, ok := <-resultCh:
			if !ok {
				resultCh = nil
			} else {
				configs = append(configs, config)
			}
		case err, ok := <-errorCh:
			if !ok {
				errorCh = nil
			} else {
				errors = append(errors, err)
			}
		}
	}

	return configs, errors
}