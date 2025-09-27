package scraper

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gokao-daily/internal/config"

	"github.com/PuerkitoBio/goquery"
	"github.com/araddon/dateparse"
	md "github.com/JohannesKaufmann/html-to-markdown"
)

// DownloadedAsset 代表一个已下载的资源。
type DownloadedAsset struct {
	OriginalURL string // 资源在网上的原始URL
	LocalPath   string // 资源下载后在本地的临时路径
	AssetType   string // "image" 或 "attachment"
}

// Article 代表一篇被完整抓取和处理的文章。
type Article struct {
	Title           string
	OriginalURL     string
	PublicationDate time.Time
	MarkdownContent string            // 文章正文的Markdown格式
	Assets          []DownloadedAsset // 本文包含的所有已下载的资源
}

// Scraper 是抓取器的抽象接口。
type Scraper interface {
	Scrape(targets []config.ScrapeTarget) ([]Article, error)
}

// HTTPScraper 基于HTTP的抓取器实现。
type HTTPScraper struct {
	client    *http.Client
	converter *md.Converter
}

// NewHTTPScraper 创建一个基于HTTP的抓取器实例。
func NewHTTPScraper() Scraper {
	client := &http.Client{
		Timeout: 45 * time.Second, // 增加超时时间以应对慢速网站
	}

	converter := md.NewConverter("", true, nil)

	return &HTTPScraper{
		client:    client,
		converter: converter,
	}
}

// Scrape 实现Scraper接口，执行两阶段抓取。
func (h *HTTPScraper) Scrape(targets []config.ScrapeTarget) ([]Article, error) {
	var allArticles []Article
	var mu sync.Mutex

	// 并发处理每个目标
	var wg sync.WaitGroup
	for _, target := range targets {
		wg.Add(1)
		go func(t config.ScrapeTarget) {
			defer wg.Done()

			articles, err := h.scrapeTarget(t)
			if err != nil {
				log.Printf("抓取目标 %s 失败: %v", t.URL, err)
				return
			}

			mu.Lock()
			allArticles = append(allArticles, articles...)
			mu.Unlock()
		}(target)
	}

	wg.Wait()
	return allArticles, nil
}

// scrapeTarget 抓取单个目标的文章。
func (h *HTTPScraper) scrapeTarget(target config.ScrapeTarget) ([]Article, error) {
	// 阶段一：解析列表页
	articleLinks, err := h.parseListPage(target)
	if err != nil {
		return nil, fmt.Errorf("解析列表页失败: %w", err)
	}

	if len(articleLinks) == 0 {
		log.Printf("目标 %s 没有找到今日文章", target.URL)
		return []Article{}, nil
	}

	// 阶段二：并发处理详情页
	var articles []Article
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, link := range articleLinks {
		wg.Add(1)
		go func(articleInfo articleLink) {
			defer wg.Done()

			article, err := h.processArticle(articleInfo, target.ArticleContentSelector)
			if err != nil {
				log.Printf("处理文章 %s 失败: %v", articleInfo.URL, err)
				return
			}

			mu.Lock()
			articles = append(articles, *article)
			mu.Unlock()
		}(link)
	}

	wg.Wait()
	return articles, nil
}

// httpGetWithRetry 带重试机制的HTTP GET请求
func (h *HTTPScraper) httpGetWithRetry(url string, maxRetries int) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// 指数退避: 1s, 2s, 4s
			sleepDuration := time.Duration(1<<uint(attempt-1)) * time.Second
			log.Printf("请求失败，%v后重试 (尝试 %d/%d): %s", sleepDuration, attempt, maxRetries, url)
			time.Sleep(sleepDuration)
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("创建请求失败: %w", err)
		}

		// 设置User-Agent以提高兼容性
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; gokao-daily/1.0; +http://gokao-daily.com/bot)")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

		resp, err := h.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		// 检查状态码
		if resp.StatusCode == http.StatusOK {
			return resp, nil
		}

		// 对于某些错误状态码，不需要重试
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
			resp.Body.Close()
			return nil, fmt.Errorf("服务器返回错误状态码: %d", resp.StatusCode)
		}

		resp.Body.Close()
		lastErr = fmt.Errorf("服务器返回状态码: %d", resp.StatusCode)
	}

	return nil, fmt.Errorf("请求在 %d 次重试后仍然失败: %w", maxRetries, lastErr)
}

