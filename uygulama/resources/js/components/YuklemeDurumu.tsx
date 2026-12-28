import { useKamusal } from './Arayuz';

export type YuklemeIlerlemesi = {
    percentage?: number;
    progress?: number;
    loaded?: number;
    total?: number;
} | null | undefined;

function yuzdeHesapla(progress: YuklemeIlerlemesi): number | null {
    if (!progress) return null;
    if (typeof progress.percentage === 'number' && Number.isFinite(progress.percentage)) {
        return Math.max(0, Math.min(100, Math.round(progress.percentage)));
    }
    if (typeof progress.progress === 'number' && Number.isFinite(progress.progress)) {
        return Math.max(0, Math.min(100, Math.round(progress.progress * 100)));
    }
    if (typeof progress.total === 'number' && progress.total > 0 && typeof progress.loaded === 'number') {
        return Math.max(0, Math.min(100, Math.round((progress.loaded / progress.total) * 100)));
    }
    return null;
}

export function YuklemeDurumu({ progress, className = '' }: { progress: YuklemeIlerlemesi; className?: string }) {
    const kamusal = useKamusal();
    const yuzde = yuzdeHesapla(progress);
    if (yuzde === null) return null;

    const durumMetni = yuzde >= 100 ? 'Dosya yüklendi.' : 'Dosya yükleniyor.';

    return (
        <div className={`flex w-full min-w-0 items-center gap-3 ${className}`.trim()}>
            <progress
                value={yuzde}
                max={100}
                aria-label="Dosya yükleme ilerlemesi"
                className="h-2 w-full min-w-0 flex-1 overflow-hidden rounded-full accent-vurgu"
            />
            <span className={`shrink-0 text-xs font-medium ${kamusal ? 'text-[rgba(var(--murekkep-rgb),0.82)]' : 'text-ikincil'}`}>
                %{yuzde} yüklendi
            </span>
            <span className="sr-only" aria-live="polite">{durumMetni}</span>
        </div>
    );
}
