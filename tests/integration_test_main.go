package main

import (
	"context"
	"log"
	"sync"

	"gokao-daily/internal/config"
	"gokao-daily/internal/scraper"
	"gokao-daily/internal/storage"
	"gokao-daily/internal/emailer"
	"gokao-daily/internal/orchestrator"
)

const (
	globalConfigPath = "configs/test-config.yaml"
	domainsConfigDir = "configs/domains"
	dataBasePath     = "test_data"
	templatesPath    = "templates"
	emailOutputDir   = "test_emails"
)

func main() {
	log.Println("=== 多领域信息聚合服务 - 集成测试模式 ===")

	// 1. 加载全局配置
	log.Println("正在加载全局配置...")
	_, err := config.LoadGlobalConfig(globalConfigPath)
	if err != nil {
		log.Fatalf("加载全局配置失败: %v", err)
	}
	log.Println("全局配置加载成功")

	// 2. 发现并加载领域配置
	log.Println("正在扫描并加载领域配置...")
	domainCfgs, errors := config.DiscoverAndLoadDomains(domainsConfigDir)

	// 记录配置加载错误，但不中断主流程
	if len(errors) > 0 {
		log.Printf("配置加载过程中发现 %d 个错误:", len(errors))
		for _, err := range errors {
			log.Printf("  - %v", err)
		}
	}

	if len(domainCfgs) == 0 {
		log.Println("未发现有效的领域配置，程序退出")
		return
	}

	log.Printf("成功加载 %d 个领域配置:", len(domainCfgs))
	for _, cfg := range domainCfgs {
		log.Printf("  - %s (%s)", cfg.DomainName, cfg.DomainID)
	}

	// 3. 实例化依赖（使用测试模式的邮件发送器）
	log.Println("正在初始化系统组件...")
	scraperInstance := scraper.NewHTTPScraper()
	storageInstance := storage.NewFileStorage(dataBasePath)
	emailerInstance := emailer.NewTestEmailer(templatesPath, emailOutputDir) // 使用测试邮件发送器
	log.Println("系统组件初始化完成（测试模式）")

	// 4. 创建编排器
	orchestratorInstance := orchestrator.NewOrchestrator(
		scraperInstance,
		storageInstance,
		emailerInstance,
	)

	// 5. 并发执行任务
	log.Println("开始并发处理各领域任务...")
	var wg sync.WaitGroup
	var successCount, errorCount int
	var mu sync.Mutex

	for _, domainCfg := range domainCfgs {
		wg.Add(1)
		go func(dc *config.DomainConfig) {
			defer wg.Done()

			ctx := context.Background()
			if err := orchestratorInstance.RunDomain(ctx, dc); err != nil {
				log.Printf("❌ 领域 %s (%s) 处理失败: %v", dc.DomainName, dc.DomainID, err)
				mu.Lock()
				errorCount++
				mu.Unlock()
			} else {
				log.Printf("✅ 领域 %s (%s) 处理成功", dc.DomainName, dc.DomainID)
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(domainCfg)
	}

	// 6. 等待所有任务完成
	log.Println("等待所有领域任务完成...")
	wg.Wait()

	// 7. 输出详细总结
	log.Println("=== 集成测试完成总结 ===")
	log.Printf("📊 总计处理领域: %d", len(domainCfgs))
	log.Printf("✅ 成功处理: %d", successCount)
	log.Printf("❌ 处理失败: %d", errorCount)
	if len(errors) > 0 {
		log.Printf("⚠️  配置加载错误: %d", len(errors))
	}

	log.Printf("📁 数据存储目录: %s", dataBasePath)
	log.Printf("📧 邮件输出目录: %s", emailOutputDir)

	log.Println("=== 集成测试模式运行完成 ===")
}