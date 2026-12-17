package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
)

func TestCommunityAccessAndInputWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	for _, path := range []string{"/account", "/account/comments"} {
		client.GetJSON(path).AssertUnauthorized()
		client.Get(path).AssertRedirect("/login")
	}
	for _, path := range []string{"/posts/1/comments"} {
		client.PostJSON(path, map[string]any{"body": "评论"}).AssertUnauthorized()
	}
	unverified := client.ActingAs(&models.User{ID: 11, IsAdmin: true})
	unverified.GetJSON("/account/email/verification").AssertOK().AssertJSONPath("verified", false)
	unverified.GetJSON("/account/email/verification").AssertOK().AssertJSONPath("verification_required", true)
	unverified.PostJSON("/posts/1/comments", map[string]any{"body": "评论"}).AssertForbidden()
	unverified.GetJSON("/admin/comments").AssertForbidden()
	unverified.Get("/admin").AssertRedirect("/email/verify")
	now := time.Now()
	verified := client.ActingAs(&models.User{ID: 11, EmailVerifiedAt: &now})
	verified.PostJSON("/posts/1/comments", map[string]any{"body": ""}).AssertUnprocessable().AssertInvalid("body")
	verified.PostJSON("/posts/1/comments", map[string]any{"body": "a\x00b"}).AssertUnprocessable().AssertInvalid("body")
	verified.PutJSON("/comments/1", map[string]any{"body": "评论"}).AssertUnprocessable().AssertInvalid("version")
	verified.DeleteJSON("/comments/1", map[string]any{}).AssertUnprocessable().AssertInvalid("version")
	verified.GetJSON("/admin/comments").AssertForbidden()
	verified.PutJSON("/account/profile", map[string]any{"name": "读者", "avatar_url": "javascript:alert(1)", "version": 1}).AssertUnprocessable().AssertInvalid("avatar_url")
	verified.PutJSON("/account/profile", map[string]any{"name": "读者", "website": "https://user:pass@example.com", "version": 1}).AssertUnprocessable().AssertInvalid("website")
	client.PostJSON("/email/verification-notification", map[string]any{"email": "invalid"}).AssertUnprocessable().AssertInvalid("email")
	client.PostJSON("/forgot-password", map[string]any{"email": "invalid"}).AssertUnprocessable().AssertInvalid("email")
	client.PostJSON("/reset-password", map[string]any{}).AssertUnprocessable().AssertInvalid("email", "token", "password")
	client.GetJSON("/email/verify/1/invalid?signature=invalid").AssertForbidden()
	client.GetJSON("/email/verify").AssertOK().AssertHeader("Cache-Control", "private, no-store").AssertHeader("Referrer-Policy", "no-referrer")
	admin := client.ActingAs(&models.User{ID: 12, IsAdmin: true, EmailVerifiedAt: &now})
	admin.PutJSON("/admin/comments/1", map[string]any{"status": "unknown", "version": 1}).AssertUnprocessable().AssertInvalid("status")
}

func TestUnverifiedAccountsCannotLoginUntilGuestEmailVerification(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified), func(user *models.User) { user.IsAdmin = true })
	login := map[string]any{"email": user.Email, "password": "password"}
	client.PostJSON("/login", login).AssertUnprocessable().AssertInvalid("email").AssertGuest()
	client.PostJSON("/admin/login", login).AssertUnprocessable().AssertInvalid("email").AssertGuest()
	client.PostJSON("/email/verification-notification", map[string]any{"email": strings.ToUpper(user.Email)}).AssertOK()
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification messages", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertRedirect("/login").AssertGuest()
	client.GetJSON(link.RequestURI()).AssertOK().AssertGuest()
	client.PostJSON("/login", login).AssertOK().AssertAuthenticatedAs(&user)
}