// articleLink 内部结构体，用于在阶段一和阶段二之间传递信息。
type articleLink struct {
	URL   string
	Title string
	Date  time.Time
}

// parseListPage 解析列表页，提取今日文章链接。
func (h *HTTPScraper) parseListPage(target config.ScrapeTarget) ([]articleLink, error) {
	resp, err := h.httpGetWithRetry(target.URL, 2) // 最多重试2次
	if err != nil {
		return nil, fmt.Errorf("请求列表页失败: %w", err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %w", err)
	}

	var links []articleLink
	today := time.Now().Truncate(24 * time.Hour)

	doc.Find(target.ListItemSelector).Each(func(i int, s *goquery.Selection) {
		// 提取链接
		linkElem := s.Find(target.LinkSelector)
		href, exists := linkElem.Attr("href")
		if !exists {
			return
		}

		// 处理相对URL
		fullURL, err := h.resolveURL(target.URL, href)
		if err != nil {
			log.Printf("解析URL失败 %s: %v", href, err)
			return
		}

		// 提取标题
		title := strings.TrimSpace(s.Find(target.TitleSelector).Text())
		if title == "" {
			return
		}

		// 提取并解析日期
		dateText := strings.TrimSpace(s.Find(target.DateSelector).Text())
		if dateText == "" {
			return
		}

		pubDate, err := dateparse.ParseAny(dateText)
		if err != nil {
			log.Printf("解析日期失败 %s: %v", dateText, err)
			return
		}

		// 只保留今天的文章
		if pubDate.Truncate(24*time.Hour).Equal(today) {
			links = append(links, articleLink{
				URL:   fullURL,
				Title: title,
				Date:  pubDate,
			})
		}
	})

	return links, nil
}

// processArticle 处理单篇文章，提取内容并下载资源。
func (h *HTTPScraper) processArticle(link articleLink, contentSelector string) (*Article, error) {
	resp, err := h.httpGetWithRetry(link.URL, 1) // 详情页重试1次即可
	if err != nil {
		return nil, fmt.Errorf("请求文章页面失败: %w", err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("解析文章HTML失败: %w", err)
	}

	// 提取正文内容
	contentElem := doc.Find(contentSelector)
	if contentElem.Length() == 0 {
		return nil, fmt.Errorf("未找到内容选择器 %s", contentSelector)
	}

	// 发现并下载资源
	assets, err := h.downloadAssets(contentElem, link.URL)
	if err != nil {
		log.Printf("下载资源失败: %v", err)
		// 继续处理，不中断流程
	}

	// 将HTML内容转换为Markdown
	contentHTML, err := contentElem.Html()
	if err != nil {
		return nil, fmt.Errorf("获取HTML内容失败: %w", err)
	}

	markdown, err := h.converter.ConvertString(contentHTML)
	if err != nil {
		return nil, fmt.Errorf("转换Markdown失败: %w", err)
	}

	// 重写Markdown中的资源链接
	markdown = h.rewriteAssetLinks(markdown, assets)

	return &Article{
		Title:           link.Title,
		OriginalURL:     link.URL,
		PublicationDate: link.Date,
		MarkdownContent: markdown,
		Assets:          assets,
	}, nil
}

// downloadAssets 发现并下载文章中的所有资源。
func (h *HTTPScraper) downloadAssets(contentElem *goquery.Selection, baseURL string) ([]DownloadedAsset, error) {
	var assets []DownloadedAsset
	var mu sync.Mutex
	var wg sync.WaitGroup

	// 下载图片
	contentElem.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists || src == "" {
			return
		}

		wg.Add(1)
		go func(imgSrc string) {
			defer wg.Done()

			fullURL, err := h.resolveURL(baseURL, imgSrc)
			if err != nil {
				log.Printf("解析图片URL失败 %s: %v", imgSrc, err)
				return
			}

			localPath, err := h.downloadFile(fullURL)
			if err != nil {
				log.Printf("下载图片失败 %s: %v", fullURL, err)
				return
			}

			mu.Lock()
			assets = append(assets, DownloadedAsset{
				OriginalURL: fullURL,
				LocalPath:   localPath,
				AssetType:   "image",
			})
			mu.Unlock()
		}(src)
	})

	// 下载附件（PDF、DOC等）
	contentElem.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists || href == "" {
			return
		}

		if h.isAttachment(href) {
			wg.Add(1)
			go func(attachmentHref string) {
				defer wg.Done()

				fullURL, err := h.resolveURL(baseURL, attachmentHref)
				if err != nil {
					log.Printf("解析附件URL失败 %s: %v", attachmentHref, err)
					return
				}

				localPath, err := h.downloadFile(fullURL)
				if err != nil {
					log.Printf("下载附件失败 %s: %v", fullURL, err)
					return
				}

				mu.Lock()
				assets = append(assets, DownloadedAsset{
					OriginalURL: fullURL,
					LocalPath:   localPath,
					AssetType:   "attachment",
				})
				mu.Unlock()
			}(href)
		}
	})

	wg.Wait()
	return assets, nil
}

