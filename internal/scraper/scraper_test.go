package scraper

import (
	"fmt"
	"gokao-daily/internal/config"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHTTPScraper_Scrape(t *testing.T) {
	// TC-SCR-01: 完整流程成功
	t.Run("TC-SCR-01: 完整流程成功", func(t *testing.T) {
		mux := http.NewServeMux()
		server := httptest.NewServer(mux)
		defer server.Close()

		// 模拟列表页
		listPageHTML := fmt.Sprintf(`
		<html>
		<body>
			<div class="news-list">
				<div class="news-item">
					<a href="/article1">测试文章1</a>
					<span class="title">测试文章1</span>
					<span class="date">%s</span>
				</div>
				<div class="news-item">
					<a href="/article2">测试文章2</a>
					<span class="title">测试文章2</span>
					<span class="date">%s</span>
				</div>
			</div>
		</body>
		</html>`, time.Now().Format("2006-01-02"), time.Now().Format("2006-01-02"))

		mux.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(listPageHTML))
		})

		// 模拟详情页A (包含图片和PDF) - 使用完整URL以便链接重写能正确匹配
		articleAHTML := fmt.Sprintf(`
		<html>
		<body>
			<div class="content">
				<p>这是文章A的内容</p>
				<img src="%s/image1.jpg" alt="图片1" />
				<p>更多内容</p>
				<a href="%s/document.pdf">下载PDF文档</a>
			</div>
		</body>
		</html>`, server.URL, server.URL)

		mux.HandleFunc("/article1", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(articleAHTML))
		})

		// 模拟详情页B (不含资源)
		articleBHTML := `
		<html>
		<body>
			<div class="content">
				<p>这是文章B的内容，没有图片和附件。</p>
			</div>
		</body>
		</html>`

		mux.HandleFunc("/article2", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(articleBHTML))
		})

		// 模拟图片资源
		mux.HandleFunc("/image1.jpg", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("fake image data"))
		})

		// 模拟PDF资源
		mux.HandleFunc("/document.pdf", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/pdf")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("fake pdf data"))
		})

		// 创建测试配置
		targets := []config.ScrapeTarget{
			{
				URL:                    server.URL + "/list",
				ListItemSelector:       ".news-item",
				LinkSelector:           "a",
				TitleSelector:          ".title",
				DateSelector:           ".date",
				ArticleContentSelector: ".content",
			},
		}

		// 执行抓取
		scraper := NewHTTPScraper()
		articles, err := scraper.Scrape(targets)

		// 验收标准
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if len(articles) != 2 {
			t.Fatalf("Expected 2 articles, got %d", len(articles))
		}

		// 检查Article A
		var articleA *Article
		for i := range articles {
			if articles[i].Title == "测试文章1" {
				articleA = &articles[i]
				break
			}
		}

		if articleA == nil {
			t.Fatal("Expected to find article A")
		}

		// 检查Article A的Markdown内容包含重写后的相对链接
		// 注意：只有成功下载的资源会被重写
		if len(articleA.Assets) == 0 {
			t.Error("Expected Article A to have assets")
		} else {
			// 检查是否包含重写后的链接（基于实际下载的资源）
			hasImageRewrite := false
			hasAttachmentRewrite := false

			for _, asset := range articleA.Assets {
				filename := filepath.Base(asset.LocalPath)
				if asset.AssetType == "image" && strings.Contains(articleA.MarkdownContent, "./images/"+filename) {
					hasImageRewrite = true
				}
				if asset.AssetType == "attachment" && strings.Contains(articleA.MarkdownContent, "./attachments/"+filename) {
					hasAttachmentRewrite = true
				}
			}

			if !hasImageRewrite {
				t.Error("Expected MarkdownContent to contain rewritten image paths")
			}

			if !hasAttachmentRewrite {
				t.Error("Expected MarkdownContent to contain rewritten attachment paths")
			}
		}

		// 检查Article A的Assets切片
		if len(articleA.Assets) != 2 {
			t.Errorf("Expected 2 assets for article A, got %d", len(articleA.Assets))
		}

		// 验证资源类型
		hasImage := false
		hasAttachment := false
		for _, asset := range articleA.Assets {
			if asset.AssetType == "image" {
				hasImage = true
				if asset.LocalPath == "" {
					t.Error("Expected image asset to have LocalPath")
				}
			} else if asset.AssetType == "attachment" {
				hasAttachment = true
				if asset.LocalPath == "" {
					t.Error("Expected attachment asset to have LocalPath")
				}
			}

			// 清理临时文件
			if asset.LocalPath != "" {
				os.Remove(asset.LocalPath)
			}
		}

		if !hasImage {
			t.Error("Expected to find image asset")
		}
		if !hasAttachment {
			t.Error("Expected to find attachment asset")
		}
	})

	// TC-SCR-02: 日期过滤
	t.Run("TC-SCR-02: 日期过滤", func(t *testing.T) {
		mux := http.NewServeMux()

		// 模拟包含不同日期文章的列表页
		today := time.Now().Format("2006-01-02")
		yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		lastWeek := time.Now().AddDate(0, 0, -7).Format("2006-01-02")

		listPageHTML := fmt.Sprintf(`
		<html>
		<body>
			<div class="news-list">
				<div class="news-item">
					<a href="/today">今日文章</a>
					<span class="title">今日文章</span>
					<span class="date">%s</span>
				</div>
				<div class="news-item">
					<a href="/yesterday">昨日文章</a>
					<span class="title">昨日文章</span>
					<span class="date">%s</span>
				</div>
				<div class="news-item">
					<a href="/lastweek">上周文章</a>
					<span class="title">上周文章</span>
					<span class="date">%s</span>
				</div>
			</div>
		</body>
		</html>`, today, yesterday, lastWeek)

		mux.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(listPageHTML))
		})

		// 模拟今日文章详情页
		mux.HandleFunc("/today", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`<html><body><div class="content">今日文章内容</div></body></html>`))
		})

		server := httptest.NewServer(mux)
		defer server.Close()

		// 创建测试配置
		targets := []config.ScrapeTarget{
			{
				URL:                    server.URL + "/list",
				ListItemSelector:       ".news-item",
				LinkSelector:           "a",
				TitleSelector:          ".title",
				DateSelector:           ".date",
				ArticleContentSelector: ".content",
			},
		}

		// 执行抓取
		scraper := NewHTTPScraper()
		articles, err := scraper.Scrape(targets)

		// 验收标准
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if len(articles) != 1 {
			t.Fatalf("Expected 1 article (today's article), got %d", len(articles))
		}

		if articles[0].Title != "今日文章" {
			t.Errorf("Expected title '今日文章', got '%s'", articles[0].Title)
		}
	})

	// TC-SCR-03: 资源下载失败
	t.Run("TC-SCR-03: 资源下载失败", func(t *testing.T) {
		mux := http.NewServeMux()

		// 模拟列表页
		listPageHTML := fmt.Sprintf(`
		<html>
		<body>
			<div class="news-list">
				<div class="news-item">
					<a href="/article">测试文章</a>
					<span class="title">测试文章</span>
					<span class="date">%s</span>
				</div>
			</div>
		</body>
		</html>`, time.Now().Format("2006-01-02"))

		mux.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(listPageHTML))
		})

		// 模拟详情页(包含一个会返回404的图片)
		articleHTML := `
		<html>
		<body>
			<div class="content">
				<p>文章内容</p>
				<img src="/nonexistent.jpg" alt="不存在的图片" />
				<img src="/existing.jpg" alt="存在的图片" />
			</div>
		</body>
		</html>`

		mux.HandleFunc("/article", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(articleHTML))
		})

		// 模拟404图片
		mux.HandleFunc("/nonexistent.jpg", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})

		// 模拟正常图片
		mux.HandleFunc("/existing.jpg", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("fake image data"))
		})

		server := httptest.NewServer(mux)
		defer server.Close()

		// 创建测试配置
		targets := []config.ScrapeTarget{
			{
				URL:                    server.URL + "/list",
				ListItemSelector:       ".news-item",
				LinkSelector:           "a",
				TitleSelector:          ".title",
				DateSelector:           ".date",
				ArticleContentSelector: ".content",
			},
		}

		// 执行抓取
		scraper := NewHTTPScraper()
		articles, err := scraper.Scrape(targets)

		// 验收标准
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if len(articles) != 1 {
			t.Fatalf("Expected 1 article, got %d", len(articles))
		}

		article := articles[0]

		// Scrape仍能成功返回Article
		if article.Title != "测试文章" {
			t.Errorf("Expected title '测试文章', got '%s'", article.Title)
		}

		// Assets切片不包含失败资源，只包含成功下载的
		if len(article.Assets) != 1 {
			t.Errorf("Expected 1 asset (only successful download), got %d", len(article.Assets))
		}

		if len(article.Assets) > 0 {
			asset := article.Assets[0]
			if asset.AssetType != "image" {
				t.Errorf("Expected asset type 'image', got '%s'", asset.AssetType)
			}
			if !strings.Contains(asset.OriginalURL, "existing.jpg") {
				t.Errorf("Expected asset to be existing.jpg, got '%s'", asset.OriginalURL)
			}

			// 清理临时文件
			if asset.LocalPath != "" {
				os.Remove(asset.LocalPath)
			}
		}

		// Markdown中失败资源的链接应保留原始URL
		if !strings.Contains(article.MarkdownContent, "nonexistent.jpg") {
			t.Error("Expected MarkdownContent to contain original URL for failed download")
		}
	})
}

