import { Form } from '@inertiajs/react';
import { useId, type ReactNode } from 'react';
import { Alan, BosDurum, dugmeSiniflari, Kart, Uyari } from '../../components/Arayuz';
import { management, type EventSummary } from '../../components/Etkinlik';
import { Errors, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

const ogunler = { kahvalti: 'Kahvaltı', ogle: 'Öğle yemeği', aksam: 'Akşam yemeği', ara_ogun: 'Ara öğün', ikram: 'İkram' };

type Secenek = { id: number; name: string };
type Yemek = {
    id: number;
    served_at: string;
    kind: keyof typeof ogunler;
    headcount: number;
    note: string;
    responsible_user_id: number | null;
    responsible_name: string;
};
type CalismaAlani = Secenek & { location: string; capacity: number };
type Tahsis = {
    id: number;
    workspace_id: number;
    team_id: number;
    team_name: string;
    starts_at: string;
    ends_at: string;
    member_count: number;
};
type LojistikSayfasi = {
    event: EventSummary;
    time_zone: string;
    meals: Yemek[];
    workspaces: CalismaAlani[];
    allocations: Tahsis[];
    organizers: Secenek[];
    teams: Secenek[];
    read_only: boolean;
};

const kontrol = `${inputClass} min-w-0 max-w-full`;
const gunBicimi = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeZone: 'UTC' });

function KayitFormu({ action, duzenle, children }: { action: string; duzenle?: boolean; children: ReactNode }) {
    return (
        <Form action={action} method={duzenle ? 'put' : 'post'} resetOnSuccess={!duzenle} options={{ preserveScroll: true }} className="space-y-3">
            {({ processing, errors }) => (
                <>
                    <Errors errors={errors} />
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">{children}</div>
                    <button type="submit" className={dugmeSiniflari('birincil', 'sm')} disabled={processing}>
                        {duzenle ? 'Kaydet' : 'Ekle'}
                    </button>
                </>
            )}
        </Form>
    );
}

function SilmeFormu({ action, baslik }: { action: string; baslik: string }) {
    return (
        <Form action={action} method="delete" options={{ preserveScroll: true }} className="space-y-2">
            {({ processing, errors }) => (
                <>
                    <Errors errors={errors} />
                    <OnayDugmesi disabled={processing} className={dugmeSiniflari('tehlike', 'sm')} baslik={baslik}
                        aciklama="Bu işlem geri alınamaz." onayMetni="Sil">Sil</OnayDugmesi>
                </>
            )}
        </Form>
    );
}

// Kayıtlı saatte saniye varsa korunur; yoksa alan yalnız saat ve dakika gösterir.
function saatAdimi(deger?: string) {
    return deger && deger.slice(17, 19) !== '00' ? 1 : undefined;
}

function YemekAlanlari({ yemek, sorumlular }: { yemek?: Yemek; sorumlular: Secenek[] }) {
    const id = useId();
    const eskiSorumlu = yemek?.responsible_user_id && !sorumlular.some((kisi) => kisi.id === yemek.responsible_user_id);
    return (
        <>
            <Alan label="Servis saati" htmlFor={`${id}-zaman`} required>
                <input id={`${id}-zaman`} name="served_at" type="datetime-local" step={saatAdimi(yemek?.served_at)} className={kontrol}
                    defaultValue={yemek?.served_at.slice(0, 19)} required />
            </Alan>
            <Alan label="Öğün" htmlFor={`${id}-ogun`} required>
                <select id={`${id}-ogun`} name="kind" className={kontrol} defaultValue={yemek?.kind ?? 'ogle'} required>
                    {Object.entries(ogunler).map(([deger, ad]) => <option key={deger} value={deger}>{ad}</option>)}
                </select>
            </Alan>
            <Alan label="Kişi sayısı" htmlFor={`${id}-kisi`} required>
                <input id={`${id}-kisi`} name="headcount" type="number" min={1} max={10000} className={kontrol}
                    defaultValue={yemek?.headcount} required />
            </Alan>
            <Alan label="Sorumlu organizatör" htmlFor={`${id}-sorumlu`}>
                <select id={`${id}-sorumlu`} name="responsible_user_id" className={kontrol} defaultValue={yemek?.responsible_user_id ?? ''}>
                    <option value="">Seçilmedi</option>
                    {eskiSorumlu && <option value={yemek.responsible_user_id!}>{yemek.responsible_name || 'Önceki sorumlu'} (etkin değil)</option>}
                    {sorumlular.map((kisi) => <option key={kisi.id} value={kisi.id}>{kisi.name}</option>)}
                </select>
            </Alan>
            <Alan label="Not" htmlFor={`${id}-not`} className="sm:col-span-2">
                <textarea id={`${id}-not`} name="note" maxLength={500} rows={2} className={kontrol} defaultValue={yemek?.note} />
            </Alan>
        </>
    );
}

