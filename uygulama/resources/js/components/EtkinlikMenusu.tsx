import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { management } from './Etkinlik';

export type EventNav = { id: number; slug: string; name: string; status: string; can_organize: boolean; can_see_finance: boolean };
type Oge = { label: string; href: string };

function gruplar(e: EventNav): { ad: string; ogeler: Oge[] }[] {
    const y = (label: string, page: string): Oge => ({ label, href: `${management}/${e.id}/${page}` });
    const org = (...ogeler: Oge[]) => (e.can_organize ? ogeler : []);
    const mali = (...ogeler: Oge[]) => (e.can_see_finance ? ogeler : []);
    return [
        { ad: 'Başvuru', ogeler: [y('Başvurular', 'basvurular'), y('Başvuru formu', 'form'), ...org(y('Değerlendirme kriterleri', 'kriterler'), y('Seçim önerisi', 'secim'), y('Kabul ve davetler', 'kabul'))] },
        { ad: 'Eğitim kampı', ogeler: org(y('Eğitimler', 'egitimler'), y('Devam raporu', 'devam')) },
        { ad: 'Game jam', ogeler: org(y('Takımlar', 'takimlar'), y('Tema ve süre', 'tema'), y('Jam izleme', 'izleme'), { label: 'Destek talepleri', href: `/etkinlikler/${e.slug}/destek` }) },
        { ad: 'Jüri ve sonuç', ogeler: [...org(y('Jüri kriterleri', 'juri-kriterleri'), y('Jüri atamaları', 'juri-atamalari')), y('Sonuç yönetimi', 'sonuclar'), y('Sertifikalar', 'sertifikalar')] },
        { ad: 'İletişim ve medya', ogeler: [...org(y('Duyurular', 'duyurular'), y('E-posta şablonları', 'eposta-sablonlari')), y('Paylaşım onayı', 'medya'), { label: 'Paylaşım duvarı', href: `/etkinlikler/${e.slug}/duvar` }] },
        {
            ad: 'Ayarlar',
            ogeler: [y('Etkinlik bilgileri', 'ayarlar'), y('Görsel tema', 'gorunum'), ...org(y('Sık sorulan sorular', 'sss'), y('Ön izleme', 'onizleme')), ...mali(y('Bütçe ve sponsorlar', 'butce'), y('Hakedişler', 'hakedisler')),
                ...org(y('Ücret tarifeleri', 'tarifeler'), y('Envanter', 'envanter'), y('Yemek ve çalışma alanları', 'lojistik'), y('Organizatör görevleri', 'gorevler')), y('İstatistik', 'istatistik'), y('Etkinliği kopyala', 'kopyala')],
        },
    ].filter((g) => g.ogeler.length > 0);
}

const satir = 'flex min-h-10 w-full items-center rounded-md border-0 px-3 text-left text-sm no-underline';

// Etkinliğin yönetim sayfalarında solda duran menü. Açık sayfanın grubu açık, diğerleri kapalı başlar.
export function EtkinlikMenusu({ event, url }: { event: EventNav; url: string }) {
    const path = url.split('?')[0].replace(/\/$/, '');
    const liste = gruplar(event);
    const bulundugu = liste.find((g) => g.ogeler.some((o) => path === o.href || path.startsWith(`${o.href}/`)))?.ad ?? null;
    const [acik, setAcik] = useState<string | null>(bulundugu);
    const [mobil, setMobil] = useState(false);
    const ozet = `${management}/${event.id}`;

    useEffect(() => {
        setAcik(bulundugu);
        setMobil(false);
    }, [url, bulundugu]);

    return (
        <aside className="md:w-52 md:shrink-0">
            <button type="button" aria-expanded={mobil} aria-controls="etkinlik-menusu" onClick={() => setMobil(!mobil)}
                className="flex min-h-11 w-full items-center justify-between rounded-md border border-cizgi bg-kart px-4 text-sm font-semibold text-murekkep md:hidden">
                Etkinlik menüsü <span aria-hidden="true">{mobil ? '−' : '+'}</span>
            </button>
            <nav id="etkinlik-menusu" aria-label="Etkinlik yönetimi" className={`${mobil ? 'mt-2 block' : 'hidden'} space-y-0.5 md:block`}>
                <Link href={ozet} aria-current={path === ozet ? 'page' : undefined}
                    className={`${satir} ${path === ozet ? 'bg-kart font-semibold text-murekkep' : 'font-medium text-ikincil hover:text-murekkep'}`}>
                    Özet
                </Link>
                {liste.map((g) => (
                    <div key={g.ad}>
                        <button type="button" aria-expanded={acik === g.ad} onClick={() => setAcik(acik === g.ad ? null : g.ad)}
                            className={`${satir} justify-between bg-transparent ${g.ad === bulundugu ? 'font-semibold text-murekkep' : 'font-medium text-ikincil hover:text-murekkep'}`}>
                            {g.ad} <span aria-hidden="true">{acik === g.ad ? '−' : '+'}</span>
                        </button>
                        {acik === g.ad && (
                            <ul className="mb-1 ml-3 border-l border-cizgi pl-2">
                                {g.ogeler.map((o) => {
                                    const secili = path === o.href || path.startsWith(`${o.href}/`);
                                    return (
                                        <li key={o.href}>
                                            <Link href={o.href} aria-current={secili ? 'page' : undefined}
                                                className={`${satir} ${secili ? 'bg-kart font-semibold text-murekkep' : 'text-ikincil hover:text-murekkep'}`}>
                                                {o.label}
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        )}
                    </div>
                ))}
            </nav>
        </aside>
    );
}
