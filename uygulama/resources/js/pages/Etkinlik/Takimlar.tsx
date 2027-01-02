import { Form, Link, usePage } from '@inertiajs/react';
import { AyarAlani } from '../../components/AyarAlani';
import { kategoriAdi, management } from '../../components/Etkinlik';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type TeamRules = {
    takim_sayisi: number;
    kategori_dagilimi: Record<string, number>;
};

type SnapshotMember = { user_id: number; public_name: string; category: string };
type SnapshotTeam = { index: number; slug: string; name: string; members: SnapshotMember[] };

type Run = {
    id: number;
    status: string;
    seed: string;
    rules_snapshot: TeamRules;
    result_snapshot: { teams: SnapshotTeam[] };
    reason: string;
    created_by_name: string;
    created_at: string;
};

type Member = {
    id: number;
    team_id: number;
    team_name: string;
    user_id: number;
    public_name: string;
    category: string;
    joined_at: string;
    left_at: string | null;
    departure_reason: string;
    changed_by_name: string;
};

type ActiveTeam = {
    id: number;
    slug: string;
    name: string;
    members: Member[];
    missing_by_category: Record<string, number>;
    is_understaffed: boolean;
};

type Unassigned = { user_id: number; public_name: string; category: string };
type MissingInput = {
    user_id: number;
    public_name: string;
    category: string;
    required_count: number;
    submitted_count: number;
    missing_count: number;
};

type Overview = {
    event: { id: number; slug: string; name: string; status: string };
    time_zone: string;
    rules: TeamRules | null;
    category_counts: Record<string, number>;
    active_teams: ActiveTeam[];
    understaffed_teams: ActiveTeam[];
    unassigned_participants: Unassigned[];
    runs: Run[];
    member_history: Member[];
    missing_inputs: MissingInput[];
};

const runStatusLabels: Record<string, string> = {
    preview: 'Ön izleme',
    applied: 'Uygulandı',
    discarded: 'İptal edildi',
    failed: 'Başarısız',
};

