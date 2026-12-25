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
        <div className="site kamusal flex min-h-screen flex-col text-gece-murekkep">
            <header className="border-b border-[rgba(var(--murekkep-rgb),0.12)] bg-gece/80 backdrop-blur-md">
                <div className="mx-auto flex min-h-[4.25rem] max-w-[72rem] items-center px-[clamp(1.25rem,5vw,4.5rem)]">
                    <a
                        href="/"
                        className="inline-flex min-h-10 items-center gap-2.5 font-baslik text-base font-bold text-gece-murekkep no-underline hover:text-gece-murekkep"
                    >
                        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                            <polygon points="12,3 21,19 3,19" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
                            <circle cx="12" cy="14" r="2.2" fill="var(--color-vurgu)" />
                        </svg>
                        <span>Game Jam</span>
                    </a>
                </div>
            </header>
            <main className="mx-auto flex w-full max-w-[72rem] flex-1 items-center px-[clamp(1.25rem,5vw,4.5rem)] py-14">
                <section className="w-full max-w-xl space-y-5 rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart p-7 sm:p-9">
                    <p className="inline-flex rounded-full border border-hata-cizgi bg-hata-zemin px-3 py-0.5 font-mono text-xs font-semibold text-hata">
                        HTTP {error.status}
                    </p>
                    <h1 className="font-baslik text-[clamp(1.6rem,3.5vw,2.25rem)] font-extrabold leading-tight text-gece-murekkep">
                        {messages[error.status] ?? 'İşlem tamamlanamadı.'}
                    </h1>
                    <div className="pt-2">
                        <a href="/" className={dugmeSiniflari('birincil', 'md', 'no-underline', true)}>
                            Ana sayfaya dön
                        </a>
                    </div>
                </section>
            </main>
        </div>
    );
}
