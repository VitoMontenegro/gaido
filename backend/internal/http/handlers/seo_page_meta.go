package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vitomonte/experts-tourister/internal/http/response"
)

const pageMetaCacheTTL = 60 * time.Second

// pageMetaResolveTimeout bounds the lookup, which outlives a disconnected client.
var pageMetaResolveTimeout = 10 * time.Second

const pageMetaCacheMax = 1024
const pageMetaMaxPath = 512

type pageMetaCacheEntry struct {
	payload map[string]any
	expires time.Time
}

var pageMetaCache = struct {
	sync.Mutex
	items map[string]pageMetaCacheEntry
}{items: map[string]pageMetaCacheEntry{}}

func resetPageMetaCache() {
	pageMetaCache.Lock()
	pageMetaCache.items = map[string]pageMetaCacheEntry{}
	pageMetaCache.Unlock()
}

func pageMetaCacheGet(key string) (map[string]any, bool) {
	pageMetaCache.Lock()
	defer pageMetaCache.Unlock()
	entry, ok := pageMetaCache.items[key]
	if !ok || time.Now().After(entry.expires) {
		if ok {
			delete(pageMetaCache.items, key)
		}
		return nil, false
	}
	return entry.payload, true
}

func pageMetaCacheSet(key string, payload map[string]any) {
	pageMetaCache.Lock()
	defer pageMetaCache.Unlock()
	now := time.Now()
	if len(pageMetaCache.items) >= pageMetaCacheMax {
		for k, entry := range pageMetaCache.items {
			if now.After(entry.expires) {
				delete(pageMetaCache.items, k)
			}
		}
	}
	if _, exists := pageMetaCache.items[key]; !exists && len(pageMetaCache.items) >= pageMetaCacheMax {
		for k, entry := range pageMetaCache.items {
			found, _ := entry.payload["found"].(bool)
			if !found {
				delete(pageMetaCache.items, k)
				break
			}
		}
	}
	if _, exists := pageMetaCache.items[key]; !exists && len(pageMetaCache.items) >= pageMetaCacheMax {
		return
	}
	pageMetaCache.items[key] = pageMetaCacheEntry{payload: payload, expires: now.Add(pageMetaCacheTTL)}
}

func allowedPageMetaHost(host string) string {
	switch normalizeHost(host) {
	case "gaido-ua.com", "www.gaido-ua.com", "staging.gaido-ua.com", "localhost", "127.0.0.1",
		"svit.gaido-ua.com", "servis.gaido-ua.com", "vezu.gaido-ua.com":
		return normalizeHost(host)
	default:
		return "gaido-ua.com"
	}
}

func normalizePageMetaPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if len(path) > pageMetaMaxPath {
		path = path[:pageMetaMaxPath]
	}
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		return "/"
	}
	return path
}

func unknownPageMeta() map[string]any {
	return map[string]any{
		"title":       "Gaido UA",
		"description": "Для українців — від українців",
		"no_index":    true,
		"found":       false,
		"json_ld":     []string{},
	}
}

// GetSpaPageMetaJSON exposes ResolveSpaPageMeta for Next.js SSR.
// GET /api/v1/seo/page-meta?path=/svit/excursion/foo&host=gaido-ua.com
func (h *Handlers) GetSpaPageMetaJSON(w http.ResponseWriter, r *http.Request) {
	path := normalizePageMetaPath(r.URL.Query().Get("path"))
	host := r.URL.Query().Get("host")
	if host == "" {
		host = r.Host
	}
	host = allowedPageMetaHost(host)
	key := host + "\n" + path

	live := isVacancyPath(path) || isForumPath(path)
	// Головну кешуємо за номером опублікованої версії: публікацію видно одразу,
	// а Next і браузер не тримають стару копію.
	home := isPortalHome(host, path)
	if home && h.HomePage != nil {
		if v, err := h.HomePage.Published(r.Context()); err != nil {
			live = true
		} else if v != nil {
			key += "\n" + strconv.FormatInt(v.ID, 10) + ":" + strconv.Itoa(v.Revision)
		}
	}
	if live || home {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=60")
	}
	if payload, ok := pageMetaCacheGet(key); ok {
		if !h.Cfg.SiteIndexable {
			payload["no_index"] = true
		}
		response.JSON(w, r, http.StatusOK, payload)
		return
	}

	// The result is shared through the cache, so a client that disconnects must not
	// cancel the queries: resolvers would report the page as missing for everyone.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), pageMetaResolveTimeout)
	defer cancel()
	meta := h.ResolveSpaPageMeta(ctx, host, path)
	if ctx.Err() != nil {
		// Timed out: meta may be nil or incomplete. Do not cache it anywhere.
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Retry-After", "5")
		response.JSON(w, r, http.StatusServiceUnavailable, unknownPageMeta())
		return
	}
	var payload map[string]any
	if meta == nil {
		payload = unknownPageMeta()
	} else {
		payload = map[string]any{
			"title":               meta.Title,
			"description":         meta.Description,
			"canonical":           meta.Canonical,
			"og_image":            meta.OgImage,
			"no_index":            meta.NoIndex,
			"large_image_preview": meta.LargeImagePreview,
			"json_ld":             meta.JsonLd,
			"crawl_body":          meta.CrawlBody,
			"found":               true,
		}
	}
	if !h.Cfg.SiteIndexable {
		payload["no_index"] = true
	}
	if !live {
		pageMetaCacheSet(key, payload)
	}
	response.JSON(w, r, http.StatusOK, payload)
}
