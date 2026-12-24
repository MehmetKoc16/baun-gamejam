import { useEffect, useState } from 'react';

// Sunucu saati ile bu cihazın saati arasındaki fark, sunucu saati ilk görüldüğü anda ölçülür.
// Tarayıcıda "geri" ile dönülünce aynı (eski) server_now yeniden gelir; fark saklanmazsa sayaç
// aradaki süre kadar fazla gösterirdi.
const saatFarklari = new Map<string, number>();

function saatFarki(serverNow: string): number {
    let fark = saatFarklari.get(serverNow);
    if (fark === undefined) {
        fark = new Date(serverNow).getTime() - Date.now();
        saatFarklari.set(serverNow, fark);
    }
    return fark;
}

// Kalan süreyi her saniye 1000 ms düşerek değil, saate bakarak hesaplar: tarayıcı arka plandaki
// sekmede zamanlayıcıyı seyreltir, düşerek sayan sayaç geri kalıp fazla süre gösterir.
export function useSunucuSaati(serverNow: string): number {
    const [simdi, setSimdi] = useState(() => Date.now() + saatFarki(serverNow));
    useEffect(() => {
        const guncelle = () => setSimdi(Date.now() + saatFarki(serverNow));
        guncelle();
        const timer = window.setInterval(guncelle, 1000);
        document.addEventListener('visibilitychange', guncelle);
        return () => {
            window.clearInterval(timer);
            document.removeEventListener('visibilitychange', guncelle);
        };
    }, [serverNow]);
    return simdi;
}

export function kalanSureMetni(ms: number): string {
    if (ms <= 0) return 'Süre doldu';
    const toplam = Math.floor(ms / 1000);
    const gun = Math.floor(toplam / 86400);
    const iki = (n: number) => String(n).padStart(2, '0');
    return `${gun > 0 ? `${gun} gün ` : ''}${iki(Math.floor((toplam % 86400) / 3600))}:${iki(Math.floor((toplam % 3600) / 60))}:${iki(toplam % 60)}`;
}