export default function Takimlar({ overview }: { overview: Overview }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `${management}/${overview.event.id}`;
    const readOnly = overview.event.status === 'archived';
    const defaultRulesJSON = overview.rules ? JSON.stringify(overview.rules) : '{"takim_sayisi":8,"kategori_dagilimi":{"programci":2,"tasarimci":1}}';

    return (
        <Shell title={`${overview.event.name} — Takımlar ve Yaratıcı Girdiler`}>

            <Errors errors={errors} />

            <section className="space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                <h2 className="text-lg font-semibold">Aktif katılımcı dağılımı ve ön izleme oluştur</h2>
                <p className="text-sm text-ikincil">
                    Mevcut katılımcılar:{' '}
                    {Object.keys(overview.category_counts).length === 0
                        ? 'Henüz aktif katılımcı yok.'
                        : Object.entries(overview.category_counts).map(([cat, cnt]) => `${kategoriAdi(cat)}: ${cnt}`).join(' · ')}
                </p>
                {!readOnly && (
                    <Form action={`${base}/takimlar/onizleme`} method="post" className="space-y-4">
                        {({ processing }) => (
                            <>
                                <AyarAlani
                                    settingKey="takim_kurallari"
                                    label="Takım kuralları"
                                    defaultValue={defaultRulesJSON}
                                    inputName="rules_json"
                                />
                                <label className="block max-w-xs space-y-1">
                                    <span className="text-sm font-medium text-murekkep">Tohum (seed, isteğe bağlı)</span>
                                    <input className={inputClass} name="seed" placeholder="Otomatik rastgele" maxLength={120} />
                                </label>
                                <div>
                                    <button type="submit" className={buttonClass} disabled={processing}>
                                        {processing ? 'Hazırlanıyor...' : 'Ön izleme / yeniden oluştur'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                )}
            </section>

            {overview.understaffed_teams.length > 0 && (
                <section role="alert" className="space-y-2 rounded-lg border border-uyari-cizgi bg-uyari-zemin p-4">
                    <h2 className="font-semibold text-uyari">Takım eksik kaldı uyarısı</h2>
                    <ul className="list-disc pl-5 text-sm text-uyari">
                        {overview.understaffed_teams.map((t) => (
                            <li key={t.id}>
                                <strong>{t.name}</strong>: eksik{' '}
                                {Object.entries(t.missing_by_category).map(([cat, n]) => `${n} ${cat}`).join(', ')}
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Aktif takımlar ({overview.active_teams.length})</h2>
                {overview.active_teams.length === 0 && <p className="text-sm text-ikincil">Henüz uygulanmış aktif takım yok.</p>}
                {!readOnly && overview.active_teams.length > 0 && <p className="text-sm text-ikincil">Taşımak veya çıkarmak için üyenin adına tıklayın.</p>}
                <div className="grid gap-4 md:grid-cols-2">
                    {overview.active_teams.map((team) => (
                        <div key={team.id} className="space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                            <div className="flex items-center justify-between gap-2">
                                <h3 className="font-semibold">{team.name}</h3>
                                <Link className="text-sm underline" href={`/etkinlikler/${overview.event.slug}/takim/${team.id}`}>
                                    Çalışma alanı
                                </Link>
                            </div>
                            <ul className="divide-y divide-cizgi text-sm">
                                {team.members.map((m) => (
                                    <li key={m.id}>
                                        {readOnly ? (
                                            <div className="flex justify-between py-2">
                                                <span>{m.public_name}</span>
                                                <span className="text-ikincil">{kategoriAdi(m.category)}</span>
                                            </div>
                                        ) : (
                                            <details className="katlanir uye-satiri">
                                                <summary>
                                                    <span>{m.public_name}</span>
                                                    <span className="text-ikincil">{kategoriAdi(m.category)}</span>
                                                </summary>
                                                <div className="flex flex-wrap gap-2 pb-3">
                                                    <Form action={`${base}/takimlar/tasi`} method="post" className="flex flex-wrap items-center gap-1">
                                                        {({ processing }) => (
                                                            <>
                                                                <input type="hidden" name="user_id" value={m.user_id} />
                                                                <select name="target_team_id" aria-label={`${m.public_name} için hedef takım`} className="rounded border border-cizgi-koyu px-2 py-1 text-xs" required>
                                                                    <option value="">Hedef takım</option>
                                                                    {overview.active_teams.filter((t) => t.id !== team.id).map((t) => (
                                                                        <option key={t.id} value={t.id}>{t.name}</option>
                                                                    ))}
                                                                </select>
                                                                <input name="reason" aria-label={`${m.public_name} için taşıma gerekçesi`} placeholder="Taşıma gerekçesi" className="rounded border border-cizgi-koyu px-2 py-1 text-xs" required />
                                                                <button type="submit" className="rounded bg-vurgu-koyu px-2 py-1 text-xs text-white" disabled={processing}>Taşı</button>
                                                            </>
                                                        )}
                                                    </Form>
                                                    <Form action={`${base}/takimlar/cikar`} method="post" className="flex items-center gap-1">
                                                        {({ processing }) => (
                                                            <>
                                                                <input type="hidden" name="user_id" value={m.user_id} />
                                                                <input name="reason" aria-label={`${m.public_name} için çıkarma gerekçesi`} placeholder="Çıkarma gerekçesi" className="rounded border border-cizgi-koyu px-2 py-1 text-xs" required />
                                                                <OnayDugmesi disabled={processing} className="rounded bg-hata px-2 py-1 text-xs text-white" baslik={`${m.public_name} takımdan çıkarılsın mı?`} aciklama="Takım alanına erişimi hemen kapanır. Kişi etkinlikte kalır, başka bir takıma eklenebilir." onayMetni="Takımdan çıkar">Çıkar</OnayDugmesi>
                                                            </>
                                                        )}
                                                    </Form>
                                                </div>
                                            </details>
                                        )}
                                    </li>
                                ))}
                            </ul>

                            {!readOnly && overview.unassigned_participants.length > 0 && (
                                <Form action={`${base}/takimlar/${team.id}/uye-ekle`} method="post" className="flex flex-wrap items-center gap-2 border-t border-cizgi pt-2">
                                    {({ processing }) => (
                                        <>
                                            <select name="user_id" aria-label={`${team.name} takımına eklenecek katılımcı`} className="rounded border border-cizgi-koyu px-2 py-1 text-xs" required>
                                                <option value="">Boşta katılımcı ekle</option>
                                                {overview.unassigned_participants.map((u) => (
                                                    <option key={u.user_id} value={u.user_id}>{u.public_name} ({kategoriAdi(u.category)})</option>
                                                ))}
                                            </select>
                                            <input name="reason" aria-label={`${team.name} takımına ekleme gerekçesi`} placeholder="Ekleme gerekçesi" className="rounded border border-cizgi-koyu px-2 py-1 text-xs" required />
                                            <button type="submit" className="rounded bg-vurgu-koyu px-2 py-1 text-xs text-white" disabled={processing}>Ekle</button>
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    ))}
                </div>

                {!readOnly && overview.active_teams.length >= 2 && (
                    <Form action={`${base}/takimlar/birlestir`} method="post" className="flex flex-wrap items-end gap-3 rounded-lg border border-cizgi bg-kart p-3">
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1 text-sm">
                                    <span>Kaynak takım (arşivlenir)</span>
                                    <select name="source_team_id" className={inputClass} required>
                                        <option value="">Seçin</option>
                                        {overview.active_teams.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
                                    </select>
                                </label>
                                <label className="block space-y-1 text-sm">
                                    <span>Hedef takım</span>
                                    <select name="target_team_id" className={inputClass} required>
                                        <option value="">Seçin</option>
                                        {overview.active_teams.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
                                    </select>
                                </label>
                                <label className="block space-y-1 text-sm">
                                    <span>Birleştirme gerekçesi</span>
                                    <input name="reason" className={inputClass} required />
                                </label>
                                <OnayDugmesi disabled={processing} baslik="Takımlar birleştirilsin mi?" aciklama="Kaynak takımın üyeleri hedef takıma geçer, kaynak takım arşivlenir. Birleştirme geri alınamaz." onayMetni="Birleştir">Takımları birleştir</OnayDugmesi>
                            </>
                        )}
                    </Form>
                )}
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Oluşturma geçmişi ve ön izlemeler</h2>
                {overview.runs.length === 0 && <p className="text-sm text-ikincil">Henüz takım oluşturma çalıştırması yok.</p>}
                <div className="space-y-3">
                    {overview.runs.map((run) => (
                        <div key={run.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3 text-sm">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <span>
                                    <strong>#{run.id}</strong> · {runStatusLabels[run.status] ?? run.status} · Tohum: <code>{run.seed}</code> · {run.created_by_name}
                                </span>
                                {!readOnly && run.status === 'preview' && (
                                    <Form action={`${base}/takim-uretimleri/${run.id}/uygula`} method="post">
                                        {({ processing }) => (
                                            <OnayDugmesi disabled={processing} baslik="Bu dağılım uygulansın mı?" aciklama={overview.active_teams.length > 0 ? `Şu anki ${overview.active_teams.length} takımın hepsi arşivlenir ve yerlerine bu dağılımdaki yeni takımlar kurulur. Eski takımların görev, devlog ve oyun sayfaları yeni takımlara taşınmaz.` : 'Takımlar bu dağılıma göre kurulur ve üyeler takım alanlarını görmeye başlar.'} onayMetni="Dağılımı uygula">Bu dağılımı uygula</OnayDugmesi>
                                        )}
                                    </Form>
                                )}
                            </div>
                            {run.reason && <p className="text-hata">{run.reason}</p>}
                            {run.result_snapshot.teams.length > 0 && (
                                <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
                                    {run.result_snapshot.teams.map((t) => (
                                        <div key={t.index} className="rounded bg-zemin p-2">
                                            <p className="font-medium">{t.name}</p>
                                            <ul className="text-xs text-ikincil">
                                                {t.members.map((m) => <li key={m.user_id}>{m.public_name} ({kategoriAdi(m.category)})</li>)}
                                            </ul>
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    ))}
                </div>
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Eksik yaratıcı girdi takibi</h2>
                <p className="text-sm text-ikincil">Yalnızca eksik girdi sayıları gösterilir; katılımcı girdi içerikleri burada yer almaz.</p>
                <div className="tablo-kapsayici">
                    <table className="w-full border-collapse text-left text-sm">
                        <thead>
                            <tr className="border-b border-cizgi">
                                <th className="py-2">Katılımcı</th>
                                <th className="py-2">Kategori</th>
                                <th className="py-2">Girilen / Gereken</th>
                                <th className="py-2">Eksik</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-cizgi">
                            {overview.missing_inputs.map((row) => (
                                <tr key={row.user_id}>
                                    <td className="py-2">{row.public_name}</td>
                                    <td className="py-2">{kategoriAdi(row.category)}</td>
                                    <td className="py-2">{row.submitted_count} / {row.required_count}</td>
                                    <td className="py-2 font-medium">{row.missing_count}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Üyelik değişiklik geçmişi</h2>
                <ul className="divide-y divide-cizgi text-sm">
                    {overview.member_history.map((h) => (
                        <li key={h.id} className="py-2">
                            <strong>{h.public_name}</strong> ({kategoriAdi(h.category)}) · {h.team_name} ·{' '}
                            {h.left_at ? `Ayrıldı (${h.departure_reason})` : 'Aktif'} · İşleyen: {h.changed_by_name}
                        </li>
                    ))}
                </ul>
            </section>
        </Shell>
    );
}
