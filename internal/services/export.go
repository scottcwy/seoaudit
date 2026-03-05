package services

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"

	"seoaudit/internal/models"
)

type (
	ExportRepository interface {
		ExportLinks(*models.Crawl) <-chan *models.ExportLink
		ExportExternalLinks(*models.Crawl) <-chan *models.ExportLink
		ExportImages(crawl *models.Crawl) <-chan *models.ExportImage
		ExportScripts(crawl *models.Crawl) <-chan *models.Script
		ExportStyles(crawl *models.Crawl) <-chan *models.Style
		ExportIframes(crawl *models.Crawl) <-chan *models.Iframe
		ExportAudios(crawl *models.Crawl) <-chan *models.Audio
		ExportVideos(crawl *models.Crawl) <-chan *models.ExportVideo
		ExportHreflangs(crawl *models.Crawl) <-chan *models.ExportHreflang
		ExportIssues(crawl *models.Crawl) <-chan *models.ExportIssue
	}

	ExportTranslator interface {
		Trans(lang, s string, args ...interface{}) string
	}
	Exporter struct {
		repository ExportRepository
		translator ExportTranslator
	}
)

func NewExporter(r ExportRepository, t ExportTranslator) *Exporter {
	return &Exporter{
		repository: r,
		translator: t,
	}
}

// Export internal links as a CSV file
func (e *Exporter) ExportLinks(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"目标页面",
		"锚文本",
	}); err != nil {
		return
	}

	lStream := e.repository.ExportLinks(crawl)

	for v := range lStream {
		if err := w.Write([]string{
			v.Origin,
			v.Destination,
			v.Text,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export internal links as a CSV file
func (e *Exporter) ExportExternalLinks(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"目标页面",
		"锚文本",
	}); err != nil {
		return
	}

	lStream := e.repository.ExportExternalLinks(crawl)

	for v := range lStream {
		if err := w.Write([]string{
			v.Origin,
			v.Destination,
			v.Text,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all images as a CSV file
func (e *Exporter) ExportImages(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"图片 URL",
		"Alt 文本",
	}); err != nil {
		return
	}

	iStream := e.repository.ExportImages(crawl)

	for v := range iStream {
		if err := w.Write([]string{
			v.Origin,
			v.Image,
			v.Alt,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all scripts as a CSV file
func (e *Exporter) ExportScripts(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"脚本 URL",
	}); err != nil {
		return
	}

	sStream := e.repository.ExportScripts(crawl)

	for v := range sStream {
		if err := w.Write([]string{
			v.Origin,
			v.Script,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all CSS styles as a CSV file
func (e *Exporter) ExportStyles(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"样式 URL",
	}); err != nil {
		return
	}

	sStream := e.repository.ExportStyles(crawl)

	for v := range sStream {
		if err := w.Write([]string{
			v.Origin,
			v.Style,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all CSS styles as a CSV file
func (e *Exporter) ExportIframes(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"Iframe URL",
	}); err != nil {
		return
	}

	vStream := e.repository.ExportIframes(crawl)

	for v := range vStream {
		if err := w.Write([]string{
			v.Origin,
			v.Iframe,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all audio as a CSV file
func (e *Exporter) ExportAudios(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"音频 URL",
	}); err != nil {
		return
	}

	vStream := e.repository.ExportAudios(crawl)

	for v := range vStream {
		if err := w.Write([]string{
			v.Origin,
			v.Audio,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all video as a CSV file
func (e *Exporter) ExportVideos(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"视频 URL",
	}); err != nil {
		return
	}

	vStream := e.repository.ExportVideos(crawl)

	for v := range vStream {
		if err := w.Write([]string{
			v.Origin,
			v.Video,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all hreflangs as a CSV file
func (e *Exporter) ExportHreflangs(f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"来源页面",
		"来源语言",
		"Hreflang",
		"Hreflang 语言",
	}); err != nil {
		return
	}

	vStream := e.repository.ExportHreflangs(crawl)

	for v := range vStream {
		if err := w.Write([]string{
			v.Origin,
			v.OriginLang,
			v.Hreflang,
			v.HreflangLang,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// Export all issues as a CSV file. It includes the URL, issue type and priority
func (e *Exporter) ExportAllIssues(lang string, f io.Writer, crawl *models.Crawl) {
	w := csv.NewWriter(f)

	if err := w.Write([]string{
		"URL",
		"问题类型",
		"优先级",
	}); err != nil {
		return
	}

	vStream := e.repository.ExportIssues(crawl)

	for v := range vStream {
		priority := "警告"
		switch v.Priority {
		case Critical:
			priority = "严重"
		case Alert:
			priority = "提示"
		}

		if err := w.Write([]string{
			v.Url,
			e.translator.Trans(lang, v.Type),
			priority,
		}); err != nil {
			return
		}
	}

	w.Flush()
}

// ExportPageReports exports the pagereport data for all the pageReports that are received
// in the prStream channel. This export method is used to export all pageReports of crawl
// or only the pageReports with specific issues in a crawl.
func (e *Exporter) ExportPageReports(f io.Writer, prStream <-chan *models.PageReport) {
	writer := csv.NewWriter(f)
	if err := writer.Write([]string{
		"状态码",
		"URL",
		"重定向 URL",
		"内容类型",
		"Canonical",
		"语言",
		"标题",
		"标题长度",
		"描述",
		"描述长度",
		"Robots",
		"H1",
		"H2",
		"页面大小",
		"词数",
		"Depth",
		"TTFB",
	}); err != nil {
		return
	}

	for r := range prStream {
		if err := writer.Write([]string{
			fmt.Sprintf("%d", r.StatusCode),
			r.URL,
			r.RedirectURL,
			r.ContentType,
			r.Canonical,
			r.Lang,
			r.Title,
			fmt.Sprint(utf8.RuneCount([]byte(r.Title))),
			r.Description,
			fmt.Sprint(utf8.RuneCount([]byte(r.Description))),
			r.Robots,
			r.H1,
			r.H2,
			fmt.Sprintf("%.1f KB", e.byteToKByte(r.Size)),
			strconv.Itoa(r.Words),
			fmt.Sprintf("%d", r.Depth),
			fmt.Sprintf("%d ms", r.TTFB),
		}); err != nil {
			return
		}

		writer.Flush()
	}
}

// byteToKByte is a helper function to transform bytes to KBytes.
// It is used to format the pagereport size in the exported csv file.
func (e *Exporter) byteToKByte(b int64) float64 {
	v := b / (1 << 10)
	r := b % (1 << 10)

	return float64(v) + float64(r)/float64(1<<10)
}
