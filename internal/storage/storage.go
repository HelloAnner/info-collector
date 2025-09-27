package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"gokao-daily/internal/scraper"

	"github.com/gosimple/slug"
)

// Storer 是存储器的抽象接口。
type Storer interface {
	SaveArticles(domainID string, articles []scraper.Article) error
}

// FileStorage 基于文件系统的存储器实现。
type FileStorage struct {
	basePath string
}

// NewFileStorage 创建一个基于文件系统的存储器实例。
func NewFileStorage(basePath string) Storer {
	return &FileStorage{
		basePath: basePath,
	}
}

// SaveArticles 保存文章及其资源到文件系统。
func (fs *FileStorage) SaveArticles(domainID string, articles []scraper.Article) error {
	// 创建领域目录
	domainDir := filepath.Join(fs.basePath, domainID)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return fmt.Errorf("创建领域目录失败: %w", err)
	}

	// 处理每篇文章
	for _, article := range articles {
		if err := fs.saveArticle(domainDir, article); err != nil {
			return fmt.Errorf("保存文章 '%s' 失败: %w", article.Title, err)
		}
	}

	return nil
}

// saveArticle 保存单篇文章。
func (fs *FileStorage) saveArticle(domainDir string, article scraper.Article) error {
	// 生成文章目录名
	dateStr := article.PublicationDate.Format("2006-01-02")
	titleSlug := slug.Make(article.Title)
	articleDirName := fmt.Sprintf("%s-%s", dateStr, titleSlug)
	articleDir := filepath.Join(domainDir, articleDirName)

	// 创建文章目录
	if err := os.MkdirAll(articleDir, 0755); err != nil {
		return fmt.Errorf("创建文章目录失败: %w", err)
	}

	// 保存Markdown文件
	markdownFile := filepath.Join(articleDir, "index.md")
	if err := os.WriteFile(markdownFile, []byte(article.MarkdownContent), 0644); err != nil {
		return fmt.Errorf("保存Markdown文件失败: %w", err)
	}

	// 移动资源文件
	if err := fs.moveAssets(articleDir, article.Assets); err != nil {
		return fmt.Errorf("移动资源文件失败: %w", err)
	}

	return nil
}

// moveAssets 移动资源文件到目标目录。
func (fs *FileStorage) moveAssets(articleDir string, assets []scraper.DownloadedAsset) error {
	for _, asset := range assets {
		// 根据资源类型确定子目录
		var subDir string
		switch asset.AssetType {
		case "image":
			subDir = "images"
		case "attachment":
			subDir = "attachments"
		default:
			return fmt.Errorf("未知资源类型: %s", asset.AssetType)
		}

		// 创建子目录
		targetDir := filepath.Join(articleDir, subDir)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return fmt.Errorf("创建资源子目录 %s 失败: %w", subDir, err)
		}

		// 确定目标文件名
		filename := filepath.Base(asset.LocalPath)
		targetPath := filepath.Join(targetDir, filename)

		// 移动文件（通过复制+删除）
		if err := fs.moveFile(asset.LocalPath, targetPath); err != nil {
			return fmt.Errorf("移动文件从 %s 到 %s 失败: %w", asset.LocalPath, targetPath, err)
		}
	}

	return nil
}

// moveFile 移动文件从源路径到目标路径。
func (fs *FileStorage) moveFile(srcPath, dstPath string) error {
	// 读取源文件
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("读取源文件失败: %w", err)
	}

	// 写入目标文件
	if err := os.WriteFile(dstPath, data, 0644); err != nil {
		return fmt.Errorf("写入目标文件失败: %w", err)
	}

	// 删除源文件
	if err := os.Remove(srcPath); err != nil {
		return fmt.Errorf("删除源文件失败: %w", err)
	}

	return nil
}