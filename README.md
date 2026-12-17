# 日常随笔 Site

基于 Laravel for Go、Inertia 和 React 的站点应用。

支持富文本编辑（标题、列表、引用、代码块、链接、网络图片）、草稿和发布、作者文章管理、分类筛选、标题与摘要搜索、本地草稿备份、文章目录、相关文章和 RSS 订阅。富文本在服务端清洗，旧纯文本文章按原格式安全显示。文章更新和删除使用事务与行锁；更新要求版本号，网页删除也会检查版本。

## 运行

当前项目使用 PostgreSQL，请先确认 `.env` 的数据库连接。新增的 `2026_12_16_000001_add_post_publishing_fields` 和 `2026_12_16_000002_add_post_seo_fields` 迁移需要手动执行；分类和导航新增的 `000003` 至 `000006` 迁移也需要执行。独立后台另有 `2026_12_17_000000_create_blog_settings_table` 和 `2026_12_17_000001_add_user_admin_version` 两个迁移，分别建立站点设置与用户权限版本字段。发布字段迁移会保留原正文，将已有文章标记为已发布并补齐首次发布时间；SEO 迁移增加标题、描述和禁止收录字段，旧文章默认允许收录并使用原标题、摘要。

```powershell
go run . migrate
npm run build
go run .
```

打开 `http://localhost:8000`。如果 8000 端口被其他项目占用，可使用 `go run . serve --host=127.0.0.1 --port=8001`，然后访问 `http://127.0.0.1:8001/admin/login`；长期使用该端口时同步调整 APP_URL。登录后，“我的文章”入口为 `/manage`；RSS 地址为 `/feed.xml`。修改前端时，另开终端运行 `npm run dev:vite`。

本地备份仅保存在当前浏览器、当前用户的存储空间里，恢复前会提示，不会自动发布。图片当前通过完整的 HTTP/HTTPS 地址插入。

## 独立管理后台

后台登录入口：`http://localhost:8000/admin/login`，控制台为 `/admin`。前台页脚有“后台管理”入口；登录管理员账号后，顶部也会显示“管理后台”。前后台共用用户账号和会话，管理员角色由后端验证，普通注册用户不能访问后台。

第一次使用时，先手动执行迁移，再在 `/register` 注册账号。登录后通过 `/session` 查看真实用户 ID，运行 `go run . admin:access 123` 授予权限（将 123 替换为你的用户 ID），然后通过后台登录页登录。没有默认管理员或硬编码密码。已经拥有管理员权限的账号可以直接登录。

后台已接入：

- 控制台：文章、草稿、已发布、用户和评论统计，待审核评论与管理快捷入口。
- 文章管理：全站作者文章的搜索、状态和分类筛选、分页、富文本新建/编辑、草稿/发布、预览、删除和单篇 SEO。
- 分类管理：创建、改名、描述、排序、显示开关、引用保护与文章数量。
- 导航管理：顶部/底部位置、普通链接/分类链接、排序、启停及新窗口开关。
- 站点设置：站点名称、描述、默认分享图、页脚文字、搜索收录、注册及全站评论和评论审核开关。
- 用户管理：按姓名或邮箱搜索、分页、授予/撤销管理员权限；必须验证当前管理员密码，禁止修改自己的角色。
- 评论管理：按正文、状态和文章筛选、分页、审核与删除，处理版本冲突。
- 账号安全：验证旧密码后修改密码，其他设备会话失效，支持邮件找回密码，安全退出后台。

后台表单发生版本冲突时保留当前输入，成功保存后同步服务器版本；提交中禁止重复编辑。后台请求禁止缓存和搜索收录，Inertia 历史记录加密。文章、分类、导航、站点设置和权限更新均使用版本校验；关联写入采用事务与必要的行锁。权限变更在事务中重新核验操作者角色，并与控制台授权命令使用同一个锁，避免并发撤权留下没有管理权限的操作。

`/admin/categories` 和 `/admin/navigation` 的写操作支持 Inertia 表单，原有 `/admin/...` JSON 接口继续可用。关闭搜索收录将停用站点地图；关闭注册同时限制注册页面和提交接口，注册最终写入前也会锁定设置重新核验。

文章富文本编辑器仍使用网络图片地址；相册已支持本地图片上传和前台展示，独立内容页面也已实现。标签和操作审计日志尚未实现。

## 站点地图与 SEO

站点地图入口为 `/sitemap.xml`，动态输出 sitemap 索引，包含首页地图 `/sitemap-pages.xml` 和文章分段地图 `/sitemap-posts.xml?page=1` 等，地图文件均位于站点根路径。每个文章分段覆盖 1000 个文章 ID，只读取已发布且 `seo_noindex=false` 的文章链接与更新时间；草稿、撤下和禁止收录的文章会在下一次请求中消失，无需手动重新生成文件或定时任务。`/robots.txt` 自动声明站点地图地址。RSS 同样排除禁止收录的文章。

在 `.env` 设置站点默认 SEO，修改后重启应用：

```dotenv
APP_URL=https://site.example.com
SITE_NAME="我的站点"
SITE_DESCRIPTION="分享技术与生活。"
SITE_SEO_IMAGE=https://site.example.com/images/share.jpg
SITE_INDEXABLE=true
```

`APP_URL` 必须是完整的 HTTP/HTTPS 站点根地址，不能包含账号、子路径、查询参数或片段；canonical、分享地址、RSS 和站点地图均使用此地址。`SITE_SEO_IMAGE` 可留空，有值时必须是完整的 HTTP/HTTPS 图片地址。`SITE_NAME` 作为首次配置前的默认站点名，影响 SEO、RSS 和前台品牌。后台保存站点设置后，数据库中的名称、描述、分享图片和收录开关优先生效，无需重启；APP_URL 仍由部署环境控制。

`SITE_INDEXABLE=false` 会输出全站 noindex，robots 禁止抓取，站点地图返回 404。登录、注册、编辑和管理页面、草稿以及错误页默认 noindex；站内搜索结果也禁止收录，分类与分页保留独立 canonical，`/posts` 和首页共用规范地址。

文章创建和更新接口接受以下附加字段：

| 字段 | 用途 |
| --- | --- |
| `seo_title` | 最多 70 字；有值时作为完整页面标题，留空回退到文章标题加站点名称 |
| `seo_description` | 最多 200 字；留空使用文章摘要，没有摘要则从正文提取 |
| `seo_noindex` | 布尔值；`true` 禁止收录，`false` 恢复允许收录，默认 `false` |

例如更新 `PUT /posts/{id}` 的 JSON 请求体：

```json
{
  "title": "文章标题",
  "body": "文章正文",
  "body_format": "plain",
  "version": 1,
  "seo_title": "自定义搜索标题",
  "seo_description": "展示在搜索结果和分享卡片里的介绍。",
  "seo_noindex": false
}
```

更新需登录文章作者或管理员账号，并提交当前 `version`。SEO 字段省略时保留原值，标题和描述传空字符串或 `null` 时清空，`seo_noindex=false` 会显式恢复收录。保存使用原有事务、行锁和版本校验，防止并发覆盖。页面服务端输出 canonical、Open Graph、Twitter Card；公开且允许收录的文章额外输出 Article JSON-LD。富文本编辑器已提供 SEO 标题、描述与禁止收录表单，并与本地草稿备份一起保存。

## 分类与导航管理