func TestHTTPScraper_isAttachment(t *testing.T) {
	scraper := &HTTPScraper{}

	tests := []struct {
		href     string
		expected bool
	}{
		{"document.pdf", true},
		{"file.doc", true},
		{"spreadsheet.xlsx", true},
		{"archive.zip", true},
		{"presentation.pptx", true},
		{"regular-link.html", false},
		{"image.jpg", false},
		{"style.css", false},
		{"script.js", false},
	}

	for _, test := range tests {
		result := scraper.isAttachment(test.href)
		if result != test.expected {
			t.Errorf("isAttachment(%s) = %t, expected %t", test.href, result, test.expected)
		}
	}
}

func TestHTTPScraper_resolveURL(t *testing.T) {
	scraper := &HTTPScraper{}

	tests := []struct {
		baseURL  string
		href     string
		expected string
	}{
		{"http://example.com/path/page.html", "/absolute/path", "http://example.com/absolute/path"},
		{"http://example.com/path/page.html", "relative.html", "http://example.com/path/relative.html"},
		{"http://example.com/path/", "relative.html", "http://example.com/path/relative.html"},
		{"http://example.com", "page.html", "http://example.com/page.html"},
		{"https://example.com/news/", "../images/pic.jpg", "https://example.com/images/pic.jpg"},
	}

	for _, test := range tests {
		result, err := scraper.resolveURL(test.baseURL, test.href)
		if err != nil {
			t.Errorf("resolveURL(%s, %s) returned error: %v", test.baseURL, test.href, err)
			continue
		}
		if result != test.expected {
			t.Errorf("resolveURL(%s, %s) = %s, expected %s", test.baseURL, test.href, result, test.expected)
		}
	}
}