func TestVerificationLinksRejectChangedEmailTamperingAndExpiry(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	client.PostJSON("/email/verification-notification", map[string]any{"email": user.Email}).AssertOK()
	sent := emails.Queued[auth.VerificationEmail]()
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.GetJSON(link.RequestURI() + "&changed=1").AssertForbidden()
	if err := model.Update(client.Context(), &user, db.Values{"email": "changed@example.com"}); err != nil {
		t.Fatal(err)
	}
	client.GetJSON(link.RequestURI()).AssertForbidden()
	client.PostJSON("/email/verification-notification", map[string]any{"email": user.Email}).AssertOK()
	sent = emails.Queued[auth.VerificationEmail]()
	if len(sent) != 2 {
		t.Fatalf("queued %d verification messages", len(sent))
	}
	link, err = url.Parse(sent[1].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(61 * time.Minute)
	client.GetJSON(link.RequestURI()).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestVerificationResendDoesNotRevealAccountsAndHasEmailCooldown(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	verified := client.Create(factories.User)
	message := "如果该邮箱对应尚未验证的账号，我们已发送验证邮件，请检查收件箱和垃圾邮件。"
	for _, email := range []string{"missing@example.com", verified.Email, user.Email} {
		client.PostJSON("/email/verification-notification", map[string]any{"email": email}).AssertOK().AssertJSONPath("message", message)
	}
	if count := len(emails.Queued[auth.VerificationEmail]()); count != 1 {
		t.Fatalf("queued %d verification messages, want one", count)
	}
	client.PostJSON("/email/verification-notification", map[string]any{"email": strings.ToUpper(user.Email)}).AssertTooManyRequests()
	if count := len(emails.Queued[auth.VerificationEmail]()); count != 1 {
		t.Fatalf("queued %d verification messages, want one", count)
	}
}

func TestCommentsRequireModerationAndHideRejectedThreads(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	adminUser := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	post := client.Create(factories.Post.For("user", author))
	writer, admin := client.ActingAs(&author), client.ActingAs(&adminUser)
	path := fmt.Sprintf("/posts/%d/comments", post.ID)
	root := writer.PostJSON(path, map[string]any{"body": "第一条评论"}).AssertCreated().AssertJSONPath("status", models.CommentPending).JSON[models.CommentView]()
	client.GetJSON(path).AssertOK().AssertJSONPath("total", 0)
	client.GetJSON(fmt.Sprintf("/posts/%d", post.ID)).AssertOK().AssertJSONPath("comments_count", 0)
	writer.GetJSON("/account/comments?status=pending").AssertOK().AssertJSONPath("total", 1)
	admin.GetJSON("/admin/comments?status=pending").AssertOK().AssertJSONPath("total", 1)
	rootPath := fmt.Sprintf("/admin/comments/%d", root.ID)
	admin.PutJSON(rootPath, map[string]any{"status": models.CommentApproved, "version": root.Version}).AssertOK().AssertJSONPath("version", 2)
	client.GetJSON(path).AssertOK().AssertJSONPath("total", 1).AssertJSONMissingPath("data.0.author.email").AssertJSONMissingPath("data.0.user").AssertJSONMissingPath("data.0.password")
	reply := writer.PostJSON(path, map[string]any{"body": "回复", "parent_id": root.ID}).AssertCreated().JSON[models.CommentView]()
	admin.PutJSON(fmt.Sprintf("/admin/comments/%d", reply.ID), map[string]any{"status": models.CommentApproved, "version": reply.Version}).AssertOK()
	client.GetJSON(path).AssertOK().AssertJSONPath("total", 2)
	client.GetJSON(fmt.Sprintf("/posts/%d", post.ID)).AssertOK().AssertJSONPath("comments_count", 2)
	admin.PutJSON(rootPath, map[string]any{"status": models.CommentRejected, "version": 2}).AssertOK()
	client.GetJSON(path).AssertOK().AssertJSONPath("total", 0)
	client.GetJSON(fmt.Sprintf("/posts/%d", post.ID)).AssertOK().AssertJSONPath("comments_count", 0)
	admin.PutJSON(rootPath, map[string]any{"status": models.CommentApproved, "version": 2}).AssertConflict()
	client.AssertDatabaseHas("comments", db.Values{"id": root.ID, "status": models.CommentRejected, "version": 3})
}

func TestCommentRepliesRejectOtherPostsPendingParentsAndNestedReplies(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	otherPost := client.Create(factories.Post.For("user", user))
	root := client.Create(factories.Comment.For("post", post).For("user", user), func(comment *models.Comment) { comment.Status = models.CommentApproved })
	pending := client.Create(factories.Comment.For("post", post).For("user", user))
	reply := client.Create(factories.Comment.For("post", post).For("user", user), func(comment *models.Comment) { comment.Status = models.CommentApproved; comment.ParentID = &root.ID })
	writer := client.ActingAs(&user)
	writer.PostJSON(fmt.Sprintf("/posts/%d/comments", otherPost.ID), map[string]any{"body": "跨文章回复", "parent_id": root.ID}).AssertUnprocessable().AssertInvalid("parent_id")
	for _, id := range []int64{pending.ID, reply.ID} {
		writer.PostJSON(fmt.Sprintf("/posts/%d/comments", post.ID), map[string]any{"body": "无效回复", "parent_id": id}).AssertUnprocessable().AssertInvalid("parent_id")
	}
	client.AssertDatabaseCount("comments", 3)
}

func TestCommentOwnershipVersionsReapprovalAndRemoval(t *testing.T) {
	client := tests.New(t)
	user, other := client.Create(factories.User), client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	comment := client.Create(factories.Comment.For("post", post).For("user", user), func(comment *models.Comment) { comment.Status = models.CommentApproved })
	path := fmt.Sprintf("/comments/%d", comment.ID)
	input := map[string]any{"body": "修改后的评论", "version": comment.Version}
	client.ActingAs(&other).PutJSON(path, input).AssertForbidden()
	client.ActingAs(&other).DeleteJSON(path, map[string]any{"version": comment.Version}).AssertForbidden()
	writer := client.ActingAs(&user)
	writer.PutJSON(path, input).AssertOK().AssertJSONPath("status", models.CommentPending).AssertJSONPath("version", 2)
	writer.PutJSON(path, input).AssertConflict()
	client.GetJSON(fmt.Sprintf("/posts/%d/comments", post.ID)).AssertOK().AssertJSONPath("total", 0)
	writer.DeleteJSON(path, map[string]any{"version": 1}).AssertConflict()
	writer.DeleteJSON(path, map[string]any{"version": 2}).AssertNoContent()
	writer.PutJSON(path, map[string]any{"body": "试图恢复", "version": 3}).AssertForbidden()
	client.AssertDatabaseHas("comments", db.Values{"id": comment.ID, "body": "", "version": 3})
	writer.GetJSON("/account/comments").AssertOK().AssertJSONPath("total", 0)
}

func TestRemovingApprovedCommentsKeepsRepliesAndClearsText(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	root := client.Create(factories.Comment.For("post", post).For("user", user), func(comment *models.Comment) {
		comment.Status = models.CommentApproved
		comment.Body = "需要删除的正文"
	})
	reply := client.Create(factories.Comment.For("post", post).For("user", other), func(comment *models.Comment) { comment.Status = models.CommentApproved; comment.ParentID = &root.ID })
	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/comments/%d", root.ID), map[string]any{"version": root.Version}).AssertNoContent()
	client.GetJSON(fmt.Sprintf("/posts/%d/comments", post.ID)).AssertOK().AssertJSONPath("total", 2).AssertJSONPath("data.0.body", "").AssertJSONPath("data.1.id", reply.ID).AssertDontSee("需要删除的正文")
}

func TestCommentSwitchesAndDraftsPreventNewCommentsButAllowRemoval(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	comment := client.Create(factories.Comment.For("post", post).For("user", user))
	settings, err := model.Find[models.SiteSetting](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &settings, db.Values{"comments_enabled": false}); err != nil {
		t.Fatal(err)
	}
	writer := client.ActingAs(&user)
	path := fmt.Sprintf("/posts/%d/comments", post.ID)
	writer.PostJSON(path, map[string]any{"body": "关闭评论"}).AssertForbidden()
	commentPath := fmt.Sprintf("/comments/%d", comment.ID)
	writer.PutJSON(commentPath, map[string]any{"body": "关闭后编辑", "version": comment.Version}).AssertForbidden()
	writer.DeleteJSON(commentPath, map[string]any{"version": comment.Version}).AssertNoContent()
	if err := model.Update(client.Context(), &settings, db.Values{"comments_enabled": true, "comments_require_approval": false}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &post, db.Values{"comments_enabled": false}); err != nil {
		t.Fatal(err)
	}
	writer.PostJSON(path, map[string]any{"body": "单篇关闭"}).AssertForbidden()
	if err := model.Update(client.Context(), &post, db.Values{"comments_enabled": true, "status": models.PostDraft}); err != nil {
		t.Fatal(err)
	}
	writer.PostJSON(path, map[string]any{"body": "草稿评论"}).AssertNotFound()
	if err := model.Update(client.Context(), &post, db.Values{"status": models.PostPublished}); err != nil {
		t.Fatal(err)
	}
	writer.PostJSON(path, map[string]any{"body": "无需审核"}).AssertCreated().AssertJSONPath("status", models.CommentApproved)
}

func TestAccountProfileOptimisticWritesAndPublicMemberPrivacy(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	writer := client.ActingAs(&user)
	writer.GetJSON("/manage").AssertOK().AssertJSONPath("stats.all", 0)
	writer.GetJSON("/account").AssertOK().AssertJSONPath("user.email", user.Email).AssertJSONMissingPath("user.password").AssertJSONMissingPath("user.remember_token")
	form := map[string]any{"name": "新的昵称", "bio": "个人简介", "avatar_url": "https://example.com/me.png", "website": "https://example.com", "version": user.ProfileVersion, "is_admin": true, "email": "ignored@example.com"}
	writer.PutJSON("/account/profile", form).AssertOK().AssertJSONPath("user.profile_version", 2).AssertJSONPath("user.email", user.Email).AssertJSONPath("user.is_admin", false)
	writer.PutJSON("/account/profile", form).AssertConflict()
	client.GetJSON(fmt.Sprintf("/members/%d", user.ID)).AssertOK().AssertJSONPath("member.name", "新的昵称").AssertJSONMissingPath("member.email").AssertJSONMissingPath("member.email_verified_at").AssertJSONMissingPath("member.is_admin").AssertJSONMissingPath("member.password")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": false, "email": user.Email})
}

func TestEmailChangesRequirePasswordAndReverification(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	writer := client.ActingAs(&user)
	form := map[string]any{"email": "changed@example.com", "current_password": "wrong", "version": user.ProfileVersion}
	writer.PutJSON("/account/email", form).AssertUnprocessable().AssertInvalid("current_password")
	form["email"], form["current_password"] = other.Email, "password"
	writer.PutJSON("/account/email", form).AssertUnprocessable().AssertInvalid("email")
	form["email"], form["version"] = "changed@example.com", user.ProfileVersion+1
	writer.PutJSON("/account/email", form).AssertConflict()
	client.Travel(time.Minute)
	form["version"] = user.ProfileVersion
	writer.PutJSON("/account/email", form).AssertOK().AssertJSONPath("verification_required", true).AssertGuest()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "changed@example.com", "email_verified_at": nil, "profile_version": user.ProfileVersion + 1})
	client.PostJSON("/login", map[string]any{"email": "changed@example.com", "password": "password"}).AssertUnprocessable().AssertGuest()
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d emails", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.GetJSON(link.RequestURI()).AssertOK().AssertGuest()
	client.PostJSON("/login", map[string]any{"email": "changed@example.com", "password": "password"}).AssertOK().AssertAuthenticatedAs(&user)
}

