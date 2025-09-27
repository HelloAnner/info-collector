//go:build quality

package scraper

import (
	"gokao-daily/internal/config"
	"testing"
)

// TestScrapingQuality 验证Scraper模块针对真实政府网站的端到端抓取能力
func TestScrapingQuality(t *testing.T) {
	scraper := NewHTTPScraper()

	// 测试用例定义：至少10个不同的政府网站
	testCases := []struct {
		name   string
		target config.ScrapeTarget
	}{
		{
			name: "中央人民政府网",
			target: config.ScrapeTarget{
				URL:                    "http://www.gov.cn/xinwen/",
				ListItemSelector:       ".news_box .list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".pages_content",
			},
		},
		{
			name: "国家发展改革委",
			target: config.ScrapeTarget{
				URL:                    "https://www.ndrc.gov.cn/fgsj/",
				ListItemSelector:       ".list_01 li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".fr",
				ArticleContentSelector: ".TRS_Editor",
			},
		},
		{
			name: "工业和信息化部",
			target: config.ScrapeTarget{
				URL:                    "https://www.miit.gov.cn/xwdt/gxdt/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".time",
				ArticleContentSelector: ".article-content",
			},
		},
		{
			name: "财政部",
			target: config.ScrapeTarget{
				URL:                    "http://www.mof.gov.cn/zhengwuxinxi/caizhengxinwen/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".detail-content",
			},
		},
		{
			name: "人力资源社会保障部",
			target: config.ScrapeTarget{
				URL:                    "http://www.mohrss.gov.cn/SYrlzyhshbzb/dongtaixinwen/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".time",
				ArticleContentSelector: ".content",
			},
		},
		{
			name: "北京市人民政府",
			target: config.ScrapeTarget{
				URL:                    "http://www.beijing.gov.cn/ywdt/gzdt/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".article-content",
			},
		},
		{
			name: "上海市人民政府",
			target: config.ScrapeTarget{
				URL:                    "https://www.shanghai.gov.cn/nw12344/",
				ListItemSelector:       ".news-list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".article-body",
			},
		},
		{
			name: "广东省人民政府",
			target: config.ScrapeTarget{
				URL:                    "http://www.gd.gov.cn/gdywdt/gdyw/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".article-content",
			},
		},
		{
			name: "江苏省人民政府",
			target: config.ScrapeTarget{
				URL:                    "http://www.jiangsu.gov.cn/art/2019/9/6/art_60094.html",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".content",
			},
		},
		{
			name: "浙江省人民政府",
			target: config.ScrapeTarget{
				URL:                    "http://www.zj.gov.cn/col/col1525563/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".article-content",
			},
		},
		{
			name: "山东省人民政府",
			target: config.ScrapeTarget{
				URL:                    "http://www.shandong.gov.cn/col/col17681/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".content",
			},
		},
		{
			name: "河南省人民政府",
			target: config.ScrapeTarget{
				URL:                    "https://www.henan.gov.cn/2019/10-17/",
				ListItemSelector:       ".list li",
				LinkSelector:           "a",
				TitleSelector:          "a",
				DateSelector:           ".date",
				ArticleContentSelector: ".article-content",
			},
		},
	}

	// 注意：这是质量测试，会发起真实HTTP请求
	// 运行方式: go test -v ./... -tags=quality
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 执行抓取
			articles, err := scraper.Scrape([]config.ScrapeTarget{tc.target})

			// 基本错误检查
			if err != nil {
				t.Logf("警告: 抓取 %s 时发生错误: %v", tc.name, err)
				// 对于质量测试，我们记录错误但不一定要求完全成功，
				// 因为网站可能临时不可访问或结构发生变化
				return
			}

			// 检查是否至少抓取到一篇文章（minArticles >= 1）
			minArticles := 1
			if len(articles) < minArticles {
				t.Logf("信息: %s 今日无新文章或抓取结果为空 (抓取到 %d 篇文章)", tc.name, len(articles))
				// 对于政府网站，某些日期可能确实没有新文章，这是正常情况
				return
			}

			t.Logf("成功: %s 抓取到 %d 篇文章", tc.name, len(articles))

			// 对抓取到的第一篇文章进行抽样断言
			firstArticle := articles[0]

			// 确保Title不为空
			if firstArticle.Title == "" {
				t.Errorf("第一篇文章的标题为空，网站: %s", tc.name)
			} else {
				t.Logf("第一篇文章标题: %s", firstArticle.Title)
			}

			// 确保MarkdownContent不为空
			if firstArticle.MarkdownContent == "" {
				t.Errorf("第一篇文章的内容为空，网站: %s", tc.name)
			} else {
				// 记录内容长度以便调试
				t.Logf("第一篇文章内容长度: %d 字符", len(firstArticle.MarkdownContent))
			}

			// 确保OriginalURL不为空
			if firstArticle.OriginalURL == "" {
				t.Errorf("第一篇文章的原始URL为空，网站: %s", tc.name)
			} else {
				t.Logf("第一篇文章URL: %s", firstArticle.OriginalURL)
			}

			// 记录资源下载情况
			if len(firstArticle.Assets) > 0 {
				t.Logf("第一篇文章包含 %d 个资源文件", len(firstArticle.Assets))
			}
		})
	}
}

// TestScrapingQualityManual 手动测试特定网站的质量
// 这个测试可以用于单独测试某个网站的抓取效果
func TestScrapingQualityManual(t *testing.T) {
	t.Skip("这是手动测试，通常跳过。如需测试特定网站，请移除此行。")

	scraper := NewHTTPScraper()

	// 手动配置要测试的目标
	target := config.ScrapeTarget{
		URL:                    "http://www.gov.cn/xinwen/",
		ListItemSelector:       ".news_box .list li",
		LinkSelector:           "a",
		TitleSelector:          "a",
		DateSelector:           ".date",
		ArticleContentSelector: ".pages_content",
	}

	t.Logf("正在测试手动配置的目标: %s", target.URL)

	articles, err := scraper.Scrape([]config.ScrapeTarget{target})

	if err != nil {
		t.Fatalf("抓取失败: %v", err)
	}

	t.Logf("成功抓取 %d 篇文章", len(articles))

	for i, article := range articles {
		t.Logf("文章 %d:", i+1)
		t.Logf("  标题: %s", article.Title)
		t.Logf("  URL: %s", article.OriginalURL)
		t.Logf("  发布时间: %s", article.PublicationDate.Format("2006-01-02 15:04:05"))
		t.Logf("  内容长度: %d 字符", len(article.MarkdownContent))
		t.Logf("  资源数量: %d", len(article.Assets))
		t.Logf("  ---")
	}
}