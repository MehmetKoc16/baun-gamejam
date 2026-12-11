import { Link } from '@inertiajs/react';

const messages: Record<number, string> = {
    403: 'Bu sayfayı görüntüleme yetkiniz yok.',
    404: 'Aradığınız sayfa bulunamadı.',
    419: 'Oturum süresi doldu. Sayfayı yenileyip yeniden deneyin.',
    429: 'Çok fazla istek gönderdiniz. Biraz sonra yeniden deneyin.',
    500: 'İşlem tamamlanamadı. Lütfen daha sonra yeniden deneyin.',
};

export default function Error({ error }: { error: { status: number } }) {
    return (
        <main className="mx-auto max-w-xl space-y-4 px-6 py-12 text-slate-900">
            <h1 className="text-xl font-semibold">{messages[error.status] ?? 'İşlem tamamlanamadı.'}</h1>
            <Link href="/" className="underline">Ana sayfaya dön</Link>
        </main>
    );
}