分类现在独立保存，支持新增、改名、描述、排序和显示开关；不需要先发布文章才能创建分类。迁移 `000003` 至 `000006` 需要手动执行：导入已有文章分类、绑定分类 ID、建立导航表、增加管理员标记。只有草稿使用的旧分类默认隐藏，默认“随笔”分类保留。导航初始包含首页和 RSS；独立后台已提供分类和导航管理页面，前台文章列表与详情会实际渲染启用的顶部、底部导航。

迁移完成后，用登录账号的真实用户 ID 授予管理员权限：

```powershell
go run . admin:access <用户ID>
# 撤销权限
go run . admin:access --revoke <用户ID>
```

可以从登录后的 `GET /session` 响应查看当前用户 ID。注册账号默认不具备管理员权限；管理接口要求登录且 `is_admin=true`，浏览器会话请求仍需正常携带 CSRF 信息。普通作者可以选择已有可见分类，不能修改全站分类和导航。

| 方法与路径 | 作用 |
| --- | --- |
| `GET /categories` | 可见分类列表，含仅统计已发布文章的 `posts_count` |
| `GET /categories?all=true` | 管理员查看全部分类 |
| `POST /admin/categories` | 新建分类 |
| `PUT /admin/categories/{id}` | 修改分类，必须携带当前 `version` |
| `DELETE /admin/categories/{id}` | 删除分类，请求体必须携带当前 `version` |
| `GET /navigation` | 启用菜单组中的主菜单及嵌套 `children`，同级按排序值和 ID 排序 |
| `GET /navigation?all=true` | 管理员查看全部导航，包括停用项 |
| `POST /admin/navigation` | 新建导航 |
| `PUT /admin/navigation/{id}` | 修改导航，必须携带当前 `version` |
| `DELETE /admin/navigation/{id}` | 删除导航，请求体必须携带当前 `version` |

新建分类的 JSON 示例：

```json
{"name":"技术","description":"开发心得","sort_order":10,"is_visible":true}
```

分类名称最多 50 字、描述最多 300 字，名称忽略首尾空白和大小写去重。`sort_order` 为 0 至 10000 的整数，越小越靠前。修改时 `name` 必填，描述、排序和显示开关省略则保留。默认分类不能隐藏或删除；有文章或导航引用的分类返回 409，需先调整引用。

保存文章可传 `category_id` 或已有 `category` 名称，两者都传时必须一致；省略分类时，新文章进入默认分类，已有文章保留原分类。隐藏分类不接受普通作者的新分配，原本属于该分类的文章仍可编辑。分类改名在同一事务中同步文章名称、更新时间与版本号，避免旧编辑页面覆盖新分类。

新增普通导航的 JSON 示例：

```json
{"label":"关于我","kind":"link","url":"/about","position":"header","sort_order":20,"enabled":true,"open_in_new_tab":false}
```

`/about` 应指向站点已经存在的页面；新增导航不会自动创建页面。外链可使用完整 HTTP/HTTPS 地址。分类导航使用 `kind="category"` 和真实 `category_id`，`url` 留空；返回的 `href` 会自动指向当前分类地址，分类改名后无需手改链接。分类隐藏时，相应分类导航也不出现在公共列表。

导航 `label` 最多 50 字，`url` 最多 2000 字，`position` 支持 `header`（顶部）和 `footer`（页脚）；排序值范围与分类一致，允许相同排序值，以 ID 稳定排序。新建时 `enabled` 默认 `true`，`open_in_new_tab` 默认 `false`；修改时 `label`、`kind`、`position` 和链接目标必填，开关与排序省略则保留。返回的 `href` 用于跳转，开启新标签页时 `rel` 为 `noopener noreferrer`。

文章列表和详情的 Inertia props 已提供 `navigation`，文章列表以及创建、编辑页面还提供 `categoryOptions`。分类和导航的更新、删除使用事务、行锁和版本校验，关联写入会锁定分类；死锁或锁等待超时最多尝试 3 次，失败的事务会回滚。创建分类依赖唯一索引防止并发重名。

## 评论、邮箱验证与个人中心

评论、验证邮件、密码找回与个人中心已经接通 React 前端。新增 4 个迁移文件（`2026_12_17_000002` 至 `000005`），包含用户资料、评论开关及评论表，尚未执行。准备好数据库后由你手动运行：

```powershell
laravel migrate
```

注册后会发送验证邮件，账号保持未登录状态。打开邮件中的签名链接完成验证后，才能登录前台或后台；已有账号的 `email_verified_at` 为空时也需要验证。链接有效期为 60 分钟，无需先登录，改动链接或修改邮箱后，旧链接会失效。验证本身不会自动登录。没有收到邮件时，可以调用重发接口；同一邮箱设置每分钟 1 次、每日 10 次的限流额度，额度随时间恢复，路由还限制每个 IP 的请求频率。不存在的邮箱、已验证邮箱与未验证邮箱返回相同的提示。

| 方法与路径 | 作用 |
| --- | --- |
| `GET /email/verify` | 邮箱验证说明与重发验证邮件页面 |
| `POST /email/verification-notification` | 重发验证邮件，传 `email` |
| `GET /email/verify/{id}/{hash}` | 邮件中的签名验证回调，请直接使用邮件里的完整链接 |
| `GET /forgot-password` | 找回密码页面 |
| `POST /forgot-password` | 申请重置邮件，传 `email` |
| `GET /reset-password/{token}?email=...` | 密码重置页面，失效链接提供重新申请入口 |
| `POST /reset-password` | 提交 `email`、`token`、`password`、`password_confirmation` |

密码重置链接为一次性链接，有效期 60 分钟。重置密码不会跳过邮箱验证，也不会自动登录。

### 页面入口

- 文章详情下方：公开评论、分页、发表、一级回复、本人编辑和删除；提交后的审核状态在“我的评论”查看。
- `/account`：个人中心，编辑昵称、简介、头像网址、个人网站，修改密码和更换邮箱。
- `/account/comments`：我的评论，按审核状态筛选、分页、编辑和删除。
- `/members/{用户ID}`：公开会员主页、公开统计与文章分页，不显示邮箱等私有资料。
- `/admin/comments`：后台评论搜索、筛选、审核和删除。
- `/email/verify`、`/forgot-password`：验证邮件与找回密码入口，前后台登录页均有相关链接。

前台导航已加入个人中心，文章作者与评论作者可进入公开主页。站点设置与文章编辑器都提供评论开关。页面有加载、空列表、请求失败重试、提交中禁用和版本冲突提示；冲突保留草稿，刷新前请先复制未保存内容。浏览器请求返回 Inertia 页面，带 `Accept: application/json` 的接口请求继续返回 JSON。

### 邮件配置

框架默认 `MAIL_MAILER=log` 只写日志，不会实际投递邮件。真实投递可选 Resend 或 SES，配置示例（不要填参考网站的登录密码）：

```dotenv
SERVER_PORT=8001
APP_URL=http://localhost:8001
MAIL_MAILER=resend
MAIL_FROM_ADDRESS=no-reply@your-domain.com
MAIL_FROM_NAME="我的站点"
RESEND_API_KEY=填写你自己的密钥
```

`APP_URL` 应与实际访问的协议、域名及端口一致。发信地址需要在邮件服务商验证。验证和重置邮件通过队列发送；本地 `laravel dev` 会同时启动队列，生产环境需要常驻 `laravel queue:work`。多进程部署继续使用共享的数据库或 Redis 缓存，以便所有进程能校验密码重置令牌及发送频率。

### 评论接口

