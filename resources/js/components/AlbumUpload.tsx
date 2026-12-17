import { useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import AdminFormErrors from '@/components/AdminFormErrors';
import { t } from '@/i18n';

export default function AlbumUpload({ albumID }: { albumID: number }) {
    const form = useForm({ photos: [] as File[] });
    const input = useRef<HTMLInputElement>(null);
    const posting = useRef(false);
    const [previews, setPreviews] = useState<{ url: string; name: string }[]>([]);
    useEffect(() => {
        const images = form.data.photos.map((file) => ({ name: file.name, url: URL.createObjectURL(file) }));
        setPreviews(images);
        return () => images.forEach((image) => URL.revokeObjectURL(image.url));
    }, [form.data.photos]);
    return (
        <section className="admin-card">
            <h2>{t('albums.upload')}</h2>
            <p className="field-hint" id="album-upload-hint">
                {t('albums.upload_hint')}
            </p>
            <form
                className="admin-form"
                encType="multipart/form-data"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (posting.current || form.processing || !form.data.photos.length) return;
                    posting.current = true;
                    form.post('/admin/albums/' + albumID + '/photos', {
                        forceFormData: true,
                        preserveScroll: true,
                        onSuccess: () => {
                            form.reset();
                            if (input.current) input.current.value = '';
                        },
                        onFinish: () => {
                            posting.current = false;
                        },
                    });
                }}
            >
                <fieldset className="admin-form-fields" disabled={form.processing}>
                    <AdminFormErrors errors={form.errors} />
                    <label htmlFor="album-uploads">{t('albums.choose_files')}</label>
                    <input
                        ref={input}
                        id="album-uploads"
                        type="file"
                        name="photos[]"
                        multiple
                        required
                        accept="image/jpeg,image/png,image/gif"
                        aria-describedby="album-upload-hint"
                        onChange={(event) => {
                            const files = [...(event.target.files ?? [])];
                            form.clearErrors();
                            if (files.length > 8 || files.some((file) => file.size > 5 * 1024 * 1024)) {
                                form.setError('photos', t('albums.select_error'));
                                form.setData('photos', []);
                                event.target.value = '';
                                return;
                            }
                            form.setData('photos', files);
                        }}
                    />
                    {previews.length > 0 && (
                        <>
                            <p>{t('albums.selected', { count: previews.length })}</p>
                            <div className="album-upload-previews">
                                {previews.map((image) => (
                                    <img key={image.url} src={image.url} alt={image.name} />
                                ))}
                            </div>
                        </>
                    )}
                    {form.progress?.percentage !== undefined && (
                        <p role="status">{t('albums.upload_progress', { percent: form.progress.percentage })}</p>
                    )}
                    <button className="button button-small" disabled={form.processing || !form.data.photos.length}>
                        {form.processing ? t('albums.uploading') : t('albums.upload')}
                    </button>
                </fieldset>
            </form>
        </section>
    );
}
