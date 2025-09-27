package stats

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// PerformanceStats 系统性能统计
type PerformanceStats struct {
	StartTime         time.Time            `json:"start_time"`
	EndTime           time.Time            `json:"end_time"`
	Duration          time.Duration        `json:"duration"`
	DomainsProcessed  int                  `json:"domains_processed"`
	ArticlesScraped   int                  `json:"articles_scraped"`
	EmailsGenerated   int                  `json:"emails_generated"`
	ErrorCount        int                  `json:"error_count"`
	DomainStats       map[string]*DomainStat `json:"domain_stats"`
	mutex             sync.RWMutex
}

// DomainStat 单个域名统计
type DomainStat struct {
	Name            string        `json:"name"`
	URL             string        `json:"url"`
	ArticlesFound   int           `json:"articles_found"`
	ProcessingTime  time.Duration `json:"processing_time"`
	Success         bool          `json:"success"`
	ErrorMessage    string        `json:"error_message,omitempty"`
}

// NewPerformanceStats 创建新的性能统计实例
func NewPerformanceStats() *PerformanceStats {
	return &PerformanceStats{
		StartTime:   time.Now(),
		DomainStats: make(map[string]*DomainStat),
	}
}

// StartDomain 开始处理某个域名
func (p *PerformanceStats) StartDomain(name, url string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.DomainStats[name] = &DomainStat{
		Name: name,
		URL:  url,
	}
}

// FinishDomain 完成某个域名的处理
func (p *PerformanceStats) FinishDomain(name string, articlesFound int, processingTime time.Duration, err error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if stat, exists := p.DomainStats[name]; exists {
		stat.ArticlesFound = articlesFound
		stat.ProcessingTime = processingTime
		stat.Success = err == nil
		if err != nil {
			stat.ErrorMessage = err.Error()
			p.ErrorCount++
		}
		p.DomainsProcessed++
		p.ArticlesScraped += articlesFound
	}
}

// AddEmail 增加邮件计数
func (p *PerformanceStats) AddEmail() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.EmailsGenerated++
}

// Finish 完成统计
func (p *PerformanceStats) Finish() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.EndTime = time.Now()
	p.Duration = p.EndTime.Sub(p.StartTime)
}

// ToJSON 转换为JSON格式
func (p *PerformanceStats) ToJSON() ([]byte, error) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return json.MarshalIndent(p, "", "  ")
}

// GetSummary 获取统计摘要
func (p *PerformanceStats) GetSummary() string {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	successRate := float64(p.DomainsProcessed-p.ErrorCount) / float64(p.DomainsProcessed) * 100
	if p.DomainsProcessed == 0 {
		successRate = 0
	}

	return fmt.Sprintf(`
系统运行统计摘要:
==================
运行时间: %v
处理域名: %d 个
抓取文章: %d 篇
生成邮件: %d 封
错误数量: %d 个
成功率: %.1f%%
平均每个域名处理时间: %v
`,
		p.Duration.Round(time.Millisecond),
		p.DomainsProcessed,
		p.ArticlesScraped,
		p.EmailsGenerated,
		p.ErrorCount,
		successRate,
		p.getAverageProcessingTime(),
	)
}

// getAverageProcessingTime 计算平均处理时间
func (p *PerformanceStats) getAverageProcessingTime() time.Duration {
	if p.DomainsProcessed == 0 {
		return 0
	}

	var total time.Duration
	for _, stat := range p.DomainStats {
		total += stat.ProcessingTime
	}

	return total / time.Duration(p.DomainsProcessed)
}