func TestPasswordResetIsSingleUseAndDoesNotVerifyEmailOrLogin(t *testing.T) {
	client := tests.New(t)
	configureTestMail(t, client, true)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	client.PostJSON("/forgot-password", map[string]any{"email": strings.ToUpper(user.Email)}).AssertOK()
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.GetJSON(link.RequestURI()).AssertOK().AssertHeader("Referrer-Policy", "no-referrer")
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	form := map[string]any{"email": user.Email, "token": token, "password": "new-password", "password_confirmation": "different"}
	client.PostJSON("/reset-password", form).AssertUnprocessable().AssertInvalid("password")
	form["password_confirmation"] = "new-password"
	client.PostJSON("/reset-password", form).AssertOK().AssertGuest()
	client.PostJSON("/reset-password", form).AssertUnprocessable().AssertInvalid("email")
	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "new-password"}).AssertUnprocessable().AssertGuest()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestArticlesCanExplicitlyDisableCommentsOnCreation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	writer := client.ActingAs(&user)
	post := writer.PostJSON("/posts", map[string]any{"title": "关闭讨论", "body": "正文", "comments_enabled": false}).AssertCreated().AssertJSONPath("comments_enabled", false).JSON[models.Post]()
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "comments_enabled": false})
	writer.PostJSON(fmt.Sprintf("/posts/%d/comments", post.ID), map[string]any{"body": "不应允许评论"}).AssertForbidden()
}

