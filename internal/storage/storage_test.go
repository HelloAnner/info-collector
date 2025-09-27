package storage

import (
	"gokao-daily/internal/scraper"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileStorage_SaveArticles(t *testing.T) {
	// TC-STO-01: 成功存储带资源的完整文章
	t.Run("TC-STO-01: 成功存储带资源的完整文章", func(t *testing.T) {
		// 创建临时目录作为basePath
		tempDir := t.TempDir()

		// 创建两个临时资源文件
		tempImageFile, err := os.CreateTemp("", "test_image_*.jpg")
		if err != nil {
			t.Fatalf("Failed to create temp image file: %v", err)
		}
		defer os.Remove(tempImageFile.Name())

		_, err = tempImageFile.WriteString("fake image data")
		if err != nil {
			t.Fatalf("Failed to write to temp image file: %v", err)
		}
		tempImageFile.Close()

		tempPDFFile, err := os.CreateTemp("", "test_document_*.pdf")
		if err != nil {
			t.Fatalf("Failed to create temp PDF file: %v", err)
		}
		defer os.Remove(tempPDFFile.Name())

		_, err = tempPDFFile.WriteString("fake pdf data")
		if err != nil {
			t.Fatalf("Failed to write to temp PDF file: %v", err)
		}
		tempPDFFile.Close()

		// 创建包含2个DownloadedAsset的Article
		article := scraper.Article{
			Title:           "测试文章标题",
			OriginalURL:     "http://example.com/article1",
			PublicationDate: time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
			MarkdownContent: `# 测试文章

这是测试文章的内容。

![图片](./images/test_image.jpg)

[下载文档](./attachments/test_document.pdf)
`,
			Assets: []scraper.DownloadedAsset{
				{
					OriginalURL: "http://example.com/image.jpg",
					LocalPath:   tempImageFile.Name(),
					AssetType:   "image",
				},
				{
					OriginalURL: "http://example.com/document.pdf",
					LocalPath:   tempPDFFile.Name(),
					AssetType:   "attachment",
				},
			},
		}

		// 创建FileStorage实例
		storage := NewFileStorage(tempDir)

		// 调用SaveArticles
		err = storage.SaveArticles("testdomain", []scraper.Article{article})

		// 验收标准1: SaveArticles返回nil
		if err != nil {
			t.Fatalf("Expected SaveArticles to return nil, got: %v", err)
		}

		// 验收标准2: 检查是否已创建完整的目录结构
		expectedArticleDir := filepath.Join(tempDir, "testdomain", "2023-12-25-ce-shi-wen-zhang-biao-ti")

		// 检查文章目录是否存在
		if _, err := os.Stat(expectedArticleDir); os.IsNotExist(err) {
			t.Errorf("Expected article directory to exist: %s", expectedArticleDir)
		}

		// 检查images子目录是否存在
		imagesDir := filepath.Join(expectedArticleDir, "images")
		if _, err := os.Stat(imagesDir); os.IsNotExist(err) {
			t.Errorf("Expected images directory to exist: %s", imagesDir)
		}

		// 检查attachments子目录是否存在
		attachmentsDir := filepath.Join(expectedArticleDir, "attachments")
		if _, err := os.Stat(attachmentsDir); os.IsNotExist(err) {
			t.Errorf("Expected attachments directory to exist: %s", attachmentsDir)
		}

		// 验收标准3: index.md和资源文件都存在且正确

		// 检查index.md文件
		indexPath := filepath.Join(expectedArticleDir, "index.md")
		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			t.Errorf("Expected index.md to exist: %s", indexPath)
		} else {
			// 验证index.md内容
			content, err := os.ReadFile(indexPath)
			if err != nil {
				t.Errorf("Failed to read index.md: %v", err)
			} else {
				contentStr := string(content)
				if contentStr != article.MarkdownContent {
					t.Errorf("index.md content mismatch.\nExpected:\n%s\nGot:\n%s", article.MarkdownContent, contentStr)
				}
			}
		}

		// 检查图片文件
		expectedImageFiles, err := filepath.Glob(filepath.Join(imagesDir, "test_image_*.jpg"))
		if err != nil {
			t.Errorf("Failed to glob image files: %v", err)
		} else if len(expectedImageFiles) != 1 {
			t.Errorf("Expected 1 image file, found %d", len(expectedImageFiles))
		} else {
			// 验证图片文件内容
			imageContent, err := os.ReadFile(expectedImageFiles[0])
			if err != nil {
				t.Errorf("Failed to read image file: %v", err)
			} else if string(imageContent) != "fake image data" {
				t.Errorf("Image file content mismatch. Expected 'fake image data', got '%s'", string(imageContent))
			}
		}

		// 检查PDF文件
		expectedPDFFiles, err := filepath.Glob(filepath.Join(attachmentsDir, "test_document_*.pdf"))
		if err != nil {
			t.Errorf("Failed to glob PDF files: %v", err)
		} else if len(expectedPDFFiles) != 1 {
			t.Errorf("Expected 1 PDF file, found %d", len(expectedPDFFiles))
		} else {
			// 验证PDF文件内容
			pdfContent, err := os.ReadFile(expectedPDFFiles[0])
			if err != nil {
				t.Errorf("Failed to read PDF file: %v", err)
			} else if string(pdfContent) != "fake pdf data" {
				t.Errorf("PDF file content mismatch. Expected 'fake pdf data', got '%s'", string(pdfContent))
			}
		}

		// 验证原始临时文件已被删除
		if _, err := os.Stat(tempImageFile.Name()); !os.IsNotExist(err) {
			t.Errorf("Expected original temp image file to be deleted: %s", tempImageFile.Name())
		}

		if _, err := os.Stat(tempPDFFile.Name()); !os.IsNotExist(err) {
			t.Errorf("Expected original temp PDF file to be deleted: %s", tempPDFFile.Name())
		}
	})

	// 测试空文章列表
	t.Run("Empty articles list", func(t *testing.T) {
		tempDir := t.TempDir()
		storage := NewFileStorage(tempDir)

		err := storage.SaveArticles("testdomain", []scraper.Article{})

		if err != nil {
			t.Errorf("Expected no error for empty articles list, got: %v", err)
		}

		// 检查是否创建了领域目录
		domainDir := filepath.Join(tempDir, "testdomain")
		if _, err := os.Stat(domainDir); os.IsNotExist(err) {
			t.Errorf("Expected domain directory to be created: %s", domainDir)
		}
	})

	// 测试无资源文章
	t.Run("Article without assets", func(t *testing.T) {
		tempDir := t.TempDir()
		storage := NewFileStorage(tempDir)

		article := scraper.Article{
			Title:           "简单文章",
			OriginalURL:     "http://example.com/simple",
			PublicationDate: time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
			MarkdownContent: "# 简单文章\n\n这是一篇没有资源的文章。",
			Assets:          []scraper.DownloadedAsset{},
		}

		err := storage.SaveArticles("simple", []scraper.Article{article})

		if err != nil {
			t.Errorf("Expected no error for article without assets, got: %v", err)
		}

		// 检查文章目录和index.md
		expectedArticleDir := filepath.Join(tempDir, "simple", "2023-12-25-jian-dan-wen-zhang")
		indexPath := filepath.Join(expectedArticleDir, "index.md")

		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			t.Errorf("Expected index.md to exist: %s", indexPath)
		}
	})

	// 测试多篇文章
	t.Run("Multiple articles", func(t *testing.T) {
		tempDir := t.TempDir()
		storage := NewFileStorage(tempDir)

		articles := []scraper.Article{
			{
				Title:           "第一篇文章",
				OriginalURL:     "http://example.com/article1",
				PublicationDate: time.Date(2023, 12, 25, 10, 30, 0, 0, time.UTC),
				MarkdownContent: "# 第一篇文章内容",
				Assets:          []scraper.DownloadedAsset{},
			},
			{
				Title:           "第二篇文章",
				OriginalURL:     "http://example.com/article2",
				PublicationDate: time.Date(2023, 12, 26, 15, 45, 0, 0, time.UTC),
				MarkdownContent: "# 第二篇文章内容",
				Assets:          []scraper.DownloadedAsset{},
			},
		}

		err := storage.SaveArticles("multi", articles)

		if err != nil {
			t.Errorf("Expected no error for multiple articles, got: %v", err)
		}

		// 检查两篇文章的目录都被创建
		// 由于slug生成的结果可能与预期不同，我们直接扫描目录
		multiDir := filepath.Join(tempDir, "multi")
		entries, err := os.ReadDir(multiDir)
		if err != nil {
			t.Fatalf("Failed to read multi directory: %v", err)
		}

		if len(entries) != 2 {
			t.Errorf("Expected 2 article directories, got %d", len(entries))
		}

		// 检查每个目录都包含index.md
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			indexPath := filepath.Join(multiDir, entry.Name(), "index.md")
			if _, err := os.Stat(indexPath); os.IsNotExist(err) {
				t.Errorf("Expected index.md to exist in %s", entry.Name())
			}
		}
	})
}

