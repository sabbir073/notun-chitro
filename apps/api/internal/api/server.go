package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sabbir073/notun-chitro/apps/api/internal/ai"
	"github.com/sabbir073/notun-chitro/apps/api/internal/auth"
	"github.com/sabbir073/notun-chitro/apps/api/internal/cache"
	"github.com/sabbir073/notun-chitro/apps/api/internal/config"
	"github.com/sabbir073/notun-chitro/apps/api/internal/httpx"
	"github.com/sabbir073/notun-chitro/apps/api/internal/media"
	"github.com/sabbir073/notun-chitro/apps/api/internal/settings"
)

type Server struct {
	Cfg      config.Config
	DB       *pgxpool.Pool
	Cache    *cache.Cache
	Settings *settings.Service
	Auth     *auth.Service
	Media    *media.Store
	AI       *ai.Client
	WPImport func(chi.Router) // receives stories from the old WordPress site
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(securityHeaders)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.DB.Ping(r.Context()); err != nil {
			httpx.JSON(w, 503, map[string]string{"status": "db down"})
			return
		}
		httpx.OK(w, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/public", s.publicRoutes)
		r.Route("/admin", s.adminRoutes)
		if s.WPImport != nil {
			r.With(noStore).Route("/public/wp-import", s.WPImport)
		}
	})
	return r
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// csrfGuard rejects cross-site state-changing requests to the admin API.
// The CMS always sends X-Requested-With; browsers can't add it cross-site
// without a CORS preflight, which this API never approves.
func csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Requested-With") == "" {
			httpx.Fail(w, httpx.Err(403, "CSRF যাচাই ব্যর্থ"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) adminRoutes(r chi.Router) {
	r.Use(noStore, csrfGuard)
	a := s.Auth

	r.Post("/auth/login", httpx.H(s.login))
	r.Group(func(r chi.Router) {
		r.Use(a.Middleware(true))
		r.Get("/auth/me", httpx.H(s.me))
		r.Post("/auth/logout", httpx.H(s.logout))
		r.Post("/auth/2fa/setup", httpx.H(s.totpSetup))
		r.Post("/auth/2fa/verify", httpx.H(s.totpVerify))
	})

	r.Group(func(r chi.Router) {
		r.Use(a.Middleware(false))
		r.Post("/auth/password", httpx.H(s.changePassword))
		r.Get("/dashboard", httpx.H(s.dashboard))
		r.Get("/lookups", httpx.H(s.lookups))

		// Articles
		r.Get("/articles", httpx.H(s.listArticles))
		r.With(auth.Require("article.create")).Post("/articles", httpx.H(s.createArticle))
		r.Get("/articles/{id}", httpx.H(s.getArticle))
		r.Put("/articles/{id}", httpx.H(s.updateArticle))
		r.Post("/articles/{id}/lock", httpx.H(s.lockArticle))
		r.Delete("/articles/{id}/lock", httpx.H(s.unlockArticle))
		r.Post("/articles/{id}/submit", httpx.H(s.submitArticle))
		r.With(auth.Require("article.publish")).Post("/articles/{id}/publish", httpx.H(s.publishArticle))
		r.With(auth.Require("article.delete")).Post("/articles/{id}/unpublish", httpx.H(s.unpublishArticle))
		r.With(auth.Require("article.delete")).Delete("/articles/{id}", httpx.H(s.trashArticle))
		r.Get("/articles/{id}/revisions", httpx.H(s.listRevisions))
		r.Post("/articles/{id}/revisions/{rev}/restore", httpx.H(s.restoreRevision))
		r.With(auth.Require("article.edit.any")).Post("/articles/{id}/corrections", httpx.H(s.addCorrection))
		r.Get("/articles/{id}/live", httpx.H(s.listLive))
		r.With(auth.Require("live.manage")).Post("/articles/{id}/live", httpx.H(s.addLive))
		r.With(auth.Require("live.manage")).Delete("/articles/{id}/live/{lid}", httpx.H(s.deleteLive))

		// Media
		r.Get("/media", httpx.H(s.listMedia))
		r.With(auth.Require("media.upload")).Post("/media", httpx.H(s.uploadMedia))
		r.With(auth.Require("media.upload")).Put("/media/{id}", httpx.H(s.updateMedia))
		r.With(auth.Require("media.manage")).Delete("/media/{id}", httpx.H(s.deleteMedia))

		// Structure: categories, menus, tags, pages, locations
		r.Get("/sections", httpx.H(s.listSections))
		r.With(auth.Require("section.manage")).Post("/sections", httpx.H(s.saveSection))
		r.With(auth.Require("section.manage")).Put("/sections/{id}", httpx.H(s.saveSection))
		r.With(auth.Require("section.manage")).Delete("/sections/{id}", httpx.H(s.deleteSection))
		r.With(auth.Require("section.manage")).Post("/sections/reorder", httpx.H(s.reorderSections))

		r.Get("/menus", httpx.H(s.listMenus))
		r.Get("/menus/{key}", httpx.H(s.getMenu))
		r.With(auth.Require("menu.manage")).Put("/menus/{key}", httpx.H(s.saveMenu))

		r.Get("/tags", httpx.H(s.listTags))
		r.With(auth.Require("tag.manage")).Post("/tags", httpx.H(s.saveTag))
		r.With(auth.Require("tag.manage")).Put("/tags/{id}", httpx.H(s.saveTag))
		r.With(auth.Require("tag.manage")).Delete("/tags/{id}", httpx.H(s.deleteTag))

		r.Get("/pages", httpx.H(s.listPages))
		r.With(auth.Require("page.manage")).Post("/pages", httpx.H(s.savePage))
		r.With(auth.Require("page.manage")).Put("/pages/{id}", httpx.H(s.savePage))
		r.With(auth.Require("page.manage")).Delete("/pages/{id}", httpx.H(s.deletePage))

		r.Get("/locations", httpx.H(s.adminLocations))

		// Homepage & breaking
		r.Get("/homepage", httpx.H(s.getHomepageAdmin))
		r.With(auth.Require("homepage.arrange")).Put("/homepage/slots", httpx.H(s.saveSlots))
		r.With(auth.Require("homepage.arrange")).Put("/homepage/blocks", httpx.H(s.saveBlocks))
		r.Get("/breaking", httpx.H(s.listBreaking))
		r.With(auth.Require("breaking.manage")).Post("/breaking", httpx.H(s.createBreaking))
		r.With(auth.Require("breaking.manage")).Put("/breaking/{id}", httpx.H(s.updateBreaking))
		r.With(auth.Require("breaking.manage")).Delete("/breaking/{id}", httpx.H(s.deleteBreaking))

		// Readers
		r.With(auth.Require("comment.moderate")).Get("/comments", httpx.H(s.listComments))
		r.With(auth.Require("comment.moderate")).Post("/comments/moderate", httpx.H(s.moderateComments))
		r.Get("/polls", httpx.H(s.listPolls))
		r.With(auth.Require("poll.manage")).Post("/polls", httpx.H(s.savePoll))
		r.With(auth.Require("poll.manage")).Put("/polls/{id}", httpx.H(s.savePoll))
		r.With(auth.Require("poll.manage")).Delete("/polls/{id}", httpx.H(s.deletePoll))

		// Business
		r.With(auth.Require("ads.manage")).Get("/ads", httpx.H(s.listAds))
		r.With(auth.Require("ads.manage")).Post("/ads", httpx.H(s.saveAd))
		r.With(auth.Require("ads.manage")).Put("/ads/{id}", httpx.H(s.saveAd))
		r.With(auth.Require("ads.manage")).Delete("/ads/{id}", httpx.H(s.deleteAd))
		r.Get("/ad-slots", httpx.H(s.adSlots))
		r.Get("/widgets", httpx.H(s.listWidgetData))
		r.With(auth.Require("widget.manage")).Put("/widgets/{key}", httpx.H(s.saveWidgetData))

		// Administration
		r.With(auth.Require("user.manage")).Get("/users", httpx.H(s.listUsers))
		r.With(auth.Require("user.manage")).Post("/users", httpx.H(s.saveUser))
		r.With(auth.Require("user.manage")).Put("/users/{id}", httpx.H(s.saveUser))
		r.With(auth.Require("user.manage")).Post("/users/{id}/reset-2fa", httpx.H(s.reset2FA))
		r.With(auth.Require("user.manage")).Get("/roles", httpx.H(s.listRoles))
		r.With(auth.Require("user.manage")).Post("/roles", httpx.H(s.saveRole))
		r.With(auth.Require("user.manage")).Put("/roles/{id}", httpx.H(s.saveRole))
		r.With(auth.Require("settings.manage")).Get("/settings", httpx.H(s.getSettings))
		r.With(auth.Require("settings.manage")).Put("/settings", httpx.H(s.putSettings))
		r.With(auth.Require("settings.manage")).Post("/settings/test/{service}", httpx.H(s.testIntegration))
		r.With(auth.Require("audit.view")).Get("/audit", httpx.H(s.listAudit))

		r.With(auth.Require("article.create")).Post("/ai/assist", httpx.H(s.aiAssist))
		r.With(auth.Require("widget.manage")).Post("/ai/brief", httpx.H(s.aiBrief))
		r.With(auth.Require("settings.manage")).Get("/ai/usage", httpx.H(s.aiUsage))
		r.With(auth.Require("analytics.view")).Get("/analytics", httpx.H(s.adminAnalytics))
		r.With(auth.Require("article.publish.breaking")).Get("/push", httpx.H(s.adminPush))
		r.With(auth.Require("article.publish.breaking")).Post("/push/send", httpx.H(s.adminPushSend))
		r.With(auth.Require("settings.manage")).Post("/push/keys", httpx.H(s.adminPushKeys))
		r.With(auth.Require("comment.moderate")).Get("/readers", httpx.H(s.adminReaders))
		r.With(auth.Require("user.manage")).Put("/readers/{id}", httpx.H(s.adminReaderSet))
	})
}

func (s *Server) publicRoutes(r chi.Router) {
	r.Get("/bootstrap", httpx.H(s.pubBootstrap))
	r.Get("/home", httpx.H(s.pubHome))
	r.Get("/latest", httpx.H(s.pubLatest))
	r.Get("/popular", httpx.H(s.pubPopular))
	r.Get("/sections/{slug}", httpx.H(s.pubSection))
	r.Get("/articles/{id}", httpx.H(s.pubArticle))
	r.Get("/articles/{id}/live", httpx.H(s.pubLive))
	r.Get("/articles/{id}/comments", httpx.H(s.pubComments))
	r.Post("/articles/{id}/comments", httpx.H(s.pubPostComment))
	r.Post("/articles/{id}/view", httpx.H(s.pubView))
	r.Get("/tags/{slug}", httpx.H(s.pubTag))
	r.Get("/search", httpx.H(s.pubSearch))
	r.Get("/locations", httpx.H(s.pubLocations))
	r.Get("/locations/{level}/{slug}", httpx.H(s.pubLocation))
	r.Get("/district-feed", httpx.H(s.pubDistrictFeed))
	r.Get("/pages/{slug}", httpx.H(s.pubPage))
	r.Get("/legacy", httpx.H(s.pubLegacy))
	r.Get("/widgets", httpx.H(s.pubWidgets))
	r.Get("/polls/{id}", httpx.H(s.pubPoll))
	r.Post("/polls/{id}/vote", httpx.H(s.pubVote))
	r.Get("/ads/{id}/click", s.pubAdClick)
	r.Get("/sitemap/news", httpx.H(s.pubSitemapNews))
	r.Get("/sitemap/articles", httpx.H(s.pubSitemapArticles))
	r.Get("/archive", httpx.H(s.pubArchive))
	r.Post("/articles/{id}/ask", httpx.H(s.pubAsk))
	r.Get("/articles/{id}/audio", httpx.H(s.pubAudio))
	r.Post("/events", httpx.H(s.pubEvents))
	r.Post("/push/subscribe", httpx.H(s.pubPushSubscribe))
	r.Post("/push/unsubscribe", httpx.H(s.pubPushUnsubscribe))
	r.Group(s.readerRoutes)
}
