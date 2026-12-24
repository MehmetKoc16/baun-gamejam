import { useEffect, useState } from 'react';

// Seçim cihazda saklanır; app.html içindeki kısa betik sayfa çizilmeden önce uygular.
export function TemaSecici({ className = '' }: { className?: string }) {
    const [koyu, setKoyu] = useState(false);
    useEffect(() => setKoyu(document.documentElement.dataset.tema === 'koyu'), []);

    const degistir = () => {
        const yeni = !koyu;
        setKoyu(yeni);
        if (yeni) document.documentElement.dataset.tema = 'koyu';
        else delete document.documentElement.dataset.tema;
        try {
            localStorage.setItem('panel-tema', yeni ? 'koyu' : 'acik');
        } catch {
            // Depolama kapalıysa seçim yalnız bu sayfa açıkken geçerli kalır.
        }
    };

    return (
        <button
            type="button"
            onClick={degistir}
            aria-label={koyu ? 'Açık temaya geç' : 'Koyu temaya geç'}
            title={koyu ? 'Açık temaya geç' : 'Koyu temaya geç'}
            className={`inline-flex min-h-10 min-w-10 items-center justify-center rounded-md border border-gece-cizgi bg-gece-yuzey text-gece-murekkep hover:border-vurgu/70 hover:text-white ${className}`}
        >
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                {koyu ? (
                    <>
                        <circle cx="12" cy="12" r="4" />
                        <path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
                    </>
                ) : (
                    <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
                )}
            </svg>
        </button>
    );
}
