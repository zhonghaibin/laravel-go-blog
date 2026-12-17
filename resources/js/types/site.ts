export interface Post {
    id: number;
    user_id: number;
    title: string;
    body: string;
    comments_enabled?: boolean;
    comments_count?: number;
    likes_count?: number;
    liked?: boolean;
    body_format: 'plain' | 'html';
    summary: string;
    category: string;
    status: 'draft' | 'published';
    published_at: string | null;
    excerpt: string;
    reading_minutes: number;
    seo_title: string;
    seo_description: string;
    seo_noindex: boolean;
    version: number;
    created_at: string;
    updated_at: string;
}

export interface Paginated<T> {
    data: T[];
    total: number;
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

export interface SharedProps {
    [key: string]: unknown;
    auth: {
        user: {
            id: number;
            name: string;
            is_admin: boolean;
            admin_permissions?: string[];
            can_access_admin?: boolean;
            admin_url?: string;
            avatar_url?: string;
            email_verified?: boolean;
            email?: string;
        } | null;
    };
    status?: string | null;
    site?: {
        name: string;
        description: string;
        footer_text: string;
        registration_open: boolean;
        comments_enabled?: boolean;
        require_email_verification?: boolean;
        mail_available?: boolean;
    };
    realtime?: { enabled: boolean; key: string; host: string; port: number; scheme: string };
    navigation?: NavigationItem[];
    categoryOptions?: Category[];
}

export interface ArticleHeading {
    id: string;
    text: string;
    level: number;
}

export interface Category {
    id: number;
    name: string;
    description: string;
    sort_order: number;
    is_visible: boolean;
    is_default: boolean;
    version: number;
    posts_count?: number;
}

export interface NavigationItem {
    id: number;
    label: string;
    kind: 'link' | 'category' | 'page' | 'static';
    url: string;
    href: string;
    rel: string;
    category_id: number | null;
    page_id?: number | null;
    static_key?: string;
    parent_id?: number | null;
    children_mode?: 'manual' | 'none' | 'categories';
    children?: NavigationItem[];
    position: 'header' | 'footer';
    sort_order: number;
    enabled: boolean;
    open_in_new_tab: boolean;
    version: number;
}

export interface SiteSettings {
    show_active_users?: boolean;
    show_popular_posts?: boolean;
    show_latest_comments?: boolean;
    require_email_verification?: boolean;
    comments_enabled?: boolean;
    comments_require_approval?: boolean;
    name: string;
    description: string;
    image: string;
    indexable: boolean;
    footer_text: string;
    registration_open: boolean;
    version: number;
}

export interface AccountUser {
    id: number;
    name: string;
    email: string;
    bio: string;
    avatar_url: string;
    website: string;
    profile_version: number;
    email_verified_at: string | null;
}

export type CommentStatus = 'pending' | 'approved' | 'rejected';
export interface Comment {
    likes_count?: number;
    liked?: boolean;
    id: number;
    post_id: number;
    parent_id: number | null;
    body: string;
    status: CommentStatus;
    version: number;
    removed_at: string | null;
    created_at: string;
    updated_at: string;
    author: { id: number; name: string; avatar_url: string };
    can_edit?: boolean;
    post_title?: string;
}
export interface Commenting {
    enabled: boolean;
    requires_verification: boolean;
    requires_approval: boolean;
}

export interface HomeSidebar {
    visibility?: {
        active_users?: boolean;
        popular_posts?: boolean;
        latest_comments?: boolean;
    };
    active_users: {
        id: number;
        name: string;
        avatar_url: string;
        posts_count: number;
        comments_count: number;
        activity_count: number;
    }[];
    popular_posts: {
        id: number;
        title: string;
        likes_count: number;
        comments_count: number;
    }[];
    latest_comments: {
        id: number;
        post_id: number;
        post_title: string;
        author_id: number;
        author_name: string;
        avatar_url: string;
        excerpt: string;
        created_at: string;
    }[];
}

export interface ContentPage {
    id: number;
    title: string;
    slug: string;
    body: string;
    body_format: 'plain' | 'html';
    summary: string;
    status: 'draft' | 'published';
    seo_title: string;
    seo_description: string;
    seo_noindex: boolean;
    published_at: string | null;
    updated_at: string;
    version: number;
    url: string;
}
export interface MailSettings {
    enabled: boolean;
    host: string;
    port: number;
    encryption: 'starttls' | 'tls' | 'none';
    username: string;
    from_address: string;
    from_name: string;
    version: number;
}
export interface EmailVerification {
    verified: boolean;
    verification_required: boolean;
    mail_available: boolean;
    resend_url: string;
}
export interface Message {
    id: number;
    subject: string;
    body: string;
    read_at: string | null;
    created_at: string;
    sender: { id: number; name: string; avatar_url: string };
    recipient: { id: number; name: string; avatar_url: string };
}

export type MessagePrivacy = 'everyone' | 'closed' | 'following' | 'mutual';
export type MessageReason = '' | 'login' | 'self' | 'verification' | 'unavailable' | 'closed' | 'following' | 'mutual';
export interface MemberRelationship {
    self: boolean;
    following: boolean;
    follows_you: boolean;
    blocked: boolean;
    can_follow: boolean;
    can_message: boolean;
    message_reason: MessageReason;
}
export interface ConnectedMember {
    id: number;
    name: string;
    avatar_url: string;
    bio?: string;
    relationship?: MemberRelationship;
}
export interface MessageRecipient {
    member: ConnectedMember;
    relationship: MemberRelationship;
}

export interface Album {
    id: number;
    title: string;
    description: string;
    status: 'draft' | 'published';
    sort_order: number;
    version: number;
    created_at: string;
    updated_at: string;
    photos_count: number;
    cover_url: string;
    url: string;
}
export interface GalleryPhoto {
    id: number;
    title: string;
    alt_text: string;
    caption: string;
    width: number;
    height: number;
    url: string;
}
export interface Photo extends GalleryPhoto {
    album_id: number;
    mime_type: string;
    size: number;
    sort_order: number;
    is_visible: boolean;
    version: number;
    created_at: string;
    updated_at: string;
}

export interface CrawlerRules {
    start_url: string;
    mode: 'list' | 'article';
    link_selector: string;
    next_selector: string;
    title_selector: string;
    body_selector: string;
    summary_selector: string;
    remove_selector: string;
    max_pages: number;
    max_articles: number;
    delay_ms: number;
}
export interface CrawlerSource {
    id: number;
    name: string;
    rules: CrawlerRules;
    enabled: boolean;
    version: number;
    created_at: string;
    updated_at: string;
}
export interface CrawlRun {
    id: number;
    source_id: number;
    requested_by: number | null;
    rules: CrawlerRules;
    status: 'queued' | 'running' | 'completed' | 'partial' | 'failed' | 'canceled';
    pages_count: number;
    processed_count: number;
    saved_count: number;
    skipped_count: number;
    failed_count: number;
    discovered_count: number;
    error_message: string;
    logs: { url: string; message: string }[];
    available_at: string;
    started_at: string | null;
    finished_at: string | null;
    version: number;
    created_at: string;
    updated_at: string;
}
export interface CrawledArticle {
    id: number;
    source_id: number;
    run_id: number;
    source_url: string;
    title: string;
    body: string;
    summary: string;
    post_id: number | null;
    imported_at: string | null;
    version: number;
    created_at: string;
    updated_at: string;
}