| 方法与路径 | 作用 |
| --- | --- |
| `GET /posts/{post}/comments?page=1` | 公开评论，按 ID 升序，每页 20 条 |
| `POST /posts/{post}/comments` | 已验证用户发表评论，传 `body`、可选 `parent_id` |
| `PUT /comments/{comment}` | 作者修改自己的评论，传 `body`、`version` |
| `DELETE /comments/{comment}` | 作者或管理员删除，传 `version` |
| `GET /admin/comments?status=pending&post_id=1&search=内容` | 管理员筛选评论，每页 20 条 |
| `PUT /admin/comments/{comment}` | 审核评论，传 `status`、`version` |
| `DELETE /admin/comments/{comment}` | 管理员删除评论，传 `version` |

评论正文最多 2000 字，是纯文本；前端应以文本渲染，不能把 `body` 当 HTML 插入。`parent_id` 只能指向同一篇已发布文章下已通过审核且未删除的一级评论，支持一级回复；数据库复合外键也会拒绝跨文章的父子关系。公开接口只展示 `approved` 评论，其父评论也必须已通过审核。会员邮箱、密码、角色和内部审核字段不会出现在公开评论中。

默认评论进入 `pending`；管理员自己的评论或关闭审核后发布的评论直接进入 `approved`。状态支持 `pending`、`approved`、`rejected`。修改评论会重新按当前规则审核，父评论重新进入审核或被拒绝时，其回复会暂时隐藏。管理员可以审核和删除他人的评论，不能改写他人的评论正文。

删除会清空正文并保留关系；已公开的评论保留空白占位及现有已公开回复。关闭评论后不能新增或编辑，作者仍可删除自己的评论。更新、审核和删除都需要当前 `version`，冲突返回 `409`，成功写入后版本号加一。

`GET /admin/settings` 在请求带 `Accept: application/json` 时返回设置。原有 `PUT /admin/settings` 可额外传 `comments_enabled`（全站开关）、`comments_require_approval`（审核开关），其余必填字段和 `version` 与原接口一致，省略新字段则保留原值。创建或修改文章可传 `comments_enabled` 单独控制该文章，省略时新文章默认开启、旧文章保留原设置。

文章列表、详情和会员文章列表提供 `comments_count`（仅统计可公开且未删除的评论）；文章详情 Inertia props 还提供 `commenting` 开关信息。后台控制台的 `stats` 包含 `comments_pending`、`comments_approved`、`comments_rejected`。

### 个人中心与会员资料

| 方法与路径 | 作用 |
| --- | --- |
| `GET /account` | 当前用户资料、文章数、评论数和待审核评论数 |
| `PUT /account/profile` | 保存昵称、简介、头像地址、个人网站 |
| `PUT /account/email` | 验证当前密码后更换邮箱，退出登录并要求重新验证 |
| `PUT /account/password` | 修改密码，其他设备会话失效 |
| `GET /account/comments?status=pending&page=1` | 仅当前用户的未删除评论，包含待审核与被拒绝评论 |
| `GET /manage` | 原有个人文章管理入口；JSON 请求返回当前作者的文章 |
| `GET /members/{user}` | 公开会员资料及公开文章、评论数量 |
| `GET /members/{user}/posts?page=1` | 会员已发布文章，每页 10 条 |

保存资料传 `name`（最多 100 字）、`bio`（最多 500 字）、`avatar_url`、`website`（最多 2000 字），以及 `version`（取当前 `user.profile_version`）。这是完整资料更新，未传的简介、头像、网站会清空；头像和网站只接受完整 HTTP/HTTPS 地址，传空字符串可清空。角色、邮箱和密码不接受通过资料接口修改。

更换邮箱传 `email`、`current_password`、`version`（同样取 `profile_version`）。新邮箱必须唯一，更改与清除验证状态在同一事务完成；同时安排新验证邮件、清除记住登录令牌并退出各设备会话。重新验证后需主动登录。修改密码传 `current_password`、`password`、`password_confirmation`。

上述登录、个人中心和管理接口使用已有会话认证；请求 JSON 时带 `Accept: application/json`，浏览器写请求继续携带原有 CSRF 信息。私有接口与携带验证/重置令牌的响应禁止缓存，设置 `noindex` 及 `Referrer-Policy: no-referrer`。资料和邮箱修改锁定用户行；评论写入按设置、文章、用户、评论的顺序加锁并重新检查权限，使用事务与版本号避免并发覆盖。注册邮件在提交后入队，回滚时不发送。

已增加权限、输入验证和资料隐私的非数据库测试，以及完整数据库功能测试。数据库功能测试因 `RefreshDatabase` 会执行迁移，本次只编译，未运行。

## 数据库备注

已新增 `2026_12_17_000006_add_table_and_column_comments`，为当前 14 张表及其全部字段补充中文备注，包含用户、文章、分类、导航、站点设置、评论，以及会话、缓存、缓存锁、队列任务、失败任务、任务批次、批次成员和迁移记录表。框架表名称遵循对应配置，备注说明状态枚举、开关、关联关系和并发版本号的用途。

此迁移针对本项目已注册的 PostgreSQL 驱动，只修改数据库备注，沿用框架迁移事务，失败时整体回滚；不重定义字段、不更新业务数据。已有数据库与全新安装都通过该前向迁移补齐备注，历史迁移保持不变。本次未执行迁移；需要应用时，由你手动运行 `go run . migrate`（已安装 CLI 时也可运行 `laravel migrate`）。

新增 `TestAllTablesAndColumnsHaveComments`，直接检查测试库当前 schema 的所有表及字段，后续新增字段漏写备注也会报错。该测试会触发 `RefreshDatabase`，本次只编译，未运行。后续新增表和字段必须写中文备注，包括辅助方法自动生成的主键与时间字段。

## 访问记录（后端）

新增 `GET /admin/visits`，沿用后台会话认证，仅允许邮箱已验证的管理员查询，返回 JSON：`visits` 为分页记录，`filters` 为当前筛选条件，`stats` 为筛选范围内的统计。本轮按“只处理后端”的要求提供接口，不新增后台页面或菜单。

| 查询参数 | 说明 |
| --- | --- |
| `path` | 路径模糊查询，最多 200 字符 |
| `ip` | IP 精确查询，自动统一 IPv6 与 IPv4 映射地址格式 |
| `visitor` | `guest` 或 `member`，省略查询全部 |
| `status` | `2xx`、`3xx`、`4xx`、`5xx` |
| `from` / `to` | `YYYY-MM-DD`，按北京时间筛选，包含起止当天；结束日期不能早于开始日期 |
| `page` | 每页 30 条，按访问时间、ID 倒序 |

示例：`GET /admin/visits?from=2026-12-17&to=2026-12-17&status=4xx&page=1`，请求可携带 `Accept: application/json`。无效筛选值返回字段校验错误。接口响应禁止缓存并设置 `noindex`。

记录包含页面路径、IP、登录用户摘要、来源站点、User-Agent、响应状态码、处理耗时与 UTC 访问时间。来源仅保存 HTTP/HTTPS 协议和主机；不保存 URL 查询参数、片段、来源路径、请求正文、Cookie 或认证头。IP 使用框架可信代理规则解析，不直接信任客户端伪造的转发头；代理部署应配置可信代理。User-Agent 移除控制字符并限制为 512 字符，展示时应作为文本渲染。

仅记录首页、文章列表、文章详情、公开会员主页的 GET 页面请求，包含这些路由处理后返回的错误响应；JSON/API、HEAD、预加载、Inertia 局部刷新、后台、登录验证、个人设置及静态资源不计入。未匹配到这些路由的 404 也不计入。

