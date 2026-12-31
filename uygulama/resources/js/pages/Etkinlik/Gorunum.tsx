import { Form, Link } from '@inertiajs/react';
import { management, type EventSummary } from '../../components/Etkinlik';
import { localDate } from '../../components/Hakedis';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { fontLabels, layoutLabels, themeStyle, type VisualTheme } from '../../components/Tema';
import { YuklemeDurumu } from '../../components/YuklemeDurumu';

type ThemePage = { event: EventSummary; versions: VisualTheme[]; archived_theme_version: number | null; fonts: string[]; layouts: string[] };

const images = [
    { kind: 'logo', field: 'logo', label: 'Logo', flag: 'has_logo' },
    { kind: 'kapak', field: 'cover', label: 'Kapak görseli', flag: 'has_cover' },
    { kind: 'arka_plan', field: 'background', label: 'Arka plan görseli', flag: 'has_background' },
] as const;

export default function Gorunum({ page }: { page: ThemePage }) {
    const base = `${management}/${page.event.id}`;
    const current = page.versions[0];
    const readOnly = page.event.status === 'archived';

    return (
        <Shell title={`${page.event.name} — Görsel tema`}>
            <nav className="flex flex-wrap gap-4 text-sm">
                <a className="underline" href={`/${page.event.status === 'archived' ? 'arsiv' : 'etkinlikler'}/${page.event.slug}`}>Herkese açık sayfa</a>
            </nav>
            {page.archived_theme_version && (
                <p className="text-sm">Arşiv kaydı tema sürümü {page.archived_theme_version} ile sabitlendi; yeni sürümler arşivi değiştirmez.</p>
            )}
            {current && (
                <section className="space-y-2">
                    <h2 className="text-lg font-semibold">Önizleme (sürüm {current.version_no})</h2>
                    <div className="space-y-2 rounded border p-4" style={themeStyle(current)}>
                        {current.has_logo && <img src={`${base}/gorunum/${current.id}/logo`} alt={`${page.event.name} logosu`} className="h-16" />}
                        <p className="text-xl font-semibold">{page.event.name}</p>
                        <p><span className="rounded px-2 py-1 text-white" style={{ backgroundColor: current.primary_color }}>Ana renk</span>
                            {' '}<span className="rounded border-2 px-2 py-1" style={{ borderColor: current.accent_color }}>Vurgu</span></p>
                    </div>
                </section>
            )}
            {!readOnly && (
                <Form action={`${base}/gorunum`} method="post" className="space-y-3">
                    {({ processing, progress, errors }) => (
                        <>
                            <Errors errors={errors} />
                            <div className="grid gap-3 sm:grid-cols-2">
                                {([['primary_color', 'Ana renk', '#1e3a8a'], ['accent_color', 'Vurgu rengi', '#b45309'],
                                    ['background_color', 'Arka plan rengi', '#ffffff'], ['text_color', 'Metin rengi', '#0f172a']] as const).map(([name, label, fallback]) => (
                                    <label key={name} className="space-y-1">{label}
                                        <input className={inputClass} name={name} type="color" defaultValue={current?.[name] ?? fallback} required />
                                    </label>
                                ))}
                                <label className="space-y-1">Yazı tipi
                                    <select className={inputClass} name="font_family" defaultValue={current?.font_family ?? 'sans'}>
                                        {page.fonts.map((f) => <option key={f} value={f}>{fontLabels[f] ?? f}</option>)}
                                    </select>
                                </label>
                                <label className="space-y-1">Düzen
                                    <select className={inputClass} name="layout" defaultValue={current?.layout ?? 'klasik'}>
                                        {page.layouts.map((l) => <option key={l} value={l}>{layoutLabels[l] ?? l}</option>)}
                                    </select>
                                </label>
                                {images.map((image) => (
                                    <div key={image.kind} className="space-y-1">
                                        <label className="space-y-1">{image.label} (JPEG/PNG)
                                            <input className={inputClass} name={image.field} type="file" accept="image/jpeg,image/png" />
                                        </label>
                                        {current?.[image.flag] && (
                                            <label className="flex items-center gap-2 text-sm">
                                                <input type="checkbox" name="remove[]" value={image.kind} /> Mevcut görseli kaldır
                                            </label>
                                        )}
                                    </div>
                                ))}
                            </div>
                            <p className="text-sm text-ikincil">
                                Vurgu rengi ana düğmede ve rotadaki güncel aşamada, ana renk tamamlanan aşamalarda ve bilgi kartının üst çizgisinde,
                                arka plan ve metin rengi bilgi kartında görünür. Kapak görseli sayfanın başındaki manzaranın yerini alır.
                            </p>
                            <p className="text-sm text-ikincil">Metin/arka plan kontrastı en az 4.5:1, ana renk/arka plan en az 3:1 olmalıdır.</p>
                            <YuklemeDurumu progress={progress} />
                            <button className={buttonClass} type="submit" disabled={processing}>Yeni sürüm olarak kaydet</button>
                        </>
                    )}
                </Form>
            )}
            <section className="space-y-2">
                <h2 className="text-lg font-semibold">Sürüm geçmişi</h2>
                <ul className="space-y-1 text-sm">
                    {page.versions.map((v) => (
                        <li key={v.id} className="flex items-center gap-2">
                            <span aria-hidden className="inline-block h-4 w-4 rounded" style={{ backgroundColor: v.primary_color }} />
                            Sürüm {v.version_no} · {fontLabels[v.font_family]} · {layoutLabels[v.layout]} · {localDate(v.created_at)}
                        </li>
                    ))}
                </ul>
            </section>
        </Shell>
    );
}
