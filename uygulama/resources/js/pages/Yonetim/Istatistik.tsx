import { Link } from '@inertiajs/react';
import { CubukGrafik, DisaAktarBaglantilari } from '../../components/Grafik';
import { management, statuses } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type Row = {
    event_id: number; slug: string; name: string; event_year: number; status: keyof typeof statuses;
    submitted: number; selected: number; confirmed: number; acceptance_rate: string | null; participants: number;
    attendance_rate: string | null; training_hours: string; teams: number; games: number;
};
type Stats = { from_year: number; to_year: number; rows: Row[] };

export default function Istatistik({ stats }: { stats: Stats }) {
    const exportURL = `/yonetim/istatistik/disa-aktar?baslangic=${stats.from_year}&bitis=${stats.to_year}`;
    const label = (row: Row) => `${row.event_year} · ${row.name}`;
    return (
        <Shell title="Yıllar arası istatistik">
            <nav className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={management}>Etkinlikler</Link>
                <DisaAktarBaglantilari url={exportURL} />
            </nav>
            <form method="get" className="flex flex-wrap items-end gap-3" aria-label="Yıl aralığı">
                <label className="space-y-1">Başlangıç yılı
                    <input className={inputClass} name="baslangic" type="number" min={2000} max={2100} defaultValue={stats.from_year} />
                </label>
                <label className="space-y-1">Bitiş yılı
                    <input className={inputClass} name="bitis" type="number" min={2000} max={2100} defaultValue={stats.to_year} />
                </label>
                <button className={buttonClass} type="submit">Göster</button>
            </form>
            {!stats.rows.length && <p className="text-sm text-ikincil">Bu aralıkta etkinlik yok.</p>}
            {stats.rows.length > 0 && (
                <>
                    <div className="grid gap-6 lg:grid-cols-2">
                        <CubukGrafik title="Gönderilen başvuru" rows={stats.rows.map((r) => ({ label: label(r), count: r.submitted }))} />
                        <CubukGrafik title="Katılımcı" rows={stats.rows.map((r) => ({ label: label(r), count: r.participants }))} />
                        <CubukGrafik title="Takım" rows={stats.rows.map((r) => ({ label: label(r), count: r.teams }))} unit="takım" />
                        <CubukGrafik title="Oyun" rows={stats.rows.map((r) => ({ label: label(r), count: r.games }))} unit="oyun" />
                    </div>
                    <div className="tablo-kapsayici">
                        <table className="w-full text-left text-sm">
                            <thead>
                                <tr><th>Yıl</th><th>Etkinlik</th><th>Durum</th><th>Başvuru</th><th>Seçilen</th><th>Onaylayan</th>
                                    <th>Kabul oranı</th><th>Katılımcı</th><th>Devam</th><th>Eğitim saati</th><th>Takım</th><th>Oyun</th></tr>
                            </thead>
                            <tbody>
                                {stats.rows.map((r) => (
                                    <tr key={r.event_id}>
                                        <td>{r.event_year}</td>
                                        <td><Link className="underline" href={`${management}/${r.event_id}/istatistik`}>{r.name}</Link></td>
                                        <td>{statuses[r.status]}</td><td>{r.submitted}</td><td>{r.selected}</td><td>{r.confirmed}</td>
                                        <td>{r.acceptance_rate ? `%${r.acceptance_rate}` : '—'}</td><td>{r.participants}</td>
                                        <td>{r.attendance_rate ? `%${r.attendance_rate}` : '—'}</td><td>{r.training_hours}</td>
                                        <td>{r.teams}</td><td>{r.games}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </>
            )}
        </Shell>
    );
}
