package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "photos", func(table *schema.Blueprint) {
		table.Comment("相册图片及展示信息，文件存储在私有磁盘并经权限检查后输出")
		table.ID().Comment("图片主键")
		table.ForeignID("album_id").Comment("所属相册 ID，关联 albums.id，相册删除时级联删除图片记录").References("albums").CascadeOnDelete()
		table.String("title").Length(120).Default("").Comment("图片标题，最多 120 字符")
		table.String("alt_text").Length(200).Default("").Comment("图片替代文本，供读屏和图片加载失败时展示")
		table.String("caption").Length(1000).Default("").Comment("图片说明，以纯文本展示")
		table.String("path").Length(255).Unique().Comment("私有 local 磁盘中的随机文件路径，不接收用户自定义路径")
		table.String("mime_type").Length(30).Comment("根据实际文件解码确认的 MIME 类型")
		table.BigInteger("size").Comment("图片文件大小，单位字节")
		table.Integer("width").Comment("图片宽度，单位像素")
		table.Integer("height").Comment("图片高度，单位像素")
		table.Integer("sort_order").Default(0).Comment("图片排序值，越小越靠前，同值按主键升序；第一张可见图片作为相册封面")
		table.Boolean("is_visible").Default(true).Comment("是否允许前台展示，只有所属相册同时发布时才公开")
		table.BigInteger("version").Default(1).Comment("图片版本号，编辑和删除时校验以防并发覆盖")
		table.Timestamp("created_at").Comment("图片上传时间，UTC")
		table.Timestamp("updated_at").Comment("图片信息最后更新时间，UTC")
		table.Index("album_id", "is_visible", "sort_order", "id")
		table.Check("photos_dimensions_size_check", "width > 0 AND height > 0 AND size > 0")
		table.Check("photos_version_sort_check", "version >= 1 AND sort_order >= 0 AND sort_order <= 10000")
		table.Check("photos_mime_type_check", "mime_type IN ('image/jpeg', 'image/png', 'image/gif')")
	})
}
