import { useEffect, useState } from 'react';

// Site koyu başlar. Seçim cihazda saklanır ve bütün sayfalarda (ana sayfa dahil) geçerlidir;
// app.html içindeki kısa betik sayfa çizilmeden önce uygular.
export function TemaSecici({ className = '' }: { className?: string }) {
    const [acik, setAcik] = useState(false);
    useEffect(() => setAcik(document.documentElement.dataset.tema === 'acik'), []);

    const degistir = () => {
        const yeni = !acik;
        setAcik(yeni);
        if (yeni) document.documentElement.dataset.tema = 'acik';
        else delete document.documentElement.dataset.tema;
        try {
            localStorage.setItem('panel-tema', yeni ? 'acik' : 'koyu');
        } catch {
            // Depolama kapalıysa seçim yalnız bu sayfa açıkken geçerli kalır.
        }
    };
    const etiket = acik ? 'Koyu temaya geç' : 'Açık temaya geç';

    return (
        <button type="button" onClick={degistir} aria-label={etiket} title={etiket} className={className}>
            <svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                {acik ? (
                    <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
                ) : (
                    <>
                        <circle cx="12" cy="12" r="4" />
                        <path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
                    </>
                )}
            </svg>
        </button>
    );
}