function CalismaAlaniAlanlari({ alan }: { alan?: CalismaAlani }) {
    const id = useId();
    return (
        <>
            <Alan label="Alan adı" htmlFor={`${id}-ad`} required>
                <input id={`${id}-ad`} name="name" maxLength={100} className={kontrol} defaultValue={alan?.name} required />
            </Alan>
            <Alan label="Konum" htmlFor={`${id}-konum`}>
                <input id={`${id}-konum`} name="location" maxLength={200} className={kontrol} defaultValue={alan?.location} />
            </Alan>
            <Alan label="Kapasite" htmlFor={`${id}-kapasite`} required>
                <input id={`${id}-kapasite`} name="capacity" type="number" min={1} max={1000} className={kontrol}
                    defaultValue={alan?.capacity} required />
            </Alan>
        </>
    );
}

function TahsisAlanlari({ alan, alanlar, takimlar, tahsis }: {
    alan: CalismaAlani; alanlar: CalismaAlani[]; takimlar: Secenek[]; tahsis?: Tahsis;
}) {
    const id = useId();
    return (
        <>
            <Alan label="Çalışma alanı" htmlFor={`${id}-alan`} required>
                <select id={`${id}-alan`} name="workspace_id" className={kontrol} defaultValue={alan.id} required>
                    {alanlar.map((secenek) => <option key={secenek.id} value={secenek.id}>{secenek.name}</option>)}
                </select>
            </Alan>
            <Alan label="Takım" htmlFor={`${id}-takim`} required>
                <select id={`${id}-takim`} name="team_id" className={kontrol} defaultValue={tahsis?.team_id ?? ''} required>
                    <option value="">Takım seçin</option>
                    {takimlar.map((takim) => <option key={takim.id} value={takim.id}>{takim.name}</option>)}
                </select>
            </Alan>
            <Alan label="Başlangıç" htmlFor={`${id}-baslangic`} required>
                <input id={`${id}-baslangic`} name="starts_at" type="datetime-local" step={saatAdimi(tahsis?.starts_at)} className={kontrol}
                    defaultValue={tahsis?.starts_at.slice(0, 19)} required />
            </Alan>
            <Alan label="Bitiş" htmlFor={`${id}-bitis`} required>
                <input id={`${id}-bitis`} name="ends_at" type="datetime-local" step={saatAdimi(tahsis?.ends_at)} className={kontrol}
                    defaultValue={tahsis?.ends_at.slice(0, 19)} required />
            </Alan>
        </>
    );
}