`stats.views` 是访问次数（PV），`stats.ips` 是去重后的非空 IP 数，不等同于独立访客人数；`stats.member_views` 是当前仍关联用户的记录数，`stats.errors` 是状态码不小于 400 的记录数。机器人请求也可能计入。用户删除后，访问记录保留、用户关联置空，归入游客筛选；不会残留无效外键。统计和分页分别查询，持续有访问写入时可能存在短暂数量差异。

访问记录使用框架后台任务尽力写入，失败会上报日志且不改变前台页面响应；任务不持久化，进程异常退出可能丢失尚未写入的记录。单行追加通过一次 INSERT 原子写入，无需额外事务或行锁；后台查询只读。本轮未增加自动清理策略。

新增迁移 `2026_12_17_000007_create_visit_logs_table`，表及全部实际字段都有中文备注，带时间/IP/用户索引、状态码和耗时约束。**本次没有执行迁移。** 需要启用时，请手动运行 `go run . migrate`（或 `laravel migrate`）；迁移前接口无法查询记录表，前台记录写入失败只会上报错误。

已补充权限、筛选验证、预加载排除、隐私过滤与记录失败不影响页面的非数据库测试，以及记录持久化、统计筛选、分页、用户资料隐私和用户删除保留记录的数据库测试。后者会触发迁移，本次只编译，未运行。

## 站内信、WebSocket 与点赞（后端）

本轮只实现后端，未修改前端页面或安装前端依赖。站内信是会员之间的私信，收件人与发件人均须已验证邮箱；不能给自己发信。所有个人接口沿用会话认证、CSRF 和禁止缓存策略，管理员也不能读取他人的私信。

### 站内信接口

| 方法与路径 | 作用 |
| --- | --- |
| `GET /account/messages` | 收件箱，JSON 返回 `messages` 分页、`filters` 和 `unread_count` |
| `GET /account/messages?folder=sent` | 发件箱；每页 20 条，ID 倒序 |
| `GET /account/messages/{message}` | 读取详情，不自动标为已读 |
| `POST /account/messages` | 发送私信，首次 `201`，同一请求重试返回原消息及 `200` |
| `PUT /account/messages/{message}/read` | 收件人标记已读，可重复调用，返回 `204` |
| `POST /account/message-reads` | 当前用户全部标为已读，可重复调用，返回 `204` |
| `GET /account/unread-messages` | 当前用户未删除的收件箱未读数 |
| `DELETE /account/messages/{message}` | 仅删除本人收件箱或发件箱中的记录，可重复调用，返回 `204` |

列表可传 `folder=inbox|sent`、`status=read|unread`、`search`（标题或正文，最多 100 字符）、`page`。无效筛选值返回校验错误。发送传以下 JSON，`subject` 可省略，`body` 是最多 5000 字符的纯文本，标题最多 100 字符，内容应以文本展示：

```json
{
    "recipient_id": 42,
    "client_id": "8baae523-c323-48ae-bff4-408c3d5b8491",
    "subject": "你好",
    "body": "想和你交流一下这篇文章。"
}
```

每次新发送生成一个 UUID 作为 `client_id`；网络失败重试必须复用原 UUID 和原内容。相同发件人不能用同一 UUID 发送不同收件人或不同内容，否则返回 `409`。发送接口限流每分钟 20 次。不接受客户端指定发件人。详情与列表仅返回双方 ID、昵称、头像，不返回邮箱、密码、内部删除时间或幂等键。

任一方删除不影响另一方查看；双方均删除后清空标题和正文，保留发送请求标识，防止旧请求重试后私信重新出现。任一参与账号被物理删除时，关联私信由外键级联清除。只有收件人能标记已读，首次已读时间不会被重复请求覆盖；删除的未读消息不再计数。越权或本人已删除的详情返回 `404`。

### 点赞接口

| 方法与路径 | 作用 |
| --- | --- |
| `GET /posts/{post}/like` | 文章点赞总数与当前用户点赞状态，游客可查询 |
| `POST /posts/{post}/like` | 点赞文章，要求已验证邮箱 |
| `DELETE /posts/{post}/like` | 取消文章点赞，要求已验证邮箱 |
| `GET /comments/{comment}/like` | 评论点赞总数与当前用户点赞状态 |
| `POST /comments/{comment}/like` | 点赞评论，要求已验证邮箱 |
| `DELETE /comments/{comment}/like` | 取消评论点赞，要求已验证邮箱 |

均返回 `{"likes_count": 1, "liked": true}`。点赞和取消分别幂等，不使用 toggle，重试不会反转状态；写接口共享每分钟 60 次的限流桶。只允许对已发布文章，以及其下已公开且未删除的评论点赞；父评论尚未公开的回复也不可点赞，相关接口返回 `404`。自己的公开内容可以点赞。草稿或隐藏内容上的已有点赞保留，重新公开后恢复查询。

文章列表、详情、相关文章、会员文章、个人文章管理，以及公开评论、个人评论和后台评论列表，均补充 `likes_count`、`liked`。列表按当前页 ID 批量聚合，避免逐条查询；游客 `liked=false`。计数直接由关系表计算，不维护可能漂移的冗余计数器。文章/评论/用户物理删除时，相关点赞通过外键级联清除。

### 实时配置与启动

复用框架内置 Reverb，不另建匿名 WebSocket 接口。在 `.env` 中填写你自己的凭据；以下是本地配置示例，`REVERB_APP_SECRET` 仅供服务端使用：

```dotenv
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=site-local
REVERB_APP_KEY=填写本地应用Key
REVERB_APP_SECRET=填写本地随机密钥
REVERB_HOST=localhost
REVERB_PORT=8080
REVERB_SCHEME=http
REVERB_APP_ALLOWED_ORIGINS=localhost,127.0.0.1
REVERB_APP_ACCEPT_CLIENT_EVENTS_FROM=none
QUEUE_CONNECTION=database
```

新建的三张表及其全部字段均已写中文备注；迁移已注册，**没有执行**。准备启用时由你手动执行 `go run . migrate`，然后在应用运行的同时，分别启动 Reverb 和队列：

```powershell
go run . reverb:start --host=127.0.0.1 --port=8080
go run . queue:work
```

如果已使用 `laravel dev` 或 `npm run dev` 启动队列，只需另开终端启动 Reverb。更改配置后重启应用、队列及 Reverb。当前 `.env.example` 保留 `BROADCAST_CONNECTION=log`，需要手动切换；`log` / `discard` 不会提供实时私有频道授权。HTTPS 部署应使用相应的 HTTPS/WSS Reverb 地址；生产环境按框架 WebSocket 文档配置生产服务。

客户端使用 Reverb/Pusher 协议，订阅私有频道 `users.{当前用户ID}`，通过同源会话和 CSRF 调用 `POST /broadcasting/auth`。只能订阅本人频道，未验证邮箱、游客、其他用户和管理员跨用户订阅均被拒绝；移除了原来所有登录用户可订阅的 `example-channel`。

| 事件名称 | 载荷与接入方式 |
| --- | --- |
| `inbox.changed` | `message_id`、`action`、`occurred_at`；`created`、`read`、`read_all`、`deleted` 后重新读取消息列表及未读数；`read_all` 的 `message_id=0` 表示批量变更 |
| `like.changed` | `target_type=post|comment`、`target_id`；重新查询对应点赞接口 |

使用 Laravel Echo 时设置 `namespace: false`，以 `.inbox.changed`、`.like.changed` 监听带点的事件名。新消息及已读变更通知有权查看该消息的双方；删除只通知执行删除的用户。点赞变化通知操作用户和内容作者，作者就是操作用户时只通知一次。事件仅携带刷新提示，不携带私信正文、标题、邮箱或密码，不应把客户端 whisper 当成发送私信。客户端收到事件或重新连接后应重新拉取接口，以数据库状态为准；退出登录时断开或取消订阅。

