package routes

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"seoaudit/internal/models"
	"seoaudit/internal/services"
)

type replayHandler struct {
	*services.Container
}

// proxyHandler handles the HTTP request for the archive replay page. It loads the data from the
// WACZ archive and writes it to the ResponseWriter. The original HTML body of the resposne is rewritten
// so further requests to the links and relevant urls are routed through the proxyHandler.
func (h *replayHandler) proxyHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := h.CookieSession.GetUser(r.Context())
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	pid, err := strconv.Atoi(r.URL.Query().Get("pid"))
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	pv, err := h.ProjectViewService.GetProjectView(pid, user.Id)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	isArchived := h.Container.ArchiveService.ArchiveExists(&pv.Project)
	if !isArchived {
		http.Error(w, "网页归档不存在", http.StatusNotFound)
		return
	}

	requestedURL := r.URL.Query().Get("url")
	if requestedURL == "" {
		http.Error(w, "缺少 URL 参数", http.StatusBadRequest)
		return
	}

	data := &struct {
		RequestedURL string
		ProjectView  *models.ProjectView
	}{
		ProjectView:  pv,
		RequestedURL: requestedURL,
	}

	record, err := h.Container.ArchiveService.ReadArchiveRecord(&pv.Project, requestedURL)
	if err != nil {
		http.Error(w, "请求的 URL 未归档", http.StatusNotFound)
		return
	}

	// Send the headers in the archived response
	for key, values := range record.Headers {
		switch strings.ToLower(key) {
		case "set-cookie",
			"strict-transport-security",
			"content-security-policy",
			"access-control-allow-origin",
			"x-frame-options":
			continue // Skip unsafe headers
		default:
			for _, v := range values {
				w.Header().Add(key, v)
			}
		}
	}

	// Avoid the browser cache
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	parsedRequestedURL, err := url.Parse(requestedURL)
	if err != nil {
		if _, writeErr := w.Write([]byte(record.Body)); writeErr != nil {
			return
		}
		return
	}

	// rewriteFunc is a function that rewrites URLs so they are proxied
	// through the replay proxy URL. This function is passed as a parameter
	// to the replay service rewrite methods and is used to rewrite the URLS
	// in the HTML and CSS files.
	rewriteFunc := func(urlStr string) string {
		if u, err := url.Parse(urlStr); err == nil {
			if !u.IsAbs() {
				u = parsedRequestedURL.ResolveReference(u)
			}

			if u.Scheme != "http" && u.Scheme != "https" {
				return urlStr
			}

			return fmt.Sprintf("/replay?pid=%d&url=%s", pv.Project.Id, u.String())
		}

		return urlStr
	}

	// If the requested URL is a CSS the URLs are rewritten and the resulting
	// content is sent to the client.
	contentType := record.Headers.Get("Content-Type")
	if strings.HasPrefix(strings.ToLower(contentType), "text/css") {
		rewrittenCSS := h.ReplayService.RewriteCSS(string(record.Body), rewriteFunc)

		if _, err := w.Write([]byte(rewrittenCSS)); err != nil {
			return
		}
		return
	}

	// If the requested URL is not HTML it is sent as it is in the archive
	// as it may be an image, a JS file or any other resource.
	isHTML := strings.HasPrefix(strings.ToLower(contentType), "text/html")
	if !isHTML {
		if _, err := w.Write([]byte(record.Body)); err != nil {
			return
		}
		return
	}

	// In case it is an HTML the links are rewritten so they go through the proxy.
	// Then the replay banner and replay scripts are rendered and injected into the HTML.
	rawBody := []byte(record.Body)
	rewrittenHTML, err := h.Container.ReplayService.RewriteHTML(rawBody, rewriteFunc)
	if err != nil {
		http.Error(w, "回放失败", http.StatusInternalServerError)
		return
	}

	lang := user.Lang

	eb := new(bytes.Buffer)
	h.Container.Renderer.RenderTemplate(eb, "replay_banner", data, lang)

	es := new(bytes.Buffer)
	h.Container.Renderer.RenderTemplate(es, "replay_scripts", data, lang)

	finalHTML, err := h.Container.ReplayService.InjectHTML(rewrittenHTML, es.String(), eb.String())
	if err != nil {
		http.Error(w, "回放失败", http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(finalHTML); err != nil {
		return
	}
}