func TestFileStorage_moveFile(t *testing.T) {
	// 创建临时源文件
	srcFile, err := os.CreateTemp("", "test_src_*")
	if err != nil {
		t.Fatalf("Failed to create temp source file: %v", err)
	}
	defer os.Remove(srcFile.Name())

	testContent := "test file content"
	_, err = srcFile.WriteString(testContent)
	if err != nil {
		t.Fatalf("Failed to write to source file: %v", err)
	}
	srcFile.Close()

	// 创建临时目标目录
	tempDir := t.TempDir()
	dstPath := filepath.Join(tempDir, "moved_file.txt")

	// 创建FileStorage实例
	fs := &FileStorage{basePath: tempDir}

	// 调用moveFile
	err = fs.moveFile(srcFile.Name(), dstPath)

	if err != nil {
		t.Fatalf("moveFile failed: %v", err)
	}

	// 验证目标文件存在且内容正确
	if _, err := os.Stat(dstPath); os.IsNotExist(err) {
		t.Errorf("Expected destination file to exist: %s", dstPath)
	} else {
		content, err := os.ReadFile(dstPath)
		if err != nil {
			t.Errorf("Failed to read destination file: %v", err)
		} else if string(content) != testContent {
			t.Errorf("Destination file content mismatch. Expected '%s', got '%s'", testContent, string(content))
		}
	}

	// 验证源文件已被删除
	if _, err := os.Stat(srcFile.Name()); !os.IsNotExist(err) {
		t.Errorf("Expected source file to be deleted: %s", srcFile.Name())
	}
}