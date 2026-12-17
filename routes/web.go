package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accountcomments"
	"app/handlers/accountemails"
	"app/handlers/accountverifications"
	"app/handlers/admingroups"
	"app/handlers/adminsessions"
	"app/handlers/adminusers"
	"app/handlers/albumphotos"
	"app/handlers/albums"
	"app/handlers/authorposts"
	"app/handlers/categories"
	"app/handlers/commentmoderation"
	"app/handlers/comments"
	"app/handlers/connections"
	"app/handlers/crawledarticles"
	"app/handlers/crawlerimports"
	"app/handlers/crawlerruns"
	"app/handlers/crawlers"
	"app/handlers/crawlpreviews"
	"app/handlers/dashboard"
	"app/handlers/feeds"
	"app/handlers/galleries"
	"app/handlers/likes"
	"app/handlers/mailsettings"
	"app/handlers/memberposts"
	"app/handlers/members"
	"app/handlers/messageprivacy"
	"app/handlers/messagereads"
	"app/handlers/messagerecipients"
	"app/handlers/messages"
	"app/handlers/navigation"
	"app/handlers/navigationmenus"
	"app/handlers/navigationtargets"
	"app/handlers/pages"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/photofiles"
	"app/handlers/posts"
	"app/handlers/profiles"
	"app/handlers/publishedpages"
	"app/handlers/registrations"
	"app/handlers/robots"
	"app/handlers/sessions"
	"app/handlers/sitemaps"
	"app/handlers/sitesettings"
	"app/handlers/unreadmessages"
	"app/handlers/userblocks"
	"app/handlers/userfollows"
	"app/handlers/verification"
	"app/handlers/visitlogs"
	"app/support/accountmail"
	"app/support/adminaccess"
	"app/support/legacy"
	"app/support/visits"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", posts.Index).Name("home").Middleware(visits.Record{})
	route.Get("/admin/login", adminsessions.Create).Name("admin.login")
	route.Post("/admin/login", adminsessions.Store).Name("admin.login.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("admin.login"))
	route.Prefix("/admin").Name("admin.").Middleware(adminaccess.Required{}).Group(func(route *routing.Router) {
		route.Get("", dashboard.Index).Name("dashboard")
		route.Get("/crawlers", crawlers.Index).Name("crawlers.index")
		route.Get("/crawlers/create", crawlers.Create).Name("crawlers.create")
		route.Get("/crawlers/{source}", crawlers.Show).Name("crawlers.show")
		route.Post("/crawlers", crawlers.Store).Name("crawlers.store")
		route.Put("/crawlers/{source}", crawlers.Update).Name("crawlers.update")
		route.Delete("/crawlers/{source}", crawlers.Destroy).Name("crawlers.destroy")
		route.Post("/crawlers/{source}/previews", crawlpreviews.Store).Name("crawlpreviews.store").Middleware(middleware.ThrottlePerMinute(6).WithBucket("crawlers.preview"))
		route.Post("/crawlers/{source}/runs", crawlerruns.Store).Name("crawlerruns.store").Middleware(middleware.ThrottlePerMinute(6).WithBucket("crawlers.start"))
		route.Get("/crawlers/{source}/runs/{run}", crawlerruns.Show).Name("crawlerruns.show")
		route.Put("/crawlers/{source}/runs/{run}", crawlerruns.Update).Name("crawlerruns.update").Middleware(middleware.ThrottlePerMinute(10).WithBucket("crawlers.resume"))
		route.Delete("/crawlers/{source}/runs/{run}", crawlerruns.Destroy).Name("crawlerruns.destroy")
		route.Get("/crawlers/{source}/articles", crawledarticles.Index).Name("crawledarticles.index")
		route.Get("/crawlers/{source}/articles/{article}", crawledarticles.Show).Name("crawledarticles.show")
		route.Put("/crawlers/{source}/articles/{article}", crawledarticles.Update).Name("crawledarticles.update")
		route.Delete("/crawlers/{source}/articles/{article}", crawledarticles.Destroy).Name("crawledarticles.destroy")
		route.Post("/crawlers/{source}/articles/{article}/imports", crawlerimports.Store).Name("crawlerimports.store")
		route.Get("/albums", albums.Index).Name("albums.index")
		route.Get("/albums/create", albums.Create).Name("albums.create")
		route.Get("/albums/{album}", albums.Show).Name("albums.show")
		route.Post("/albums", albums.Store).Name("albums.store")
		route.Put("/albums/{album}", albums.Update).Name("albums.update")
		route.Delete("/albums/{album}", albums.Destroy).Name("albums.destroy")
		route.Post("/albums/{album}/photos", albumphotos.Store).Name("albumphotos.store").Limits(web.Limits{Uploads: 42 << 20}).Middleware(middleware.ThrottlePerMinute(20).WithBucket("photos.upload"))
		route.Get("/albums/{album}/photos/{photo}", albumphotos.Show).Name("albumphotos.show")
		route.Put("/albums/{album}/photos/{photo}", albumphotos.Update).Name("albumphotos.update")
		route.Delete("/albums/{album}/photos/{photo}", albumphotos.Destroy).Name("albumphotos.destroy")
		route.Post("/logout", adminsessions.Destroy).Name("logout")
		route.Get("/comments", commentmoderation.Index).Name("comments.index")
		route.Get("/visits", visitlogs.Index).Name("visits.index")
		route.Put("/comments/{comment}", commentmoderation.Update).Name("comments.update")
		route.Delete("/comments/{comment}", comments.Destroy).Name("comments.destroy")
		route.Get("/pages", pages.Index).Name("pages.index")
		route.Get("/pages/create", pages.Create).Name("pages.create")
		route.Get("/pages/{page}", pages.Show).Name("pages.show")
		route.Post("/pages", pages.Store).Name("pages.store")
		route.Put("/pages/{page}", pages.Update).Name("pages.update")
		route.Delete("/pages/{page}", pages.Destroy).Name("pages.destroy")
		route.Get("/posts", authorposts.Index).Name("posts.index")
		route.Get("/posts/create", posts.Create).Name("posts.create")
		route.Get("/posts/{post}/edit", posts.Edit).Name("posts.edit")
		route.Post("/posts", posts.Store).Name("posts.store")
		route.Put("/posts/{post}", posts.Update).Name("posts.update")
		route.Delete("/posts/{post}", posts.Destroy).Name("posts.destroy")
		route.Get("/categories", categories.Index).Name("categories.index")
		route.Post("/categories", categories.Store).Name("categories.store")
		route.Put("/categories/{category}", categories.Update).Name("categories.update")
		route.Delete("/categories/{category}", categories.Destroy).Name("categories.destroy")
		route.Get("/navigation-menus", navigationmenus.Index).Name("navigationmenus.index")
		route.Put("/navigation-menus/{menu}", navigationmenus.Update).Name("navigationmenus.update")
		route.Get("/navigation-targets", navigationtargets.Index).Name("navigationtargets.index")
		route.Get("/navigation/{navigation}", navigation.Show).Name("navigation.show")
		route.Get("/navigation", navigation.Index).Name("navigation.index")
		route.Post("/navigation", navigation.Store).Name("navigation.store")
		route.Put("/navigation/{navigation}", navigation.Update).Name("navigation.update")
		route.Delete("/navigation/{navigation}", navigation.Destroy).Name("navigation.destroy")
		route.Get("/settings/mail", mailsettings.Show).Name("mailsettings.show")
		route.Put("/settings/mail", mailsettings.Update).Name("mailsettings.update").Middleware(middleware.ThrottlePerMinute(5))
		route.Get("/settings", sitesettings.Edit).Name("settings.edit")
		route.Put("/settings", sitesettings.Update).Name("settings.update")
		route.Get("/groups", admingroups.Index).Name("groups.index")
		route.Post("/groups", admingroups.Store).Name("groups.store")
		route.Put("/groups/{group}", admingroups.Update).Name("groups.update")
		route.Delete("/groups/{group}", admingroups.Destroy).Name("groups.destroy")
		route.Get("/users", adminusers.Index).Name("users.index")
		route.Put("/users/{user}", adminusers.Update).Name("users.update")
		route.Get("/account", passwords.Edit).Name("account.edit")
		route.Put("/account/password", passwords.Update).Name("account.password.update").Middleware(middleware.ThrottlePerMinute(5))
	})
	route.Get("/feed.xml", feeds.Index).Name("feed")
	route.Get("/sitemap.xml", sitemaps.Index).Name("sitemaps.index")
	route.Get("/sitemap-pages.xml", sitemaps.Pages).Name("sitemaps.pages")
	route.Get("/sitemap-posts.xml", sitemaps.Show).Name("sitemaps.show")
	route.Get("/sitemap-content-pages.xml", sitemaps.ContentPages).Name("sitemaps.contentpages")
	route.Get("/robots.txt", robots.Index).Name("robots")
	route.Get(legacy.VerificationPath, verification.Update).Name("legacy.verification.verify").Middleware(middleware.ThrottlePerMinute(10).WithBucket("verification.verify"))
	route.Get("/email/verify", verification.Show).Name("verification.notice")
	route.Get("/email/verify/{id}/{hash}", verification.Update).Name("verification.verify").Middleware(middleware.ThrottlePerMinute(10).WithBucket("verification.verify"))
	route.Post("/email/verification-notification", verification.Store).Name("verification.send").Middleware(middleware.ThrottlePerMinute(5).WithBucket("verification.send"))
	route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
	route.Post("/forgot-password", passwordresetlinks.Store).Name("password.email").Middleware(middleware.ThrottlePerMinute(5).WithBucket("password.email"))
	route.Get("/reset-password/{token}", passwordresets.Show).Name("password.reset").Middleware(middleware.ThrottlePerMinute(10).WithBucket("password.check"))
	route.Post("/reset-password", passwordresets.Store).Name("password.update").Middleware(middleware.ThrottlePerMinute(5).WithBucket("password.reset"))
	route.Get("/login", sessions.Create).Name("login").Middleware(auth.RedirectIfAuthenticated{})

	site := route.Prefix("")
	site.Get("/albums", galleries.Index).Name("galleries.index").Middleware(visits.Record{})
	site.Get("/albums/{album}", galleries.Show).Name("galleries.show").Middleware(visits.Record{})
	site.Get("/media/photos/{photo}", photofiles.Show).Name("photofiles.show")
	site.Get("/pages/{page:slug}", publishedpages.Show).Name("pages.show")
	site.Get("/session", sessions.Show).Name("session.show")
	site.Get("/categories", categories.Index).Name("categories.index")
	site.Get("/navigation", navigation.Index).Name("navigation.index")
	site.Get("/register", registrations.Create).Name("register.create").Middleware(auth.RedirectIfAuthenticated{})
	site.Post("/register", registrations.Store).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("register.store")).Name("register.store")
	site.Post("/login", sessions.Store).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("login.store")).Name("login.store")

	site.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/account", profiles.Show).Name("account.show")
		route.Get("/account/connections", connections.Index).Name("connections.index")
		route.Get("/account/privacy", messageprivacy.Show).Name("messageprivacy.show")
		route.Put("/account/privacy", messageprivacy.Update).Name("messageprivacy.update").Middleware(middleware.ThrottlePerMinute(10))
		route.Get("/account/message-recipients/{user}", messagerecipients.Show).Name("messagerecipients.show").Middleware(middleware.ThrottlePerMinute(120))
		route.Post("/members/{user}/follow", userfollows.Store).Name("userfollows.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("connections.write"))
		route.Delete("/members/{user}/follow", userfollows.Destroy).Name("userfollows.destroy").Middleware(middleware.ThrottlePerMinute(30).WithBucket("connections.write"))
		route.Post("/members/{user}/block", userblocks.Store).Name("userblocks.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("blocks.write"))
		route.Delete("/members/{user}/block", userblocks.Destroy).Name("userblocks.destroy").Middleware(middleware.ThrottlePerMinute(30).WithBucket("blocks.write"))
		route.Get("/account/email/verification", accountverifications.Show).Name("account.verification.show")
		route.Post("/account/email/verification-notification", accountverifications.Store).Name("account.verification.store").Middleware(middleware.ThrottlePerMinute(5))
	})

	site.Middleware(auth.Authenticate{}, accountmail.RequireVerification{}).Group(func(route *routing.Router) {
		route.Get("/account/messages", messages.Index).Name("messages.index")
		route.Post("/account/messages", messages.Store).Name("messages.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("messages.send"))
		route.Get("/account/messages/{message}", messages.Show).Name("messages.show")
		route.Delete("/account/messages/{message}", messages.Destroy).Name("messages.destroy")
		route.Put("/account/messages/{message}/read", messagereads.Update).Name("messagereads.update")
		route.Post("/account/message-reads", messagereads.Store).Name("messagereads.store")
		route.Get("/account/unread-messages", unreadmessages.Index).Name("unreadmessages.index")
		route.Post("/posts/{post}/like", likes.Store).Name("postlikes.store").Middleware(middleware.ThrottlePerMinute(60).WithBucket("likes.write"))
		route.Delete("/posts/{post}/like", likes.Destroy).Name("postlikes.destroy").Middleware(middleware.ThrottlePerMinute(60).WithBucket("likes.write"))
		route.Post("/comments/{comment}/like", likes.Store).Name("commentlikes.store").Middleware(middleware.ThrottlePerMinute(60).WithBucket("likes.write"))
		route.Delete("/comments/{comment}/like", likes.Destroy).Name("commentlikes.destroy").Middleware(middleware.ThrottlePerMinute(60).WithBucket("likes.write"))

		route.Put("/account/profile", profiles.Update).Name("account.profile.update")
		route.Put("/account/email", accountemails.Update).Name("account.email.update").Middleware(middleware.ThrottlePerMinute(3).WithBucket("account.email"))
		route.Put("/account/password", passwords.Update).Name("account.password.update").Middleware(middleware.ThrottlePerMinute(5).WithBucket("account.password"))
		route.Get("/account/comments", accountcomments.Index).Name("account.comments.index")
		route.Post("/posts/{post}/comments", comments.Store).Name("comments.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("comments.write"))
		route.Put("/comments/{comment}", comments.Update).Name("comments.update").Middleware(middleware.ThrottlePerMinute(5).WithBucket("comments.write"))
		route.Delete("/comments/{comment}", comments.Destroy).Name("comments.destroy")
		route.Get("/manage", authorposts.Index).Name("authorposts.index")
		route.Get("/posts/create", posts.Create).Name("posts.create")
		route.Get("/posts/{post}/edit", posts.Edit).Name("posts.edit")
		route.Post("/posts", posts.Store).Name("posts.store")
		route.Put("/posts/{post}", posts.Update).Name("posts.update")
		route.Delete("/posts/{post}", posts.Destroy).Name("posts.destroy")
	})

	site.Post("/logout", sessions.Destroy).Name("logout").Middleware(auth.Authenticate{})
	site.Get("/members/{user}", members.Show).Name("members.show").Middleware(visits.Record{})
	site.Get("/members/{user}/posts", memberposts.Index).Name("members.posts.index")
	site.Get("/posts/{post}/comments", comments.Index).Name("comments.index")
	site.Get("/posts/{post}/like", likes.Show).Name("postlikes.show")
	site.Get("/comments/{comment}/like", likes.Show).Name("commentlikes.show")
	site.Get("/posts", posts.Index).Name("posts.index").Middleware(visits.Record{})
	site.Get("/posts/{post}", posts.Show).Name("posts.show").Middleware(visits.Record{})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
