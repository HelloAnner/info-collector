package orchestrator

import (
	"context"
	"fmt"
	"log"
	"time"

	"gokao-daily/internal/config"
	"gokao-daily/internal/scraper"
	"gokao-daily/internal/storage"
	"gokao-daily/internal/emailer"
	"gokao-daily/internal/stats"
)

// Orchestrator 负责编排一个领域的完整处理流程。
type Orchestrator struct {
	Scraper     scraper.Scraper
	Storer      storage.Storer
	EmailSender emailer.EmailSender
}

// NewOrchestrator 创建一个新的编排器实例 (依赖注入)。
func NewOrchestrator(s scraper.Scraper, st storage.Storer, es emailer.EmailSender) *Orchestrator {
	return &Orchestrator{
		Scraper:     s,
		Storer:      st,
		EmailSender: es,
	}
}

// RunDomain 执行单个领域的完整工作流。
func (o *Orchestrator) RunDomain(ctx context.Context, domainCfg *config.DomainConfig) error {
	return o.RunDomainWithStats(ctx, domainCfg, nil)
}

// RunDomainWithStats 执行单个领域的完整工作流并记录统计信息。
func (o *Orchestrator) RunDomainWithStats(ctx context.Context, domainCfg *config.DomainConfig, perfStats *stats.PerformanceStats) error {
	startTime := time.Now()

	log.Printf("开始处理领域: %s (%s)", domainCfg.DomainName, domainCfg.DomainID)

	// 记录开始处理
	if perfStats != nil {
		perfStats.StartDomain(domainCfg.DomainID, domainCfg.ScrapeTargets[0].URL)
	}

	// 第一步：抓取文章
	log.Printf("正在抓取领域 %s 的文章...", domainCfg.DomainID)
	articles, err := o.Scraper.Scrape(domainCfg.ScrapeTargets)
	if err != nil {
		// 记录错误
		if perfStats != nil {
			perfStats.FinishDomain(domainCfg.DomainID, 0, time.Since(startTime), err)
		}
		return fmt.Errorf("抓取文章失败: %w", err)
	}

	// 检查点：如果没有抓取到文章，提前正常返回
	if len(articles) == 0 {
		log.Printf("领域 %s 今日无新文章，跳过后续步骤", domainCfg.DomainID)
		// 记录成功完成，但无文章
		if perfStats != nil {
			perfStats.FinishDomain(domainCfg.DomainID, 0, time.Since(startTime), nil)
		}
		return nil
	}

	log.Printf("领域 %s 抓取到 %d 篇文章", domainCfg.DomainID, len(articles))

	// 第二步：存储文章
	log.Printf("正在保存领域 %s 的文章...", domainCfg.DomainID)
	if err := o.Storer.SaveArticles(domainCfg.DomainID, articles); err != nil {
		// 记录错误
		if perfStats != nil {
			perfStats.FinishDomain(domainCfg.DomainID, len(articles), time.Since(startTime), err)
		}
		return fmt.Errorf("保存文章失败: %w", err)
	}

	log.Printf("领域 %s 的文章已成功保存", domainCfg.DomainID)

	// 第三步：发送邮件
	log.Printf("正在发送领域 %s 的邮件通知...", domainCfg.DomainID)
	if err := o.EmailSender.SendDomainEmail(domainCfg, articles); err != nil {
		// 记录错误
		if perfStats != nil {
			perfStats.FinishDomain(domainCfg.DomainID, len(articles), time.Since(startTime), err)
		}
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	// 记录邮件生成
	if perfStats != nil {
		perfStats.AddEmail()
	}

	log.Printf("领域 %s 的邮件通知已成功发送给 %d 位订阅者", domainCfg.DomainID, len(domainCfg.Subscribers))
	log.Printf("领域 %s 处理完成", domainCfg.DomainID)

	// 记录成功完成
	if perfStats != nil {
		perfStats.FinishDomain(domainCfg.DomainID, len(articles), time.Since(startTime), nil)
	}

	return nil
}