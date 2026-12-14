import { Form, Link, usePage } from '@inertiajs/react';
import { management } from '../../components/Etkinlik';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type ThemeData = {
    title: string;
    description: string;
    reveal_at: string;
};

type Extension = {
    id: number;
    extended_until: string;
    reason: string;
    created_by_name: string;
    created_at: string;
};

type PageData = {
    event: { id: number; slug: string; name: string; status: string; submission_closes_at: string };
    time_zone: string;
    theme: ThemeData | null;
    is_revealed: boolean;
    can_edit_theme: boolean;
    effective_submission_deadline: string;
    extensions: Extension[];
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Tema({ page }: { page: PageData }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `${management}/${page.event.id}`;
    const readOnly = page.event.status === 'archived';

    return (
        <Shell title={`${page.event.name} — Tema ve Süre Uzatma`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/takimlar`}>Takımlar</Link>
            </div>

            <Errors errors={errors} />

            <section className="space-y-4 rounded-lg border border-cizgi bg-kart p-4">
                <h2 className="text-lg font-semibold">Game Jam Teması</h2>
                <p className="text-sm text-ikincil">
                    Tema belirlenen açıklama zamanı gelene kadar yalnızca bu etkinliğin organizatörlerine görünür. Açıklandıktan sonra değiştirilemez.
                </p>
                {page.is_revealed && (
                    <p className="rounded bg-zemin-ikincil p-3 text-sm font-medium">
                        Tema açıklandı ({page.theme && formatDate(page.theme.reveal_at, page.time_zone)}). Artık salt okunurdur.
                    </p>
                )}

                <Form action={`${base}/tema`} method="post" className="max-w-2xl space-y-3">
                    {({ processing }) => (
                        <fieldset className="space-y-3" disabled={!page.can_edit_theme}>
                            <label className="block space-y-1">
                                <span>Tema başlığı</span>
                                <input className={inputClass} name="title" defaultValue={page.theme?.title ?? ''} maxLength={200} required />
                            </label>
                            <label className="block space-y-1">
                                <span>Tema açıklaması</span>
                                <textarea className={inputClass} name="description" rows={4} defaultValue={page.theme?.description ?? ''} maxLength={5000} required />
                            </label>
                            <label className="block space-y-1">
                                <span>Açıklanma zamanı (RFC3339, ör. 2027-03-14T18:00:00+03:00)</span>
                                <input className={inputClass} name="reveal_at" defaultValue={page.theme?.reveal_at ?? ''} placeholder="2027-03-14T18:00:00+03:00" required />
                            </label>
                            {page.can_edit_theme && (
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Kaydediliyor...' : 'Temayı kaydet'}
                                </button>
                            )}
                        </fieldset>
                    )}
                </Form>
            </section>

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Teslim süresi uzatma</h2>
                <p className="text-sm text-ikincil">
                    Planlanan teslim son tarihi: <strong>{formatDate(page.event.submission_closes_at, page.time_zone)}</strong>
                    <br />
                    Geçerli (uzatmalar dahil) son tarih: <strong>{formatDate(page.effective_submission_deadline, page.time_zone)}</strong>
                </p>

                {!readOnly && (
                    <Form action={`${base}/tema/sure-uzat`} method="post" className="max-w-2xl space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Yeni teslim son tarihi (RFC3339)</span>
                                    <input className={inputClass} name="extended_until" placeholder="2027-03-16T15:00:00+03:00" required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Uzatma gerekçesi (zorunlu)</span>
                                    <input className={inputClass} name="reason" maxLength={500} required />
                                </label>
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Kaydediliyor...' : 'Süreyi uzat'}
                                </button>
                            </>
                        )}
                    </Form>
                )}

                <div className="space-y-2">
                    <h3 className="font-semibold">Süre uzatma geçmişi</h3>
                    {page.extensions.length === 0 ? (
                        <p className="text-sm text-ikincil">Henüz süre uzatma kaydı yok.</p>
                    ) : (
                        <ul className="divide-y divide-cizgi text-sm">
                            {page.extensions.map((ext) => (
                                <li key={ext.id} className="py-2">
                                    <strong>{formatDate(ext.extended_until, page.time_zone)}</strong> · {ext.reason} · {ext.created_by_name}
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
            </section>
        </Shell>
    );
}
