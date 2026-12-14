import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { management, type EventSummary } from '../../components/Etkinlik';
import { DisaAktarBaglantilari } from '../../components/Grafik';
import { localDate } from '../../components/Hakedis';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Sponsor = {
    id: number;
    name: string;
    level: string;
    category: string;
    support_type: string;
    in_kind_description: string;
    website_url: string;
    contact_name: string;
    contact_email: string;
    contact_phone: string;
    has_logo: boolean;
    is_public: boolean;
    income_totals: string;
};

type Line = {
    id: number;
    kind: 'gelir' | 'gider';
    category: string;
    title: string;
    currency: string;
    planned: string;
    actual: string;
    variance: string;
    entry_count: number;
};

type Totals = {
    currency: string;
    planned_income: string;
    actual_income: string;
    planned_expense: string;
    actual_expense: string;
    planned_instructor: string;
    instructor_cost: string;
    balance: string;
};

type Entry = {
    id: number;
    kind: 'gelir' | 'gider';
    line_id: number;
    line_title: string;
    category: string;
    sponsor_id: number | null;
    sponsor_name: string | null;
    amount: string;
    net_amount: string;
    currency: string;
    occurred_on: string;
    description: string;
    recorder_name: string;
    recorded_at: string;
    corrections: { id: number; amount_delta: string; reason: string; actor_name: string; recorded_at: string }[] | null;
    receipts: { id: number; original_filename: string; uploaded_at: string }[] | null;
};

type BudgetPage = {
    event: EventSummary;
    sponsors: Sponsor[];
    summary: { lines: Line[]; totals: Totals[] };
    entries: Entry[];
    levels: string[];
    support_types: string[];
    categories: string[];
    read_only: boolean;
};

const levels: Record<string, string> = { ana: 'Ana sponsor', altin: 'Altın', gumus: 'Gümüş', bronz: 'Bronz', destekci: 'Destekçi' };
const supportTypes: Record<string, string> = { nakdi: 'Nakdi', ayni: 'Ayni', karma: 'Nakdi + ayni' };
const kinds = { gelir: 'Gelir', gider: 'Gider' };
const categories: Record<string, string> = {
    sponsorluk: 'Sponsorluk', kurum_destegi: 'Kurum desteği', bagis: 'Bağış', mekan: 'Mekân', yemek: 'Yemek',
    ekipman: 'Ekipman', ulasim: 'Ulaşım', odul: 'Ödül', tanitim: 'Tanıtım', egitmen: 'Eğitmen ücreti',
    konaklama: 'Konaklama', diger: 'Diğer',
};

function MoneyForm({ action, method = 'post', label, children }: { action: string; method?: 'post' | 'put'; label: string; children: ReactNode }) {
    return (
        <Form action={action} method={method} className="space-y-2" options={{ preserveScroll: true }}>
            {({ processing, errors }) => (
                <>
                    <Errors errors={errors} />
                    <div className="flex flex-wrap items-end gap-3">
                        {children}
                        <button className={buttonClass} type="submit" disabled={processing}>{label}</button>
                    </div>
                </>
            )}
        </Form>
    );
}

function SponsorFields({ page, sponsor }: { page: BudgetPage; sponsor?: Sponsor }) {
    return (
        <>
            <label className="space-y-1">Sponsor adı
                <input className={inputClass} name="name" maxLength={150} defaultValue={sponsor?.name} required />
            </label>
            <label className="space-y-1">Seviye
                <select className={inputClass} name="level" defaultValue={sponsor?.level ?? 'destekci'}>
                    {page.levels.map((level) => <option key={level} value={level}>{levels[level] ?? level}</option>)}
                </select>
            </label>
            <label className="space-y-1">Kategori
                <input className={inputClass} name="category" maxLength={80} defaultValue={sponsor?.category} />
            </label>
            <label className="space-y-1">Destek türü
                <select className={inputClass} name="support_type" defaultValue={sponsor?.support_type ?? 'nakdi'}>
                    {page.support_types.map((type) => <option key={type} value={type}>{supportTypes[type] ?? type}</option>)}
                </select>
            </label>
            <label className="space-y-1">Ayni destek açıklaması
                <input className={inputClass} name="in_kind_description" maxLength={500} defaultValue={sponsor?.in_kind_description} />
            </label>
            <label className="space-y-1">Web sitesi (https)
                <input className={inputClass} name="website_url" type="url" maxLength={500} defaultValue={sponsor?.website_url} />
            </label>
            <label className="space-y-1">İletişim kişisi
                <input className={inputClass} name="contact_name" maxLength={150} defaultValue={sponsor?.contact_name} />
            </label>
            <label className="space-y-1">İletişim e-postası
                <input className={inputClass} name="contact_email" type="email" maxLength={254} defaultValue={sponsor?.contact_email} />
            </label>
            <label className="space-y-1">İletişim telefonu
                <input className={inputClass} name="contact_phone" maxLength={40} defaultValue={sponsor?.contact_phone} />
            </label>
            <label className="space-y-1">Logo (JPEG/PNG)
                <input className={inputClass} name="logo" type="file" accept="image/jpeg,image/png" />
            </label>
            {sponsor?.has_logo && (
                <label className="flex items-center gap-2"><input type="checkbox" name="remove_logo" value="1" /> Logoyu kaldır</label>
            )}
            <label className="flex items-center gap-2">
                <input type="checkbox" name="is_public" value="1" defaultChecked={sponsor?.is_public} /> Herkese açık sayfada göster
            </label>
        </>
    );
}

