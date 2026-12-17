import { locale, t } from '@/i18n';
import { EditorContent, useEditor, useEditorState } from '@tiptap/react';
import StarterKit from '@tiptap/starter-kit';
import Image from '@tiptap/extension-image';
import { useEffect, useState } from 'react';

interface Props {
    value: string;
    onChange: (html: string) => void;
    disabled?: boolean;
    error?: string;
}

export default function RichTextEditor({ value, onChange, disabled = false, error }: Props) {
    const [panel, setPanel] = useState<'link' | 'image' | null>(null);
    const [url, setURL] = useState('');
    const [alt, setAlt] = useState('');
    const [urlError, setURLError] = useState('');
    const editor = useEditor({
        immediatelyRender: false,
        extensions: [
            StarterKit.configure({
                heading: { levels: [2, 3, 4] },
                link: { openOnClick: false, protocols: ['http', 'https', 'mailto'] },
            }),
            Image.configure({ allowBase64: false, HTMLAttributes: { loading: 'lazy', referrerpolicy: 'no-referrer' } }),
        ],
        content: value,
        editorProps: {
            attributes: {
                id: 'body',
                class: 'rich-content editor-content',
                'data-placeholder': t('editor.placeholder'),
                role: 'textbox',
                'aria-label': t('editor.body_label'),
                'aria-invalid': error ? 'true' : 'false',
                'aria-multiline': 'true',
                'aria-describedby': 'body-help body-error',
            },
        },
        onUpdate: ({ editor: current }) => onChange(current.getHTML()),
    });
    const state = useEditorState({
        editor,
        selector: ({ editor: current }) =>
            current
                ? {
                      bold: current.isActive('bold'),
                      italic: current.isActive('italic'),
                      underline: current.isActive('underline'),
                      strike: current.isActive('strike'),
                      h2: current.isActive('heading', { level: 2 }),
                      h3: current.isActive('heading', { level: 3 }),
                      bullet: current.isActive('bulletList'),
                      ordered: current.isActive('orderedList'),
                      quote: current.isActive('blockquote'),
                      code: current.isActive('codeBlock'),
                      link: current.isActive('link'),
                      undo: current.can().undo(),
                      redo: current.can().redo(),
                      count: Array.from(current.getText()).length,
                  }
                : null,
    });
    useEffect(() => {
        editor?.setEditable(!disabled);
    }, [editor, disabled]);
    useEffect(() => {
        if (editor && editor.getHTML() !== value) editor.commands.setContent(value, { emitUpdate: false });
    }, [editor, value]);

    const openPanel = (kind: 'link' | 'image') => {
        setPanel(kind);
        setURL(kind === 'link' ? String(editor?.getAttributes('link').href ?? '') : '');
        setAlt('');
        setURLError('');
    };
    const insertURL = () => {
        if (!editor) return;
        try {
            const parsed = new URL(url.trim());
            const allowed = panel === 'image' ? ['https:', 'http:'] : ['https:', 'http:', 'mailto:'];
            if (!allowed.includes(parsed.protocol)) throw new Error('protocol');
            if (panel === 'image') editor.chain().focus().setImage({ src: parsed.href, alt: alt.trim() }).run();
            else editor.chain().focus().extendMarkRange('link').setLink({ href: parsed.href }).run();
            setPanel(null);
        } catch {
            setURLError(panel === 'image' ? t('editor.invalid_image_url') : t('editor.invalid_link_url'));
        }
    };
    const button = (label: string, title: string, action: () => void, active = false, unavailable = false) => (
        <button
            key={title}
            type="button"
            title={title}
            data-format={label}
            aria-label={title}
            aria-pressed={active}
            disabled={!editor || disabled || unavailable}
            className={active ? 'tool-button active' : 'tool-button'}
            onMouseDown={(event) => event.preventDefault()}
            onClick={action}
        >
            {label}
        </button>
    );

    return (
        <div className={`rich-editor${error ? ' has-error' : ''}`}>
            <div className="editor-toolbar" role="toolbar" aria-label={t('editor.format_label')}>
                {button(
                    'B',
                    t('editor.bold'),
                    () => {
                        editor?.chain().focus().toggleBold().run();
                    },
                    state?.bold,
                )}
                {button(
                    'I',
                    t('editor.italic'),
                    () => {
                        editor?.chain().focus().toggleItalic().run();
                    },
                    state?.italic,
                )}
                {button(
                    'U',
                    t('editor.underline'),
                    () => {
                        editor?.chain().focus().toggleUnderline().run();
                    },
                    state?.underline,
                )}
                {button(
                    'S',
                    t('editor.strike'),
                    () => {
                        editor?.chain().focus().toggleStrike().run();
                    },
                    state?.strike,
                )}
                <span className="tool-separator" />
                {button(
                    'H2',
                    t('editor.heading_two'),
                    () => {
                        editor?.chain().focus().toggleHeading({ level: 2 }).run();
                    },
                    state?.h2,
                )}
                {button(
                    'H3',
                    t('editor.heading_three'),
                    () => {
                        editor?.chain().focus().toggleHeading({ level: 3 }).run();
                    },
                    state?.h3,
                )}
                {button(
                    t('editor.bullet_label'),
                    t('editor.bullet_title'),
                    () => {
                        editor?.chain().focus().toggleBulletList().run();
                    },
                    state?.bullet,
                )}
                {button(
                    t('editor.ordered_label'),
                    t('editor.ordered_title'),
                    () => {
                        editor?.chain().focus().toggleOrderedList().run();
                    },
                    state?.ordered,
                )}
                {button(
                    '❞',
                    t('editor.quote'),
                    () => {
                        editor?.chain().focus().toggleBlockquote().run();
                    },
                    state?.quote,
                )}
                {button(
                    '</>',
                    t('editor.code'),
                    () => {
                        editor?.chain().focus().toggleCodeBlock().run();
                    },
                    state?.code,
                )}
                <span className="tool-separator" />
                {button(t('editor.link'), t('editor.insert_link'), () => openPanel('link'), state?.link)}
                {button(
                    t('editor.unlink_label'),
                    t('editor.unlink_title'),
                    () => {
                        editor?.chain().focus().unsetLink().run();
                    },
                    false,
                    !state?.link,
                )}
                {button(t('editor.image'), t('editor.insert_network_image'), () => openPanel('image'))}
                {button('—', t('editor.horizontal_rule'), () => {
                    editor?.chain().focus().setHorizontalRule().run();
                })}
                {button(t('editor.clear_label'), t('editor.clear_title'), () => {
                    editor?.chain().focus().unsetAllMarks().clearNodes().run();
                })}
                {button(
                    '↶',
                    t('editor.undo'),
                    () => {
                        editor?.chain().focus().undo().run();
                    },
                    false,
                    !state?.undo,
                )}
                {button(
                    '↷',
                    t('editor.redo'),
                    () => {
                        editor?.chain().focus().redo().run();
                    },
                    false,
                    !state?.redo,
                )}
            </div>
            {panel && (
                <div
                    className="url-panel"
                    role="group"
                    aria-label={panel === 'image' ? t('editor.insert_image') : t('editor.insert_link')}
                >
                    <label htmlFor="insert-url">
                        {panel === 'image' ? t('editor.image_url') : t('common.link_url')}
                    </label>
                    <input
                        id="insert-url"
                        type="url"
                        value={url}
                        maxLength={2048}
                        placeholder={t('editor.url_placeholder')}
                        autoFocus
                        onChange={(event) => setURL(event.target.value)}
                        onKeyDown={(event) => {
                            if (event.key === 'Enter') {
                                event.preventDefault();
                                insertURL();
                            }
                            if (event.key === 'Escape') {
                                event.preventDefault();
                                setPanel(null);
                            }
                        }}
                    />
                    {panel === 'image' && (
                        <input
                            aria-label={t('editor.image_alt')}
                            value={alt}
                            maxLength={200}
                            placeholder={t('editor.image_alt_placeholder')}
                            onChange={(event) => setAlt(event.target.value)}
                        />
                    )}
                    {urlError && (
                        <p className="field-error" role="alert">
                            {urlError}
                        </p>
                    )}
                    <div className="button-row">
                        <button type="button" className="button button-small" onClick={insertURL}>
                            {t('editor.insert')}
                        </button>
                        <button type="button" className="text-button" onClick={() => setPanel(null)}>
                            {t('common.cancel')}
                        </button>
                    </div>
                </div>
            )}
            {!editor && (
                <div className="editor-loading" role="status">
                    {t('editor.loading')}
                </div>
            )}
            <EditorContent editor={editor} />
            <div className="editor-status">
                <span id="body-help">{t('editor.help')}</span>
                <span className={(state?.count ?? 0) > 60000 ? 'danger-text' : ''}>
                    {t('editor.character_count', { count: (state?.count ?? 0).toLocaleString(locale) })}
                </span>
            </div>
        </div>
    );
}
