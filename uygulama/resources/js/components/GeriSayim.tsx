import { useEffect, useState } from 'react';

// Geri dönülen bir sayfa eski server_now değerini yeniden kullanır.
const ilkGorulme = new Map<string, number>();

function sunucuSaati(serverNow: string): number {
    const sunucu = Date.parse(serverNow);
    if (typeof window === 'undefined') return sunucu;
    const an = window.performance.now();
    let ilk = ilkGorulme.get(serverNow);
    if (ilk === undefined) {
        ilk = an;
        ilkGorulme.set(serverNow, ilk);
    }
    return sunucu + an - ilk;
}

export function useSunucuSaati(serverNow: string): number {
    const [gecen, setGecen] = useState(0);
    useEffect(() => {
        const guncelle = () => setGecen(sunucuSaati(serverNow) - Date.parse(serverNow));
        guncelle();
        const timer = window.setInterval(guncelle, 1000);
        document.addEventListener('visibilitychange', guncelle);
        return () => {
            window.clearInterval(timer);
            document.removeEventListener('visibilitychange', guncelle);
        };
    }, [serverNow]);
    return Date.parse(serverNow) + gecen;
}

// Uzun sürede saniye saymak gürültüdür; son iki güne kadar yalnız gün yazılır.
export function kisaSureMetni(ms: number): string {
    return ms >= 2 * 86400000 ? `${Math.floor(ms / 86400000)} gün` : kalanSureMetni(ms);
}

export function kalanSureMetni(ms: number): string {
    if (ms <= 0) return 'Süre doldu';
    const toplam = Math.floor(ms / 1000);
    const gun = Math.floor(toplam / 86400);
    const iki = (n: number) => String(n).padStart(2, '0');
    return `${gun > 0 ? `${gun} gün ` : ''}${iki(Math.floor((toplam % 86400) / 3600))}:${iki(Math.floor((toplam % 3600) / 60))}:${iki(toplam % 60)}`;
}