export default function Butce({ page }: { page: BudgetPage }) {
    const base = `${management}/${page.event.id}`;
    const lines = page.summary.lines ?? [];
    const writable = !page.read_only;

    return (
        <Shell title={`${page.event.name} — Bütçe ve sponsorlar`}>
            <nav className="flex flex-wrap gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/hakedisler`}>Hakedişler</Link>
                <Link className="underline" href={`${base}/envanter`}>Envanter</Link>
                <DisaAktarBaglantilari url={`${base}/butce/disa-aktar`} />
            </nav>
            {page.read_only && <p className="rounded-lg border border-uyari-cizgi bg-uyari-zemin p-3 text-sm text-uyari">Etkinlik arşivlendi; mali kayıtlar salt okunur.</p>}

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Bütçe özeti (planlanan / gerçekleşen)</h2>
                {!page.summary.totals?.length && <p className="text-sm text-ikincil">Henüz bütçe kalemi yok.</p>}
                {page.summary.totals?.map((total) => (
                    <div key={total.currency} className="tablo-kapsayici">
                        <table className="w-full text-left text-sm">
                            <caption className="text-left font-medium">{total.currency}</caption>
                            <thead><tr><th>Başlık</th><th>Planlanan</th><th>Gerçekleşen</th></tr></thead>
                            <tbody>
                                <tr><td>Gelir</td><td>{total.planned_income}</td><td>{total.actual_income}</td></tr>
                                <tr><td>Gider</td><td>{total.planned_expense}</td><td>{total.actual_expense}</td></tr>
                                <tr><td>Eğitmen ücretleri (hakedişten)</td><td>{total.planned_instructor}</td><td>{total.instructor_cost}</td></tr>
                                <tr className="font-semibold"><td>Bakiye</td><td></td><td>{total.balance}</td></tr>
                            </tbody>
                        </table>
                    </div>
                ))}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Bütçe kalemleri</h2>
                {lines.map((line) => (
                    <details key={line.id} className="rounded-lg border border-cizgi bg-kart p-3 text-sm">
                        <summary className="cursor-pointer">
                            {kinds[line.kind]} · {categories[line.category] ?? line.category} · {line.title} — planlanan {line.planned} {line.currency},
                            gerçekleşen {line.actual}, fark {line.variance}
                        </summary>
                        {writable && (
                            <MoneyForm action={`${base}/butce/kalemler/${line.id}`} method="put" label="Kalemi güncelle">
                                <input type="hidden" name="kind" value={line.kind} />
                                <input type="hidden" name="currency" value={line.currency} />
                                <label className="space-y-1">Kategori
                                    <select className={inputClass} name="category" defaultValue={line.category}>
                                        {page.categories.map((c) => <option key={c} value={c}>{categories[c] ?? c}</option>)}
                                    </select>
                                </label>
                                <label className="space-y-1">Başlık<input className={inputClass} name="title" defaultValue={line.title} required /></label>
                                <label className="space-y-1">Planlanan tutar
                                    <input className={inputClass} name="planned_amount" inputMode="decimal" defaultValue={line.planned} required />
                                </label>
                            </MoneyForm>
                        )}
                    </details>
                ))}
                {writable && (
                    <MoneyForm action={`${base}/butce/kalemler`} label="Kalem ekle">
                        <label className="space-y-1">Tür
                            <select className={inputClass} name="kind" defaultValue="gider">
                                <option value="gelir">Gelir</option><option value="gider">Gider</option>
                            </select>
                        </label>
                        <label className="space-y-1">Kategori
                            <select className={inputClass} name="category" defaultValue="diger">
                                {page.categories.map((c) => <option key={c} value={c}>{categories[c] ?? c}</option>)}
                            </select>
                        </label>
                        <label className="space-y-1">Başlık<input className={inputClass} name="title" maxLength={150} required /></label>
                        <label className="space-y-1">Planlanan tutar
                            <input className={inputClass} name="planned_amount" inputMode="decimal" placeholder="1500.00" required />
                        </label>
                        <label className="space-y-1">Para birimi<input className={inputClass} name="currency" defaultValue="TRY" maxLength={3} required /></label>
                    </MoneyForm>
                )}
            </section>

            {writable && lines.length > 0 && (
                <section className="space-y-3">
                    <h2 className="text-lg font-semibold">Gelir / gider kaydı ekle</h2>
                    <MoneyForm action={`${base}/butce/kayitlar`} label="Kaydı ekle">
                        <label className="space-y-1">Bütçe kalemi
                            <select className={inputClass} name="budget_line_id" required>
                                {lines.filter((line) => line.category !== 'egitmen').map((line) => (
                                    <option key={line.id} value={line.id}>{kinds[line.kind]} · {line.title} ({line.currency})</option>
                                ))}
                            </select>
                        </label>
                        <label className="space-y-1">Sponsor (yalnız gelir)
                            <select className={inputClass} name="sponsor_id" defaultValue="">
                                <option value="">—</option>
                                {page.sponsors.map((sponsor) => <option key={sponsor.id} value={sponsor.id}>{sponsor.name}</option>)}
                            </select>
                        </label>
                        <label className="space-y-1">Tutar<input className={inputClass} name="amount" inputMode="decimal" required /></label>
                        <label className="space-y-1">Tarih<input className={inputClass} name="occurred_on" type="date" required /></label>
                        <label className="space-y-1">Açıklama<input className={inputClass} name="description" maxLength={500} required /></label>
                        <label className="space-y-1">Belge (PDF/JPEG/PNG)
                            <input className={inputClass} name="receipt" type="file" accept="application/pdf,image/jpeg,image/png" />
                        </label>
                    </MoneyForm>
                </section>
            )}

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Kayıtlar</h2>
                {!page.entries.length && <p className="text-sm text-ikincil">Henüz kayıt yok.</p>}
                {page.entries.map((entry) => (
                    <article key={entry.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3 text-sm">
                        <h3 className="font-medium">
                            {kinds[entry.kind]} · {entry.line_title} · {entry.occurred_on} · net {entry.net_amount} {entry.currency}
                            {entry.net_amount !== entry.amount && <> (ilk tutar {entry.amount})</>}
                        </h3>
                        <p>{entry.description}{entry.sponsor_name && <> · Sponsor: {entry.sponsor_name}</>} · Kaydeden: {entry.recorder_name}</p>
                        {entry.corrections?.map((c) => (
                            <p key={c.id} className="border-l-2 border-cizgi pl-2">
                                Düzeltme {c.amount_delta} · {c.reason} · {c.actor_name} · {localDate(c.recorded_at)}
                            </p>
                        ))}
                        {entry.receipts?.map((receipt) => (
                            <p key={receipt.id}><a className="underline" href={`${base}/butce/belgeler/${receipt.id}`}>{receipt.original_filename}</a></p>
                        ))}
                        {writable && (
                            <details>
                                <summary className="cursor-pointer">Düzeltme veya belge ekle</summary>
                                <div className="space-y-3 pt-2">
                                    <MoneyForm action={`${base}/butce/kayitlar/${entry.id}/duzeltmeler`} label="Düzeltmeyi kaydet">
                                        <label className="space-y-1">Tutar farkı (+/−)<input className={inputClass} name="amount_delta" inputMode="decimal" required /></label>
                                        <label className="space-y-1">Gerekçe<input className={inputClass} name="reason" maxLength={500} required /></label>
                                    </MoneyForm>
                                    <MoneyForm action={`${base}/butce/kayitlar/${entry.id}/belgeler`} label="Belgeyi yükle">
                                        <label className="space-y-1">Belge
                                            <input className={inputClass} name="receipt" type="file" accept="application/pdf,image/jpeg,image/png" required />
                                        </label>
                                    </MoneyForm>
                                </div>
                            </details>
                        )}
                    </article>
                ))}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Sponsorlar</h2>
                {page.sponsors.map((sponsor) => (
                    <details key={sponsor.id} className="rounded-lg border border-cizgi bg-kart p-3 text-sm">
                        <summary className="cursor-pointer">
                            {sponsor.name} · {levels[sponsor.level] ?? sponsor.level} · {supportTypes[sponsor.support_type]}
                            {sponsor.is_public ? ' · herkese açık' : ' · gizli'} · gelir {sponsor.income_totals || '0'}
                        </summary>
                        {writable && (
                            <MoneyForm action={`${base}/sponsorlar/${sponsor.id}`} label="Sponsoru güncelle">
                                <SponsorFields page={page} sponsor={sponsor} />
                            </MoneyForm>
                        )}
                    </details>
                ))}
                {writable && (
                    <MoneyForm action={`${base}/sponsorlar`} label="Sponsor ekle">
                        <SponsorFields page={page} />
                    </MoneyForm>
                )}
            </section>
        </Shell>
    );
}