// downloadFile 下载文件到临时位置。
func (h *HTTPScraper) downloadFile(url string) (string, error) {
	resp, err := h.client.Get(url)
	if err != nil {
		return "", fmt.Errorf("请求文件失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("文件请求返回状态码: %d", resp.StatusCode)
	}

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "scraped_asset_*")
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer tempFile.Close()

	// 复制内容
	_, err = io.Copy(tempFile, resp.Body)
	if err != nil {
		os.Remove(tempFile.Name())
		return "", fmt.Errorf("保存文件失败: %w", err)
	}

	return tempFile.Name(), nil
}

// isAttachment 判断链接是否为附件。
func (h *HTTPScraper) isAttachment(href string) bool {
	lowerHref := strings.ToLower(href)
	attachmentExts := []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".zip", ".rar"}

	for _, ext := range attachmentExts {
		if strings.Contains(lowerHref, ext) {
			return true
		}
	}
	return false
}

// resolveURL 解析相对URL为绝对URL。
func (h *HTTPScraper) resolveURL(baseURL, href string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	relative, err := url.Parse(href)
	if err != nil {
		return "", err
	}

	return base.ResolveReference(relative).String(), nil
}

// rewriteAssetLinks 重写Markdown中的资源链接为相对路径。
func (h *HTTPScraper) rewriteAssetLinks(markdown string, assets []DownloadedAsset) string {
	result := markdown

	for _, asset := range assets {
		// 生成目标相对路径
		var relativePath string
		filename := filepath.Base(asset.LocalPath)

		if asset.AssetType == "image" {
			relativePath = fmt.Sprintf("./images/%s", filename)
		} else {
			relativePath = fmt.Sprintf("./attachments/%s", filename)
		}

		// 替换Markdown中的链接
		// 处理图片语法: ![alt](url)
		if asset.AssetType == "image" {
			imageRegex := regexp.MustCompile(fmt.Sprintf(`!\[([^\]]*)\]\(%s\)`, regexp.QuoteMeta(asset.OriginalURL)))
			result = imageRegex.ReplaceAllString(result, fmt.Sprintf("![$1](%s)", relativePath))
		}

		// 处理链接语法: [text](url)
		linkRegex := regexp.MustCompile(fmt.Sprintf(`\[([^\]]*)\]\(%s\)`, regexp.QuoteMeta(asset.OriginalURL)))
		result = linkRegex.ReplaceAllString(result, fmt.Sprintf("[$1](%s)", relativePath))

		// 直接替换纯URL
		result = strings.ReplaceAll(result, asset.OriginalURL, relativePath)
	}

	return result
}