func TestHTTPScraper_rewriteAssetLinks(t *testing.T) {
	scraper := &HTTPScraper{}

	markdown := `# 测试文章

这是一段文本。

![图片1](http://example.com/image1.jpg)

更多文本内容。

[下载文档](http://example.com/document.pdf)

直接链接: http://example.com/image2.png
`

	assets := []DownloadedAsset{
		{
			OriginalURL: "http://example.com/image1.jpg",
			LocalPath:   "/tmp/image1.jpg",
			AssetType:   "image",
		},
		{
			OriginalURL: "http://example.com/document.pdf",
			LocalPath:   "/tmp/document.pdf",
			AssetType:   "attachment",
		},
		{
			OriginalURL: "http://example.com/image2.png",
			LocalPath:   "/tmp/image2.png",
			AssetType:   "image",
		},
	}

	result := scraper.rewriteAssetLinks(markdown, assets)

	// 检查重写结果
	if !strings.Contains(result, "![图片1](./images/image1.jpg)") {
		t.Error("Expected image1.jpg to be rewritten to relative path")
	}

	if !strings.Contains(result, "[下载文档](./attachments/document.pdf)") {
		t.Error("Expected document.pdf to be rewritten to relative path")
	}

	if !strings.Contains(result, "./images/image2.png") {
		t.Error("Expected image2.png to be rewritten to relative path")
	}

	if strings.Contains(result, "http://example.com/image1.jpg") {
		t.Error("Original URL should be replaced")
	}
}