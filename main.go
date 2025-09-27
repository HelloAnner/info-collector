package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"gokao-daily/internal/config"
	"gokao-daily/internal/scraper"
	"gokao-daily/internal/storage"
	"gokao-daily/internal/emailer"
	"gokao-daily/internal/orchestrator"
)

const (
	globalConfigPath = "configs/config.yaml"
	domainsConfigDir = "configs/domains"
	dataBasePath     = "data"
	templatesPath    = "templates"
)

var (
	serviceMode = flag.Bool("service", false, "运行为定时服务模式")
	interval    = flag.Duration("interval", 6*time.Hour, "定时服务间隔时间 (默认6小时)")
	onceMode    = flag.Bool("once", false, "仅运行一次后退出")
)

func main() {
	flag.Parse()

	if *serviceMode {
		runServiceMode()
	} else if *onceMode {
		runOnceMode()
	} else {
		// 默认为服务模式
		runServiceMode()
	}
}

// runServiceMode 运行定时服务模式
func runServiceMode() {
	log.Println("=== gokao-daily 定时服务启动 ===")
	log.Printf("定时间隔: %v", *interval)
	log.Println("按 Ctrl+C 停止服务")

	// 设置信号处理
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动定时器
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	// 立即执行一次
	log.Println("📅 执行初始运行...")
	runTask(ctx)

	// 定时执行
	for {
		select {
		case <-ctx.Done():
			log.Println("服务被取消，正在退出...")
			return
		case <-sigChan:
			log.Println("收到停止信号，正在优雅退出...")
			cancel()
			return
		case t := <-ticker.C:
			log.Printf("📅 定时执行开始 - %s", t.Format("2006-01-02 15:04:05"))
			runTask(ctx)
		}
	}
}

// runOnceMode 运行一次模式
func runOnceMode() {
	log.Println("=== gokao-daily 单次运行模式 ===")
	ctx := context.Background()
	runTask(ctx)
	log.Println("=== 单次运行完成 ===")
}

// runTask 执行具体的任务
func runTask(ctx context.Context) {
	startTime := time.Now()

	// 1. 加载全局配置
	log.Println("正在加载全局配置...")
	globalCfg, err := config.LoadGlobalConfig(globalConfigPath)
	if err != nil {
		log.Printf("❌ 加载全局配置失败: %v", err)
		return
	}
	log.Println("✅ 全局配置加载成功")

	// 2. 发现并加载领域配置
	log.Println("正在扫描并加载领域配置...")
	domainCfgs, errors := config.DiscoverAndLoadDomains(domainsConfigDir)

	// 记录配置加载错误，但不中断主流程
	if len(errors) > 0 {
		log.Printf("⚠️  配置加载过程中发现 %d 个错误:", len(errors))
		for _, err := range errors {
			log.Printf("  - %v", err)
		}
	}

	if len(domainCfgs) == 0 {
		log.Println("❌ 未发现有效的领域配置，跳过本次运行")
		return
	}

	log.Printf("✅ 成功加载 %d 个领域配置:", len(domainCfgs))
	for _, cfg := range domainCfgs {
		log.Printf("  - %s (%s)", cfg.DomainName, cfg.DomainID)
	}

	// 3. 实例化依赖
	log.Println("正在初始化系统组件...")
	scraperInstance := scraper.NewHTTPScraper()
	storageInstance := storage.NewFileStorage(dataBasePath)
	emailerInstance := emailer.NewSMTPEmailer(globalCfg, templatesPath)
	log.Println("✅ 系统组件初始化完成")

	// 4. 创建编排器
	orchestratorInstance := orchestrator.NewOrchestrator(
		scraperInstance,
		storageInstance,
		emailerInstance,
	)

	// 5. 并发执行任务
	log.Println("🚀 开始并发处理各领域任务...")
	var wg sync.WaitGroup
	successCount := 0
	failureCount := 0
	var mu sync.Mutex

	for _, domainCfg := range domainCfgs {
		wg.Add(1)
		go func(dc *config.DomainConfig) {
			defer wg.Done()

			if err := orchestratorInstance.RunDomain(ctx, dc); err != nil {
				log.Printf("❌ 领域 %s (%s) 处理失败: %v", dc.DomainName, dc.DomainID, err)
				mu.Lock()
				failureCount++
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
	log.Println("⏳ 等待所有领域任务完成...")
	wg.Wait()

	// 7. 输出总结
	duration := time.Since(startTime)
	log.Println("📊 === 任务执行总结 ===")
	log.Printf("⏱️  执行时间: %v", duration.Round(time.Second))
	log.Printf("📈 成功领域: %d", successCount)
	log.Printf("📉 失败领域: %d", failureCount)
	log.Printf("📋 总计领域: %d", len(domainCfgs))
	if len(errors) > 0 {
		log.Printf("⚠️  配置错误: %d", len(errors))
	}

	if *serviceMode {
		log.Printf("⏰ 下次运行时间: %s", time.Now().Add(*interval).Format("2006-01-02 15:04:05"))
	}

	log.Println("✅ 本次任务处理完成")
}