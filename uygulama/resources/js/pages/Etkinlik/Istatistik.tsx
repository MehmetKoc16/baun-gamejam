import { Link } from '@inertiajs/react';
import { kategoriAdi, management, type EventSummary } from '../../components/Etkinlik';
import { CubukGrafik, DisaAktarBaglantilari, Sayac, type GrafikSatiri } from '../../components/Grafik';
import { type PayoutTotals, TotalsTable } from '../../components/Hakedis';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type Stats = {
    event: EventSummary;
    filter: { category: string; faculty_id: number };
    categories: string[];
    faculties: { id: number; name: string }[];
    applications: {
        submitted: number; draft: number; withdrawn: number; selected: number; waitlisted: number; rejected: number;
        confirmed: number; repeat: number; acceptance_rate: string | null;
    };
    by_category: GrafikSatiri[];
    by_faculty: GrafikSatiri[];
    by_department: GrafikSatiri[];
    by_class: GrafikSatiri[];
    attendance: {
        closed_sessions: number; participants: number; average_rate: string | null; meeting_threshold: number;
        threshold_percent: number; training_count: number; training_hours: string;
    };
    jam: { teams: number; games: number; submitted_games: number; published_games: number; jury_assignments: number; jury_completed: number };
    can_see_finance: boolean;
    budget: { totals: { currency: string; planned_income: string; actual_income: string; planned_expense: string; actual_expense: string; instructor_cost: string; balance: string }[] } | null;
    payouts: PayoutTotals[] | null;
};

export default function Istatistik({ stats }: { stats: Stats }) {
    const base = `${management}/${stats.event.id}`;
    const query = new URLSearchParams();
    if (stats.filter.category) query.set('kategori', stats.filter.category);
    if (stats.filter.faculty_id) query.set('fakulte', String(stats.filter.faculty_id));
    const exportURL = `${base}/istatistik/disa-aktar${query.size ? `?${query}` : ''}`;
    const a = stats.applications;

    return (
        <Shell title={`${stats.event.name} — İstatistik`}>
            <nav className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href="/yonetim/istatistik">Yıllar arası karşılaştırma</Link>
                <DisaAktarBaglantilari url={exportURL} />
            </nav>
            <form method="get" className="flex flex-wrap items-end gap-3" aria-label="İstatistik filtresi">
                <label className="space-y-1">Kategori
                    <select className={inputClass} name="kategori" defaultValue={stats.filter.category}>
                        <option value="">Tümü</option>
                        {stats.categories.map((c) => <option key={c} value={c}>{kategoriAdi(c)}</option>)}
                    </select>
                </label>
                <label className="space-y-1">Fakülte
                    <select className={inputClass} name="fakulte" defaultValue={stats.filter.faculty_id || ''}>
                        <option value="">Tümü</option>
                        {stats.faculties.map((f) => <option key={f.id} value={f.id}>{f.name}</option>)}
                    </select>
                </label>
                <button className={buttonClass} type="submit">Filtrele</button>
            </form>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Başvurular</h2>
                <dl className="grid gap-3 sm:grid-cols-4">
                    <Sayac label="Gönderilen" value={a.submitted} />
                    <Sayac label="Seçilen" value={a.selected} />
                    <Sayac label="Yedek" value={a.waitlisted} />
                    <Sayac label="Katılımı onaylayan" value={a.confirmed} />
                    <Sayac label="Kabul oranı" value={a.acceptance_rate ? `%${a.acceptance_rate}` : '—'} />
                    <Sayac label="Tekrar başvuran" value={a.repeat} />
                    <Sayac label="Geri çekilen" value={a.withdrawn} />
                    <Sayac label="Reddedilen" value={a.rejected} />
                </dl>
                <div className="grid gap-6 lg:grid-cols-2">
                    <CubukGrafik title="Kategoriye göre başvuru" rows={stats.by_category.map((r) => ({ ...r, label: kategoriAdi(r.label) }))} />
                    <CubukGrafik title="Fakülteye göre başvuru" rows={stats.by_faculty} />
                    <CubukGrafik title="Bölüme göre başvuru" rows={stats.by_department} />
                    <CubukGrafik title="Sınıfa göre başvuru" rows={stats.by_class} />
                </div>
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Kamp ve devam</h2>
                <dl className="grid gap-3 sm:grid-cols-4">
                    <Sayac label="Eğitim" value={stats.attendance.training_count} />
                    <Sayac label="Eğitim saati" value={stats.attendance.training_hours} />
                    <Sayac label="Ortalama devam" value={stats.attendance.average_rate ? `%${stats.attendance.average_rate}` : '—'} />
                    <Sayac label={`%${stats.attendance.threshold_percent} eşiğini geçen`} value={`${stats.attendance.meeting_threshold} / ${stats.attendance.participants}`} />
                </dl>
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Game Jam</h2>
                <dl className="grid gap-3 sm:grid-cols-3">
                    <Sayac label="Takım" value={stats.jam.teams} />
                    <Sayac label="Oyununu teslim eden takım" value={`${stats.jam.submitted_games} / ${stats.jam.teams}`} />
                    <Sayac label="Yayımlanan oyun" value={stats.jam.published_games} />
                    <Sayac label="Tamamlanan jüri ataması" value={`${stats.jam.jury_completed} / ${stats.jam.jury_assignments}`} />
                </dl>
            </section>

            {stats.can_see_finance && stats.budget && (
                <section className="space-y-3">
                    <h2 className="text-lg font-semibold">Mali özet</h2>
                    {stats.budget.totals?.map((t) => (
                        <dl key={t.currency} className="grid gap-3 sm:grid-cols-4">
                            <Sayac label={`Gelir (${t.currency})`} value={t.actual_income} />
                            <Sayac label={`Gider (${t.currency})`} value={t.actual_expense} />
                            <Sayac label={`Eğitmen ücreti (${t.currency})`} value={t.instructor_cost} />
                            <Sayac label={`Bakiye (${t.currency})`} value={t.balance} />
                        </dl>
                    ))}
                    <div className="space-y-2 pt-2">
                        <div className="flex flex-wrap items-baseline justify-between gap-2">
                            <h3 className="font-semibold">Eğitmen hakedişleri</h3>
                            <Link className="text-sm underline" href={`${base}/hakedisler`}>Kişi kişi gör</Link>
                        </div>
                        <TotalsTable totals={stats.payouts ?? []} />
                    </div>
                </section>
            )}
        </Shell>
    );
}
