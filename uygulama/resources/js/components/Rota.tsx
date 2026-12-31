import { type dates, type StageDates } from './Etkinlik';

type AsamaAnahtari = keyof typeof dates;
type Durak = { key: AsamaAnahtari; label: string; bitis?: AsamaAnahtari };

// Eğitimin başlangıcı ve bitişi aynı duraktır.
const duraklar: Durak[] = [
    { key: 'application_opens_at', label: 'Başvuru açılışı' },
    { key: 'application_closes_at', label: 'Başvuru kapanışı' },
    { key: 'training_starts_at', label: 'Eğitim kampı', bitis: 'training_ends_at' },
    { key: 'jam_starts_at', label: 'Game Jam' },
    { key: 'submission_closes_at', label: 'Oyun teslimi' },
    { key: 'results_publish_at', label: 'Sonuçlar' },
];

export const asamayaKalan: Record<AsamaAnahtari, string> = {
    application_opens_at: 'başvurunun açılmasına',
    application_closes_at: 'başvurunun kapanmasına',
    training_starts_at: 'eğitim kampına',
    training_ends_at: 'eğitim kampının bitmesine',
    jam_starts_at: 'Game Jam başlangıcına',
    submission_closes_at: 'oyun teslimine',
    results_publish_at: 'sonuçların açıklanmasına',
};

export function siradakiAsama(tarihler: StageDates, an: number): { key: AsamaAnahtari; at: number } | undefined {
    return (Object.keys(asamayaKalan) as AsamaAnahtari[])
        .map((key) => ({ key, at: Date.parse(tarihler[key]) }))
        .filter(({ at }) => at > an)
        .sort((a, b) => a.at - b.at)[0];
}

function bicimlendirici(secenek: Intl.DateTimeFormatOptions, timeZone: string): Intl.DateTimeFormat {
    try {
        return new Intl.DateTimeFormat('tr-TR', { ...secenek, timeZone });
    } catch {
        return new Intl.DateTimeFormat('tr-TR', { ...secenek, timeZone: 'UTC' });
    }
}

export function Rota({ tarihler, timeZone, an, yil = false }: { tarihler: StageDates; timeZone: string; an?: number; yil?: boolean }) {
    const gun = bicimlendirici({ day: 'numeric', month: 'long', ...(yil ? { year: 'numeric' } : {}) }, timeZone);
    const saat = bicimlendirici({ hour: '2-digit', minute: '2-digit' }, timeZone);
    const siradaki = an === undefined ? undefined : siradakiAsama(tarihler, an);
    return (
        <ol className="rota">
            {duraklar.map(({ key, label, bitis }) => {
                const bas = new Date(tarihler[key]);
                const son = new Date(tarihler[bitis ?? key]);
                const simdi = siradaki !== undefined && (siradaki.key === key || siradaki.key === bitis);
                const gecti = an === undefined || son.getTime() <= an;
                return (
                    <li key={key} data-durum={simdi ? 'simdi' : gecti ? 'gecti' : undefined} aria-current={simdi ? 'step' : undefined}>
                        <span className={`font-semibold ${simdi ? 'text-vurgu' : ''}`}>{label}</span>
                        <time className="text-sm text-ikincil" dateTime={tarihler[key]}>
                            {bitis ? gun.formatRange(bas, son) : gun.format(bas)}
                        </time>
                        {!bitis && !yil && <span className="font-mono text-xs text-ikincil">{saat.format(bas)}</span>}
                    </li>
                );
            })}
        </ol>
    );
}