消息和点赞写入使用事务、唯一约束及行锁，发生死锁时最多尝试三次。私信按用户 ID 顺序锁定双方，重新核对验证状态；消息状态修改锁定消息行。点赞锁定目标文章并重新检查评论公开状态，与文章修改、评论审核相互串行，防止并发重复点赞或对已隐藏内容写入。广播在事务提交后通过队列发布，回滚不推送；临时连接故障按框架广播队列机制重试。WebSocket 不是离线消息存储，提交到推送之间的进程或队列故障仍可能导致提示丢失，消息本身可通过收件箱查询恢复。

新增权限、输入校验、私有频道签名与事件载荷隐私的非数据库测试，另有消息防重/已读/删除、列表分页、点赞幂等/可见性/级联清理和事务回滚测试。数据库测试会执行迁移，本次只编译；没有连接真实 Reverb 做端到端联调。

## 独立页面管理（后端）

独立页面用于“关于我们、隐私政策、服务说明”等内容，与文章、分类和评论分开管理。本次仅提供后端 JSON 接口，不修改后台菜单、管理界面或前台展示组件。公开接口返回内容及 SEO 数据，前端接入后负责渲染正文和 head 标签。

新增迁移 `2026_12_17_000011_create_pages_table` 已注册，表及全部实际字段均有中文备注。**未执行迁移**；使用页面接口前须由维护者手动迁移。站点地图索引也会查询新建的 `pages` 表，未迁移时索引无法正常生成。

### 接口

管理接口沿用后台会话、管理员权限、邮箱验证及 CSRF 保护，返回 JSON，并禁止缓存和搜索引擎收录：

| 方法 | 地址 | 用途 |
| --- | --- | --- |
| GET | `/admin/pages` | 列表，支持 `search`（标题或标识）、`status`（draft/published）、`page`；每页 20 条 |
| GET | `/admin/pages/{page}` | 按数字 ID 读取编辑详情及正文预览，可读取草稿 |
| POST | `/admin/pages` | 新建页面，默认保存为草稿 |
| PUT | `/admin/pages/{page}` | 保存或发布/撤下页面，必须提交当前 `version` |
| DELETE | `/admin/pages/{page}` | 删除页面，请求体必须提交当前 `version` |
| GET | `/pages/{slug}` | 公开内容 JSON；仅已发布页面可读，草稿对包括管理员在内的访问者均返回 404 |

列表响应为 `pages` 分页对象及 `filters`，列表不加载正文。详情响应为 `page`、`content_html` 和 `headings`；创建返回 201、更新返回 200，正文为页面对象，删除返回 204。

创建示例（使用已登录后台的会话并携带 CSRF 令牌）：

```json
{
  "title": "关于我们",
  "slug": "about",
  "body": "<h2>介绍</h2><p>这里填写页面内容。</p>",
  "body_format": "html",
  "status": "published",
  "summary": "网站介绍",
  "seo_title": "关于我们",
  "seo_description": "了解这个网站及其内容。",
  "seo_noindex": false
}
```

`title`、`slug`、`body` 为必填；`slug` 最长 100 字符，只允许小写字母、数字与单个连接符分隔，例如 `about-us`。正文默认 HTML，也支持 `plain`；原始输入最多 200000 字符，净文本最多 60000 字且不能为空。HTML 保存与输出均经过已有富文本白名单过滤。

更新时仍需提交 `title`、`slug`、`body` 和当前 `version`。省略 `summary`、`seo_title`、`seo_description` 保留旧值，传空字符串或 null 清空；省略或传 null 的 `body_format`、`status`、`seo_noindex` 保留旧值。通过 `status: "published"` 发布，通过 `status: "draft"` 撤下。

数据库唯一索引保证 slug 不重复；冲突返回 422 的 `slug` 错误。更新、删除在事务内锁定页面并核对版本，过期版本返回 409，成功更新后版本加一，失败回滚。创建是单条原子插入，无关联写入。首次发布后 slug 固定，撤下再发布保留首次发布时间。创建者账号删除时仅清空关联，不删除已发布内容。

公开响应包含 `page`、`content_html`、`headings`、`seo`；不返回作者账号资料、编辑版本及内部字段。`seo` 含标题、描述、canonical、robots、WebPage 结构化数据。SEO 标题与描述为空时分别回退页面标题与摘要；摘要为空时由正文生成。公开内容从主库读取并禁止缓存，避免撤下后继续读取副本旧内容。

### 发现与导航

启用站点收录后，`/sitemap.xml` 自动列出 `/sitemap-content-pages.xml?page=N` 分片，每片按页面 ID 范围覆盖 1000 条。仅已发布且 `seo_noindex=false` 的页面进入地图；站点关闭收录后相关地图返回 404。公开接口对禁止收录页面返回 `X-Robots-Tag: noindex, nofollow`。

现有导航的自定义链接可填写 `/pages/about`。该地址当前提供 JSON，前台展示需接入上述内容接口；本次没有创建导航项或修改既有导航数据。页面撤下或删除后，已有自定义导航不会自动移除，可由管理员同步调整。

### 验证

已执行全项目编译、`go vet ./...`、页面权限与输入验证的非数据库测试，以及正文和 SEO 的单元测试。发布/撤下、版本冲突、slug 唯一约束、分页、站点地图及账号删除后的数据保留测试已编写并通过编译，因禁止迁移而未运行数据库测试。

## 导航菜单管理升级（后端）

参考本地 `newshop.iflight.cn` 的“简单导航菜单”实现整体启停、主菜单与子菜单、排序、固定链接、分类与自定义链接，并增加站点独立页面关联。保留 `/admin/navigation` 和 `/admin/navigation` 原有单项接口；本次仅改后端，现有导航编辑页面尚未接入新的菜单组编辑功能，前台尚未实现子菜单展示。

新增两个迁移，均已注册但未执行：

- `2026_12_17_000012_create_navigation_menus_table`：建立页头 `header`、页脚 `footer` 菜单组，默认启用，初始版本为 1。
- `2026_12_17_000013_extend_navigation_items`：扩展目标类型、父菜单、独立页面关联和子菜单来源，包含中文字段备注、外键与目标匹配约束。

需要先由管理员手动执行迁移，再使用本次后端。现有文章页面也会调用公开导航查询，缺少新表或新列时会报错。升级保留既有菜单、ID、位置和排序，不自动创建业务导航。旧建表迁移的初始化改为显式写入原有列，避免全新安装时使用扩展后的模型访问尚未创建的字段；原有建表定义及初始菜单内容保持一致。

管理接口要求管理员已验证邮箱，沿用会话认证、CSRF 防护、禁止缓存和禁止搜索收录：

| 接口 | 用途 |
| --- | --- |
| `GET /admin/navigation-menus` | 返回两个菜单组及版本、嵌套 `items`、固定链接选项和容量限制 |
| `PUT /admin/navigation-menus/{menu}` | 整组保存；`menu` 为 `header` 或 `footer` |
| `GET /admin/navigation-targets?kind=static` | 固定功能链接白名单 |
| `GET /admin/navigation-targets?kind=category&search=关键词&page=1` | 分页搜索分类，含显示状态，每页 20 项 |
| `GET /admin/navigation-targets?kind=page&search=关键词&page=1` | 分页搜索独立页面，含发布状态，每页 20 项，不返回正文 |
| `GET /admin/navigation/{id}` | 获取单个导航项详情 |