export default function Lojistik({ page }: { page: LojistikSayfasi }) {
    const base = `${management}/${page.event.id}/lojistik`;
    const gunler = new Map<string, Yemek[]>();
    for (const yemek of page.meals) {
        const gun = yemek.served_at.slice(0, 10);
        const liste = gunler.get(gun) ?? [];
        liste.push(yemek);
        gunler.set(gun, liste);
    }
    const tahsisler = new Map<number, Tahsis[]>();
    for (const tahsis of page.allocations) {
        const liste = tahsisler.get(tahsis.workspace_id) ?? [];
        liste.push(tahsis);
        tahsisler.set(tahsis.workspace_id, liste);
    }
    const tarih = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'medium', timeStyle: 'short', timeZone: page.time_zone });

    return (
        <Shell title={`${page.event.name} — Yemek ve çalışma alanları`} description={`Saat dilimi ${page.time_zone}`}>
            <div className="min-w-0 space-y-8 [overflow-wrap:anywhere]">
                {page.read_only && <Uyari ton="bilgi">Etkinlik arşivlendi. Lojistik kayıtları salt okunur.</Uyari>}
                <section className="space-y-4" aria-labelledby="yemek-plani">
                    <h2 id="yemek-plani" className="text-xl font-semibold">Yemek ve ikram planı</h2>
                    {!page.read_only && (
                        <Kart className="space-y-3">
                            <h3 className="font-semibold">Yemek ekle</h3>
                            <KayitFormu action={`${base}/yemekler`}><YemekAlanlari sorumlular={page.organizers} /></KayitFormu>
                        </Kart>
                    )}
                    {gunler.size === 0 && <BosDurum title="Yemek planı boş" />}
                    {[...gunler].map(([gun, yemekler]) => (
                        <Kart key={gun} className="space-y-3">
                            <h3 className="font-semibold">{gunBicimi.format(new Date(gun))} · Toplam {yemekler.reduce((toplam, yemek) => toplam + yemek.headcount, 0)} porsiyon</h3>
                            <ul className="divide-y divide-cizgi">
                                {yemekler.map((yemek) => {
                                    const action = `${base}/yemekler/${yemek.id}`;
                                    return (
                                        <li key={yemek.id} className="space-y-2 py-3">
                                            <p className="font-medium">{yemek.served_at.slice(11, 16)} · {ogunler[yemek.kind]} · {yemek.headcount} kişi</p>
                                            {yemek.responsible_name && <p className="text-sm text-ikincil">Sorumlu {yemek.responsible_name}</p>}
                                            {yemek.note && <p className="whitespace-pre-wrap text-sm">{yemek.note}</p>}
                                            {!page.read_only && (
                                                <details className="space-y-3">
                                                    <summary className="cursor-pointer text-sm">Yemeği düzenle</summary>
                                                    <KayitFormu action={action} duzenle><YemekAlanlari yemek={yemek} sorumlular={page.organizers} /></KayitFormu>
                                                    <SilmeFormu action={action} baslik="Yemek kaydı silinsin mi?" />
                                                </details>
                                            )}
                                        </li>
                                    );
                                })}
                            </ul>
                        </Kart>
                    ))}
                </section>

                <section className="space-y-4" aria-labelledby="calisma-alanlari">
                    <h2 id="calisma-alanlari" className="text-xl font-semibold">Çalışma alanları</h2>
                    {!page.read_only && (
                        <Kart className="space-y-3">
                            <h3 className="font-semibold">Alan ekle</h3>
                            <KayitFormu action={`${base}/alanlar`}><CalismaAlaniAlanlari /></KayitFormu>
                        </Kart>
                    )}
                    {page.workspaces.length === 0 && <BosDurum title="Çalışma alanı yok" />}
                    {page.workspaces.map((alan) => {
                        const action = `${base}/alanlar/${alan.id}`;
                        const liste = tahsisler.get(alan.id) ?? [];
                        return (
                            <Kart key={alan.id} className="min-w-0 space-y-3">
                                <h3 className="font-semibold">{alan.name}</h3>
                                <p className="text-sm text-ikincil">{alan.location && `${alan.location} · `}Kapasite {alan.capacity} kişi</p>
                                {!page.read_only && (
                                    <details className="space-y-3">
                                        <summary className="cursor-pointer text-sm">Alanı düzenle</summary>
                                        <KayitFormu action={action} duzenle><CalismaAlaniAlanlari alan={alan} /></KayitFormu>
                                        {liste.length === 0 ? <SilmeFormu action={action} baslik="Çalışma alanı silinsin mi?" /> :
                                            <p className="text-sm text-ikincil">Tahsisli alan silinemez. Önce tahsisleri silin.</p>}
                                    </details>
                                )}
                                {liste.length === 0 && <p className="text-sm text-ikincil">Bu alanda tahsis yok.</p>}
                                {liste.length > 0 && (
                                    <ul className="divide-y divide-cizgi">
                                        {liste.map((tahsis) => {
                                            const tahsisYolu = `${base}/tahsisler/${tahsis.id}`;
                                            return (
                                                <li key={tahsis.id} className="space-y-2 py-3">
                                                    <p className="font-medium">{tahsis.team_name} · {tahsis.member_count}/{alan.capacity} kişi</p>
                                                    <p className="text-sm text-ikincil">{tarih.formatRange(new Date(tahsis.starts_at), new Date(tahsis.ends_at))}</p>
                                                    {tahsis.member_count > alan.capacity && <Uyari ton="uyari">Kapasite aşıldı.</Uyari>}
                                                    {!page.read_only && (
                                                        <details className="space-y-3">
                                                            <summary className="cursor-pointer text-sm">Tahsisi düzenle</summary>
                                                            <KayitFormu action={tahsisYolu} duzenle>
                                                                <TahsisAlanlari alan={alan} alanlar={page.workspaces} takimlar={page.teams} tahsis={tahsis} />
                                                            </KayitFormu>
                                                            <SilmeFormu action={tahsisYolu} baslik="Alan tahsisi silinsin mi?" />
                                                        </details>
                                                    )}
                                                </li>
                                            );
                                        })}
                                    </ul>
                                )}
                                {!page.read_only && (page.teams.length > 0 ? (
                                    <details className="space-y-3">
                                        <summary className="cursor-pointer text-sm">Tahsis ekle</summary>
                                        <KayitFormu action={`${base}/tahsisler`}>
                                            <TahsisAlanlari alan={alan} alanlar={page.workspaces} takimlar={page.teams} />
                                        </KayitFormu>
                                    </details>
                                ) : <p className="text-sm text-ikincil">Tahsis için önce bir takım oluşturun.</p>)}
                            </Kart>
                        );
                    })}
                </section>
            </div>
        </Shell>
    );
}
