import { dugmeSiniflari } from '../components/Arayuz';

const messages: Record<number, string> = {
    403: 'Bu sayfayı görüntüleme yetkiniz yok.',
    404: 'Aradığınız sayfa bulunamadı.',
    419: 'Oturum süresi doldu. Sayfayı yenileyip yeniden deneyin.',
    429: 'Çok fazla istek gönderdiniz. Biraz sonra yeniden deneyin.',
    500: 'İşlem tamamlanamadı. Lütfen daha sonra yeniden deneyin.',
};

export default function Error({ error }: { error: { status: number } }) {
    return (
        <div className="min-h-screen bg-zemin text-murekkep">
            <header className="border-b border-gece-cizgi bg-gece text-gece-murekkep">
                <div className="mx-auto flex min-h-16 max-w-5xl items-center px-4 sm:px-6">
                    <a
                        href="/"
                        className="inline-flex min-h-10 items-center gap-2.5 font-baslik text-base font-bold text-gece-murekkep hover:text-white"
                    >
                        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                            <polygon points="12,3 21,19 3,19" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
                            <circle cx="12" cy="14" r="2.2" fill="var(--color-vurgu)" />
                        </svg>
                        <span>Game Jam</span>
                    </a>
                </div>
            </header>
            <main className="mx-auto max-w-xl px-4 py-14 sm:px-6">
                <section className="space-y-4 rounded-lg border border-cizgi bg-kart p-6 sm:p-8">
                    <p className="inline-flex rounded-full border border-hata-cizgi bg-hata-zemin px-3 py-0.5 font-mono text-xs font-semibold text-hata">
                        HTTP {error.status}
                    </p>
                    <h1 className="font-baslik text-2xl font-bold text-murekkep">
                        {messages[error.status] ?? 'İşlem tamamlanamadı.'}
                    </h1>
                    <div className="pt-2">
                        <a href="/" className={dugmeSiniflari('birincil')}>
                            Ana sayfaya dön
                        </a>
                    </div>
                </section>
            </main>
        </div>
    );
}