整组保存示例（`version` 必须取自当前菜单组；下面的页面 ID 需替换为实际 ID）：

```json
{
  "version": 1,
  "enabled": true,
  "menus": [
    {
      "label": "首页",
      "kind": "static",
      "static_key": "home",
      "children_mode": "manual",
      "children": [
        {"label": "关于我们", "kind": "page", "page_id": 12}
      ]
    },
    {
      "label": "分类",
      "kind": "static",
      "static_key": "posts",
      "children_mode": "categories"
    }
  ]
}
```

已有项提交 `id` 保留身份；新增项不带 ID，未提交的旧项会删除。数组顺序即同级排序，省略项启用开关默认为启用、新窗口默认为关闭；省略菜单组 `enabled` 则保留原值。必须明确提交 `menus`：省略或 null 返回 422，只有 `menus: []` 才会清空该菜单组。每组最多 50 个主菜单，每个主菜单最多 50 个手动子菜单，存储项合计最多 200 个，最多两级。重复 ID、跨组 ID、无效目标、超限或层级错误会拒绝保存，事务中途失败会全部回滚。

目标 `kind` 支持 `link`（必填 `url`）、`category`（必填 `category_id`）、`page`（必填 `page_id`）、`static`（必填 `static_key`），不同类型的目标字段不能混填。`children_mode` 支持 `manual` 手动子菜单、`none` 无子菜单、`categories` 自动展示可见分类；后两种模式不能提交手动子菜单，子菜单不能继续生成下级。固定链接键为 `home/posts/account/login/register/write/messages/feed/sitemap`，地址由后端生成。单项 API 同样支持这些字段，修改时 `parent_id` 省略保留原父项、null 移为主菜单。

所有导航写操作按相同次序锁定菜单组，并递增受影响组的版本；整组保存核对组版本，单项修改和删除核对项版本，过期请求返回 409，避免单项与整组编辑互相覆盖。父菜单仍有手动子项时，单项删除返回 409，可通过整组保存同时删除；单项移动父菜单到另一位置时，会同步移动其子项并更新版本。目标引用在事务内加共享锁，外键限制悬空引用；独立页面被导航引用时禁止删除。

公开导航只返回启用菜单组中的启用项。停用或隐藏父项时，子项不会变成主菜单；关联分类隐藏、页面撤下时会隐藏对应导航。自动分类子项使用负分类 ID，仅用于展示，不应回传作为存储项 ID。独立内容页的地址目前提供 JSON 接口，仍需前台接入渲染；自定义链接则由管理员维护，不会自动感知目标页面撤下。外链仅允许 HTTP/HTTPS，站内地址以单个 `/` 开头，新窗口链接返回 `rel="noopener noreferrer"`。

已通过导航单元测试、权限与输入验证的非数据库功能测试、全项目编译检查和 `go vet ./...`。整组保存、目标隐藏、版本冲突、失败回滚、清空与跨位置移动的数据库功能测试已编写并通过编译；遵守不执行迁移的要求，未运行这些数据库测试。

## 后端提示语言包

后端业务提示、页面标题与默认展示标签统一放在 `lang/zh_CN/*.json`。按领域分为 `auth`、`account`、`admin`、`settings`、`posts`、`pages`、`categories`、`comments`、`messages`、`navigation`、`visits`、`common`、`titles`、`seo`；`attributes.json` 保存表单字段名称，`validation.json` 保存通用校验模板。

例如修改导航创建成功的提示，编辑 `lang/zh_CN/navigation.json`：

```json
{
  "created": "导航已创建。"
}
```

此处仅展示一个词条，编辑时保留文件中的其他键。业务代码引用文件名和词条键，不再硬编码中文提示：

```go
import "app/lang"

message := lang.Text("navigation.created")
message = lang.Text("titles.member_home", user.Name)
message = lang.Get("zh-CN", "navigation.created")
```

默认语言为 `lang.DefaultLocale`（`zh_CN`）。增加语言时，在 `lang` 下建立新语言目录并添加同名 JSON 文件，通过 `lang.Get(locale, key, args...)` 显式读取；本次仅提供中文包，没有新增浏览器自动选语言或用户语言设置。语言名称忽略大小写，并兼容 `zh_CN` 和 `zh-CN` 写法。指定语言缺少词条时回退到中文，中文也缺失时返回词条键。语言包只在启动时载入，之后为只读数据，没有请求间切换全局语言的操作。

普通文案支持 `%s`、`%d` 等 Go 格式占位符，通过 `lang.Text(key, args...)` 传入参数。校验模板使用框架占位符 `:attribute`、`:min`、`:max`、`:format`，由字段的 `Label`、规则的 `Message` 和类型校验的 `Invalid` 接入。字符串长度、数值大小和列表项数分别使用不同的模板，错误字段键、HTTP 状态码和业务校验条件保持原样。

JSON 文件使用 `go:embed` 打包，部署二进制时不需要额外复制语言目录；修改后需重新编译并重启。语言文件必须是字符串键值对象，重复键或空词条会阻止启动，避免静默使用错误文案。数据库中的站点名称及文章内容、框架内置的通用 HTTP 错误与邮件模板保留原样。前端静态文案见下节。

本次没有数据库结构或数据写入，无需新增迁移；原有业务写操作的事务、行锁和版本校验保持不变。语言读取与接口校验已有不连接数据库的测试，验证范围包含缺失语言回退、带参数提示、登录校验、嵌套导航字段、类型错误、长度限制和菜单项数限制。

## 首页社区侧栏

首页和文章内容页右侧显示活跃用户、热门文章、最新评论，并在手机上移至正文下方单列展示。文章页保留正文、目录、评论区及相关文章，草稿预览侧栏同样只展示公开内容。活跃用户最多 6 位，按近 30 天发布文章数与公开评论数的合计降序排列；热门文章最多 5 篇，依次按点赞数、公开评论数、发布时间和 ID 排序，没有互动时展示较新的文章；最新评论最多 5 条，按创建时间和 ID 降序排列。搜索、分类筛选和分页不影响侧栏榜单。

榜单只读取已发布文章及审核通过、未删除、父评论可公开的评论；已删除父评论下仍公开的回复可以展示。用户仅返回姓名、头像及公开统计，评论返回最多 80 字的纯文本摘要。点击用户可进入公开主页，点击文章或评论可进入文章及其评论区。界面文案沿用前端语言包。

数据由 `models.LoadHomeSidebar` 以 3 次聚合或关联查询读取，没有新增表、数据写入、事务或行锁。前端渲染测试、类型检查、SSR 构建、Go 编译与静态检查已通过；数据库功能测试位于 `tests/feature/home_sidebar_test.go`，由于禁止自动执行迁移，已编译但未运行。

## 前端语言包

站点、个人中心、登录注册、管理后台和富文本编辑器的静态文案统一保存在 `lang/zh_CN/frontend.json`。前端通过 `resources/js/i18n/index.ts` 中的 `t` 读取，键名由 JSON 推导并接受 TypeScript 检查：

```tsx
import { t } from '@/i18n';

t('common.save_changes');
t('common.page_summary', { current: 1, total: 5 });
t('admin_posts.delete_confirm', { title: post.title });
```

前端使用命名占位符（例如 `{title}`），与后端的 Go 格式参数、校验模板不同。参数以纯文本插入，由 React 转义；含链接的整句使用 `resources/js/i18n/Translation.tsx` 的节点插槽，语言包中无需填写 HTML。分页、数量统计和确认提示保留完整句子，调整语言时可以重新排列参数。

