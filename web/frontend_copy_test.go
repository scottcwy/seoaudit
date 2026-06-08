package web_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChineseCrawlCopyUsesPreferredTerms(t *testing.T) {
	content, err := os.ReadFile("../translations/translation.zh.yaml")
	if err != nil {
		t.Fatalf("read chinese translations: %v", err)
	}

	text := string(content)
	disallowed := []string{"爬行器", "爬行", "爬网"}
	for _, term := range disallowed {
		if strings.Contains(text, term) {
			t.Fatalf("translation.zh.yaml contains %q", term)
		}
	}
	if !strings.Contains(text, "LIVE_CRAWLING: 爬取进程") {
		t.Fatal("live crawl page title should be 爬取进程")
	}
	if strings.Contains(text, "LIVE_CRAWLING: 直播爬取") {
		t.Fatal("live crawl page title still uses 直播爬取")
	}
}

func TestChineseResultPagesAvoidMachineTranslatedSeoTerms(t *testing.T) {
	content, err := os.ReadFile("../translations/translation.zh.yaml")
	if err != nil {
		t.Fatalf("read chinese translations: %v", err)
	}

	text := string(content)
	disallowed := []string{
		"30 倍",
		"典范",
		"赫夫朗",
		"教资会",
		"身体",
		"风格",
		"链接汁",
		"SEO 权限",
		"氢2",
		"存档的回复",
		"图片替代",
		"不安全的形式",
		"高深度",
		"多语言参考",
		"具有相对 URL 的规范",
	}
	for _, term := range disallowed {
		if strings.Contains(text, term) {
			t.Fatalf("translation.zh.yaml contains machine-translated SEO term %q", term)
		}
	}

	expected := []string{
		"ERROR_30x: 返回 30x 状态码的 URL",
		"ERROR_40x: 返回 40x 状态码的 URL",
		"ERROR_50x: 返回 50x 状态码的 URL",
		"ERROR_CANONICALIZED_NON_CANONICAL: Canonical 指向非规范页面",
		"ERROR_EXTERNAL_WITHOUT_NOFOLLOW: 含外部 Follow 链接的页面",
		"ERROR_HREFLANG_RETURN: 缺少 hreflang 回链的页面",
		"ERROR_TIMEOUT: 请求超时",
		"H2: H2",
		"HREFLANG: hreflang",
		"BODY: 响应正文",
		"UGC: UGC",
		"EXPORT_VIEW_PAGE_TITLE: 导出",
	}
	for _, phrase := range expected {
		if !strings.Contains(text, phrase) {
			t.Fatalf("translation.zh.yaml missing expected result-page copy %q", phrase)
		}
	}
}

func TestCrawlProgressUsesHomeGreenToken(t *testing.T) {
	vars, err := os.ReadFile("css/vars.css")
	if err != nil {
		t.Fatalf("read vars css: %v", err)
	}
	progress, err := os.ReadFile("css/progress.css")
	if err != nil {
		t.Fatalf("read progress css: %v", err)
	}

	if !strings.Contains(string(vars), "--crawler-section-color: var(--secondary)") {
		t.Fatal("vars.css does not map the crawler color to the home green token")
	}
	if !strings.Contains(string(progress), "background: var(--crawler-section-color)") {
		t.Fatal("progress.css does not use the crawler color token for the progress bar")
	}
}

func TestFrontendUsesLocalNexaForEnglishText(t *testing.T) {
	for _, fontFile := range []string{
		"Nexa-Light.otf",
		"Nexa-Book.otf",
		"Nexa-Regular.otf",
		"Nexa-Bold.otf",
		"Nexa-XBold.otf",
	} {
		if _, err := os.Stat(filepath.Join("fonts", fontFile)); err != nil {
			t.Fatalf("local Nexa font %s is missing: %v", fontFile, err)
		}
	}

	fonts, err := os.ReadFile("css/fonts.css")
	if err != nil {
		t.Fatalf("read fonts css: %v", err)
	}
	vars, err := os.ReadFile("css/vars.css")
	if err != nil {
		t.Fatalf("read vars css: %v", err)
	}

	for _, required := range []string{
		"font-family: 'Nexa'",
		"Nexa-Light.otf",
		"Nexa-Book.otf",
		"Nexa-Regular.otf",
		"Nexa-Bold.otf",
		"Nexa-XBold.otf",
		"format('opentype')",
	} {
		if !strings.Contains(string(fonts), required) {
			t.Fatalf("fonts.css is missing %q", required)
		}
	}
	for _, stale := range []string{"Fira Code", "Raleway", "Nexa Slab"} {
		if strings.Contains(string(fonts), stale) || strings.Contains(string(vars), stale) {
			t.Fatalf("frontend CSS still references stale English font %q", stale)
		}
	}
	if strings.Contains(string(vars), "Space Mono") {
		t.Fatal("vars.css still references the previous font families")
	}
	if strings.Contains(string(fonts), "Geist Sans") || strings.Contains(string(vars), "Geist Sans") {
		t.Fatal("frontend CSS still references Geist Sans")
	}
	if !strings.Contains(string(vars), "--main-fontfamily: 'Nexa'") {
		t.Fatal("vars.css does not use Nexa as the main font")
	}
}

func TestFrontendUsesMorisawaUDShinGoForChineseFallback(t *testing.T) {
	for _, fontFile := range []string{
		"MorisawaUDShinGoSCGb4-R.otf",
		"MorisawaUDShinGoSCGb4-M.otf",
		"MorisawaUDShinGoSCGb4-DB.otf",
		"MorisawaUDShinGoSCGb4-B.otf",
	} {
		if _, err := os.Stat(filepath.Join("fonts", fontFile)); err != nil {
			t.Fatalf("local Morisawa font %s is missing: %v", fontFile, err)
		}
	}

	fonts, err := os.ReadFile("css/fonts.css")
	if err != nil {
		t.Fatalf("read fonts css: %v", err)
	}
	vars, err := os.ReadFile("css/vars.css")
	if err != nil {
		t.Fatalf("read vars css: %v", err)
	}
	makefile, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	dockerfile, err := os.ReadFile("../Dockerfile")
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}

	fontStack := "'Nexa', 'Morisawa UD Shin Go SC', system-ui, sans-serif"
	if !strings.Contains(string(vars), fontStack) {
		t.Fatal("vars.css does not use Nexa with Morisawa UD Shin Go SC fallback")
	}
	for _, required := range []string{
		"font-family: 'Morisawa UD Shin Go SC'",
		"MorisawaUDShinGoSCGb4-R.otf",
		"MorisawaUDShinGoSCGb4-M.otf",
		"MorisawaUDShinGoSCGb4-DB.otf",
		"MorisawaUDShinGoSCGb4-B.otf",
		"format('opentype')",
	} {
		if !strings.Contains(string(fonts), required) {
			t.Fatalf("fonts.css is missing %q", required)
		}
	}
	for _, stale := range []string{
		"BIZ UDGothic",
		"Morisawa UD Shin Go', 'A-OTF UD Shin Go Pr6N",
		"UD Shin Go', 'BIZ UDGothic",
	} {
		if strings.Contains(string(fonts), stale) || strings.Contains(string(vars), stale) {
			t.Fatalf("frontend font CSS still contains stale font reference %q", stale)
		}
	}
	if !strings.Contains(string(makefile), "--loader:.otf=file") {
		t.Fatal("Makefile frontend build does not bundle local OpenType fonts")
	}
	if !strings.Contains(string(dockerfile), "--loader:.otf=file") {
		t.Fatal("Dockerfile frontend build does not bundle local OpenType fonts")
	}
}
