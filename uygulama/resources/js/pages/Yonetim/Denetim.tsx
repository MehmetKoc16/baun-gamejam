import { Form, Link } from '@inertiajs/react';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type Entry = {
    id: number;
    actor_user_id: number | null;
    resource_id: number | null;
    resource_type: string;
    event_id: number | null;
    action: string;
    before_state: string | null;
    after_state: string | null;
    ip_address: string | null;
    user_agent: string;
    occurred_at: string;
};

const actions: Record<string, string> = {
    kullanici_olusturuldu: 'Kullanıcı oluşturuldu',
    hesap_etkinlestirildi: 'Hesap etkinleştirildi',
    giris_basarili: 'Başarılı giriş',
    giris_basarisiz: 'Başarısız giriş',
    giris_sinirlandi: 'Giriş sınırlandı',
    cikis_yapildi: 'Çıkış yapıldı',
    parola_degistirildi: 'Parola değiştirildi',
    parola_sifirlandi: 'Parola sıfırlandı',
    oturum_kapatildi: 'Oturum kapatıldı',
    hesap_pasiflestirildi: 'Hesap pasifleştirildi',
    etkinlik_olusturuldu: 'Etkinlik oluşturuldu',
    etkinlik_duzenlendi: 'Etkinlik düzenlendi',
    etkinlik_durumu_degisti: 'Etkinlik durumu değişti',
    etkinlik_kopyalandi: 'Etkinlik kopyalandı',
    etkinlik_rolu_verildi: 'Etkinlik rolü verildi',
    etkinlik_rolu_geri_alindi: 'Etkinlik rolü geri alındı',
    etkinlik_ayari_kaydedildi: 'Etkinlik ayarı kaydedildi',
    etkinlik_kontenjani_kaydedildi: 'Etkinlik kontenjanı kaydedildi',
};

export default function Denetim({
    entries, next, userFilter, actionFilter,
}: { entries: Entry[] | null; next: number; userFilter: number; actionFilter: string }) {
    const filters = new URLSearchParams();
    if (userFilter > 0) filters.set('kullanici', String(userFilter));
    if (actionFilter) filters.set('eylem', actionFilter);
    if (next > 0) filters.set('once', String(next));

    return (
        <Shell title="Denetim kaydı">
            <Form action="/yonetim/denetim" method="get" className="flex flex-wrap items-end gap-3">
                <label className="space-y-1">
                    <span>Kullanıcı numarası</span>
                    <input className={inputClass} name="kullanici" type="number" min="1" defaultValue={userFilter || undefined} />
                </label>
                <label className="space-y-1">
                    <span>Eylem</span>
                    <select className={inputClass} name="eylem" defaultValue={actionFilter}>
                        <option value="">Tüm eylemler</option>
                        {Object.entries(actions).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
                    </select>
                </label>
                <button className={buttonClass} type="submit">Filtrele</button>
            </Form>
            {!entries?.length && <p>Bu filtreye uyan kayıt bulunamadı.</p>}
            <ul className="divide-y divide-slate-200">
                {(entries ?? []).map((entry) => (
                    <li key={entry.id} className="space-y-1 break-words py-4">
                        <h2 className="font-medium">{actions[entry.action] ?? entry.action}</h2>
                        <p>
                            İşlemi yapan · {entry.actor_user_id ? `#${entry.actor_user_id}` : '—'}
                            {entry.event_id ? (
                                <> · <Link className="underline" href={`/yonetim/etkinlikler/${entry.event_id}`}>Etkinlik #{entry.event_id}</Link></>
                            ) : <> · Hedef kullanıcı · {entry.resource_id ? `#${entry.resource_id}` : '—'}</>}
                        </p>
                        <p>
                            {!entry.event_id && (entry.resource_type === 'session' ? 'Oturum · ' : 'Hesap · ')}
                            <time dateTime={entry.occurred_at}>{new Date(entry.occurred_at).toLocaleString('tr-TR')}</time>
                        </p>
                        <p>IP adresi · {entry.ip_address ?? '—'} · Tarayıcı · {entry.user_agent || '—'}</p>
                        {entry.before_state && <p>Önceki durum · <code>{entry.before_state}</code></p>}
                        {entry.after_state && <p>Sonraki durum · <code>{entry.after_state}</code></p>}
                    </li>
                ))}
            </ul>
            {next > 0 && <Link className="underline" href={`/yonetim/denetim?${filters}`}>Sonraki sayfa</Link>}
        </Shell>
    );
}