默认语言为 `zh-CN`，保留现有中文文案及英文装饰标题；当前没有语言切换器，也没有其他语言包。浏览器和 SSR 静态导入同一份词条，日期继续按上海时区显示。文章正文、分类名、站点配置和用户输入等业务数据不翻译，接口返回的校验错误与提示直接展示。

修改前端词条后执行 `npm run build`；使用 SSR 时执行 `npm run build:ssr`。后端也会嵌入该 JSON，部署时仍应重新编译后端。此次没有数据库读写或结构变化，无需新增事务、行锁或迁移。

## 检查

```powershell
npm run types:check
npm run test:frontend
go vet ./...
```

`npm run check` 在当前机器的原生类型检查器中仍存在依赖声明读取异常（例如 React 声明被识别为非模块、缺少全局类型）；独立的 `npm run types:check`、前端测试、格式检查与构建可以通过，未修改检查配置来绕过该问题。

`go test ./...` 中的数据库功能测试会由 `RefreshDatabase` 创建测试数据库并执行迁移；不要在禁止执行迁移的场景下直接运行。需要验证这些测试时，先单独配置测试数据库，再按项目测试约定执行。

---

<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).

## 通用站点命名升级

应用代码使用站点、内容和后台命名。管理员授权命令为 go run . admin:access <用户ID>，撤销权限加 --revoke；环境配置使用 SITE_NAME、SITE_DESCRIPTION、SITE_SEO_IMAGE、SITE_INDEXABLE，部署时请同步替换原来的 BLOG_* 配置并重启常驻服务。

新增前向迁移 2026_12_17_000019_rename_site_settings_table 将 blog_settings 原表重命名为 site_settings，保留数据、字段与备注。请在停止 Web、队列及计划任务写入后，备份数据库并手动执行 go run . migrate，完成后再启动新代码；本次代码修改没有执行迁移。新旧两张设置表同时存在时迁移会报错，不会自动合并或覆盖。历史迁移文件和登记名保持原样，供已有数据库继续识别。

公开内容使用 /posts、/pages/{slug}、/members/{id}，个人中心使用 /account，登录注册使用 /login、/register，后台继续使用 /admin。原 /blog/... 链接保留 308 重定向并保留查询参数和请求方法；已发送的旧签名验证链接继续按原地址验证。已有相对导航链接展示时自动规范化，数据库内的原始导航值和历史访问记录不作批量改写。本地文章草稿首次读取时迁移到 site:draft:*，已有队列邮件继续识别旧邮件驱动名。

## 关注、拉黑和私信隐私

用户公开主页 `/members/{id}` 提供关注、取消关注、私信、拉黑及解除拉黑操作。个人中心 `/account/connections` 管理本人关注、粉丝与黑名单，支持昵称搜索和分页；`/account/privacy` 设置私信接收范围：所有用户、关闭私信、仅我关注的人、仅互相关注的人。“仅我关注的人”指收件人主动关注了发件人。关闭私信只限制接收新消息，仍可查看历史和主动发信。

拉黑会在同一事务中移除双向关注，阻止双方新增关注和互发私信，历史消息保留。解除拉黑不恢复原关注；双方都拉黑时，必须各自解除后才恢复通信。私信发送前会重新核验最新隐私设置及双向关系，前端同时展示收件权限提示。原有私信 WebSocket 通知继续使用，隐私被修改后，已成功发送消息的相同请求标识重试只返回原消息，不重复写入或广播。

本次新增以下三个前向迁移，**代码没有自动执行迁移**。升级前请备份数据库并停止应用写入，由维护者手动运行 `go run . migrate`，完成后重启 Web、队列与常驻服务，再使用新功能。

- `2026_12_17_000020_add_user_message_privacy`：增加私信接收范围及设置版本；现有账号默认允许所有用户私信。
- `2026_12_17_000021_create_user_follows_table`：创建用户关注关系。
- `2026_12_17_000022_create_user_blocks_table`：创建用户拉黑关系。

新表及新增字段包含中文备注、外键、方向唯一约束和禁止关联自己的约束。关注、拉黑、发信按用户 ID 升序锁定双方用户行，保证不存在关系行时的并发操作也能串行核验；隐私设置使用事务、行锁和版本校验。公开接口只返回必要用户资料，不公开邮箱、隐私设置或他人的黑名单。所有新增界面文案和业务提示均使用语言包。

相关数据库功能测试位于 `tests/feature/user_connections_test.go`，覆盖权限方向、重复请求、双向拉黑、版本冲突及事务回滚；因不允许自动迁移，当前只编译这些测试。可运行 `go test ./models`、`go test ./tests/feature -run 'WithoutDatabase$'` 和 `npm run test:frontend -- --run` 检查不依赖数据库的部分。

## 相册管理与前台展示

后台入口为 /admin/albums，可新建相册、编辑名称和简介、设置排序与发布状态、批量上传图片，并编辑每张图片的标题、替代文本、说明、顺序和可见性，也可删除单张图片或整个相册。相册封面自动采用排序第一张可见图片。超级管理员自动拥有权限，其他管理员需在用户组中分配 albums.view（查看）和 albums.manage（管理），管理权限自动包含查看权限。

前台列表为 /albums，详情为 /albums/{id}，支持搜索、分页、点击放大、左右方向键切换和 Esc 关闭。前台仅展示已发布相册中的可见图片；隐藏相册、隐藏图片及已删除图片的公开原图地址返回 404。后台通过独立的权限接口预览图片。

前台入口通过后台“导航管理”配置：选择要展示的位置，新增菜单项，类型选择“内置页面”，目标选择“相册”，保存菜单。也可使用“自定义链接”指向某个相册的 /albums/{id}。代码不自动插入导航项。

新增并登记了以下两个前向迁移，表及全部字段均有中文备注，带外键、索引及数据约束：

- 2026_12_17_000023_create_albums_table
- 2026_12_17_000024_create_photos_table

本次没有执行迁移。启用前由维护者手动执行：

~~~powershell
go run . migrate
~~~

前端及 SSR 资源已构建。部署或更新代码后需要重启后端；常驻 SSR 服务也需重启。

上传支持 JPEG、PNG、GIF，每张不超过 5 MiB，每批 1 至 8 张，单边不超过 10000 像素，总像素不超过 2400 万。服务器会校验实际图片数据，保留原文件及 GIF 动画。文件保存在默认 local 私有磁盘的 storage/app/private/albums/ 目录，不需要创建公开存储链接；备份时同时备份数据库和该目录。如果自定义 local 磁盘，请使用私有磁盘。

写操作在事务中重新检查管理员权限及邮箱验证要求，并按统一顺序锁定站点设置、操作者、相册及图片；相册元数据和图片分别校验版本，避免并发覆盖。整批上传失败会补偿删除本次文件；删除文件安排在数据库提交后，事务回滚保留原图。文件删除失败由框架报告，进程意外退出留下的无引用文件可定期执行以下命令清理，命令仅处理 albums 目录中超过 24 小时且数据库中无引用的文件：

~~~powershell
go run . photos:prune
~~~

清理命令本次未执行，未自动配置定时任务。相册媒体校验单元测试、前端交互测试、权限和输入校验及上传失败清理的非数据库测试已添加。发布、隐藏、原图访问、版本冲突、跨相册隔离、事务回滚和级联删除的数据库功能测试已编译；由于测试会自动执行迁移，本次没有运行。

## 爬虫管理与文章采集