func TestCommunityGuestScreensWithoutDatabase(t *testing.T) {
	client := newSiteGuest(t)
	client.Get("/email/verify").AssertOK().AssertInertia("Auth/VerifyEmail").AssertTitle("验证邮箱 · 日常随笔")
	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword").AssertTitle("找回密码 · 日常随笔")
	client.GetJSON("/email/verify").AssertOK().AssertJSONPath("resend_url", "/email/verification-notification")
	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"invalid"}}).AssertRedirect("/forgot-password").AssertInvalid("email")
}

func TestCommunityPagesRenderForVerifiedMembers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For("user", user))
	comment := client.Create(factories.Comment.For("user", user).For("post", post))
	member := client.ActingAs(&user)
	member.Get("/account").AssertOK().AssertInertia("Account/Index").AssertProp("user.id", user.ID)
	member.Get("/account/comments").AssertOK().AssertInertia("Account/Comments").AssertProp("comments.total", 1)
	member.Get(fmt.Sprintf("/members/%d", user.ID)).AssertOK().AssertInertia("Members/Show").AssertProp("member.id", user.ID)
	member.From("/account").Put("/account/profile", url.Values{"name": {"更新昵称"}, "version": {"1"}}).AssertRedirect("/account")
	member.Get("/account").AssertOK().AssertInertia("Account/Index").AssertProp("user.name", "更新昵称").AssertProp("user.profile_version", 2)
	member.From("/account").Put("/account/profile", url.Values{"name": {"过期修改"}, "version": {"1"}}).AssertRedirect("/account").AssertInvalid("version")
	member.From("/account/comments").Put(fmt.Sprintf("/comments/%d", comment.ID), url.Values{"body": {"更新评论"}, "version": {"1"}}).AssertRedirect("/account/comments")
	admin := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	client.ActingAs(&admin).Get("/admin/comments").AssertOK().AssertInertia("Admin/Comments")
}