后台入口为 `/admin/crawlers`，侧栏显示“爬虫管理”。可以新增网站来源、配置 CSS 选择器、启停来源、测试单篇文章提取、启动采集，以及查看任务进度和错误日志。来源支持名称搜索，采集结果支持标题搜索、未转入/已转入筛选和分页。超级管理员自动拥有权限；其他管理员需在用户组中分配 `crawlers.view` 和 `crawlers.manage`，管理权限包含查看权限。转入正式文章还需要 `posts.manage`。

新增并登记以下三个前向迁移，表与全部字段均有中文备注，包含外键、索引、版本和状态约束。**本次没有执行迁移。** 启用前备份数据库并停止应用写入，由维护者手动执行迁移，随后重启 Web 和队列进程。

- `2026_12_17_000025_create_crawler_sources_table`：网站来源与规则配置。
- `2026_12_17_000026_create_crawler_runs_table`：任务状态、规则快照、游标和失败日志。
- `2026_12_17_000027_create_crawled_articles_table`：待审核的采集文章及转入记录。

~~~powershell
go run . migrate
~~~

采集使用异步队列，默认使用已配置的 `database` 连接，不随其他任务的默认队列变化；可以通过 `.env` 的 `CRAWLER_QUEUE_CONNECTION` 指定其他已有的异步连接，不支持 `sync` 或 `discard`。修改环境配置后重启 Web 和队列。默认配置需要保持以下 worker 运行：

~~~powershell
go run . queue:work database
~~~

在“新增采集来源”中填写公开网站的入口地址，然后选择“列表采集”或“单篇采集”。列表采集从入口匹配文章链接，并按下一页规则继续发现文章；单篇采集直接提取入口文章。以 HTML 中文章位于 `.posts a`、下一页为 `a.next`、正文为 `article` 为例，可以配置：

| 配置 | 示例 | 说明 |
| --- | --- | --- |
| 文章链接选择器 | `.posts a` | 匹配具有 href 的文章链接，单篇模式不使用 |
| 下一页选择器 | `a.next` | 取第一个匹配链接，可留空 |
| 标题选择器 | `h1` | 取第一个匹配节点的文本 |
| 正文选择器 | `article` | 取第一个匹配节点的 HTML，服务端清洗 |
| 摘要选择器 | `meta[name=description]` | meta 读取 content，其他节点读取文本；留空从正文生成 |
| 移除元素选择器 | `.ad, .share, script` | 从匹配正文内移除对应节点，可留空 |

选择器需要按目标网站实际 HTML 调整。每个任务限 1–10 个列表页、1–50 篇文章，请求间隔为 500–10000 毫秒。保存来源后，在“测试提取”输入同站文章地址查看标题、摘要和清洗后的正文，测试不会入库；测试和启动任务均使用已保存规则。任务保留启动时的规则快照，后续修改来源配置不影响当前任务。

采集结果先写入 `crawled_articles`，不会直接发布。进入“采集文章”审核，可通过富文本编辑器修订标题、摘要和正文；保存修改后，选择分类并转入文章草稿，再到原有文章管理中设置 SEO、审核和发布，发布后沿用现有前台文章列表与详情页。转入时正文末尾附原文链接，文章作者为执行转入的管理员。

同一来源按规范化后的原文地址去重；重复采集会跳过已存在的记录，两个不同来源独立去重。转入使用事务、行锁和版本校验，重复提交返回原文章，不会重复创建。已转入采集记录保留并禁止直接修改/删除，应到正式文章中编辑；正式文章被删除后保留转入时间，不能再次转入。删除来源会级联删除该来源的任务和采集记录，已生成的正式文章保留；有活动任务时需先取消，才能删除来源。

任务分步骤执行，HTTP 请求在事务之外，持久化游标后释放队列等待请求间隔。启动和写入按来源加锁，单来源同时只允许一个活动任务；步骤使用 60 秒租约与执行标识，恢复时更换派发代次，阻止旧执行者或旧失败回调覆盖新状态。任务开始和写入前重新检查操作者权限，来源停用或账号失效会停止任务。取消后尚未完成的响应不会再写入采集记录。入队失败会记录失败状态；队列中断或租约到期后，可在任务页面恢复未完成任务。已走完游标且存在失败记录的任务需要重新启动采集，之前成功入库的地址会被去重。

当前支持公开网站的静态 HTML、常见字符编码和相对链接，不执行 JavaScript，不支持登录 Cookie。入口、分页、文章请求及重定向限制为同协议同域，仅支持 HTTP/HTTPS 默认端口；拒绝内网、回环及保留地址，并在拨号时校验 DNS 解析结果。单页原始响应上限 2 MiB。文章中的外链图片保留远程地址，不会下载到相册。界面和业务提示均使用语言包。

本次已验证不依赖数据库的权限、输入、HTTP 响应限制和提取清洗测试，并通过前端交互测试、类型检查及客户端/SSR 构建。数据库功能测试覆盖分页采集、去重、草稿转入、重复提交、事务回滚、跨来源隔离和取消/恢复代次；由于测试会自动执行迁移，当前仅编译，未运行，也未对真实目标网站进行采集联调。

## 侧栏模块显示设置

站点设置读取接口 GET /admin/settings 和更新接口 PUT /admin/settings 新增三个独立布尔字段：

- show_active_users：活跃用户。
- show_popular_posts：热门文章。
- show_latest_comments：最新评论。

三个开关默认开启；更新时传 false 关闭，未传的字段保持原值。更新仍需要原有站点设置表单字段和 version，并受 settings.manage 权限保护。保存使用事务、设置行锁和版本校验，并在事务内重新核验操作者权限，防止并发覆盖与撤权后写入。

首页及文章详情页的 Inertia sidebar 属性新增 visibility.active_users、visibility.popular_posts、visibility.latest_comments。关闭模块时对应数据返回空数组，且不再执行该模块的榜单查询。全关时不执行榜单查询；不修改文章列表与文章详情 JSON 接口的原有响应结构。

新增迁移 2026_12_17_000028_add_sidebar_display_settings，三个字段均有中文备注，旧数据默认全部开启。本轮未执行迁移；由维护者手动运行 go run . migrate 后重启服务。

后台“站点设置”（/admin/settings）的“侧栏模块”区域提供三个独立开关。保存后，新打开或刷新的首页和文章详情页按配置显示；关闭后整个模块连同标题和空态一起隐藏。三个模块全部关闭时保留侧栏原有内容，首页榜单仍位于“开始记录”下方。只读管理员可以查看配置，但不能操作或提交；保存失败时保留当前选择，成功后同步服务器返回的开关状态和版本号。旧页面数据未提供开关时默认显示。所有新增界面文案均在语言包中。

相关后端测试位于 tests/feature/sidebar_settings_test.go。无数据库测试覆盖配置读取、权限、输入验证、请求隔离及全关时跳过查询；数据库测试覆盖全部八种组合、首页与详情响应、遗漏字段保留、版本冲突和权限撤销，仅编译，不自动执行迁移。

前端测试位于 HomeCommunity.test.tsx 和 SiteCompletion.test.tsx，覆盖全部八种组合的首页与文章页显示、有数据及空数据时完整隐藏、旧数据兼容、开关提交、保存失败保留选择、成功后状态及版本同步、只读权限。当前 12 个文件的 91 个前端测试、独立 TypeScript 检查和客户端/SSR 构建通过。npm run check 的格式检查通过，其内置类型检查因无法正确读取依赖类型声明未通过；未修改检查配置。更新后重启后端和常驻 SSR 服务以加载新的语言包及资源。
