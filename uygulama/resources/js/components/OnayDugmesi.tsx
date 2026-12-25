import { useId, useRef, type MouseEvent, type ReactNode } from 'react';
import { dugmeSiniflari, useKamusal } from './Arayuz';

// Geri alınması zor işlemlerin gönder düğmesi: basınca formu göndermez, ne olacağını yazan bir
// pencere açar. Görünen düğme bilerek type="submit": metin alanında Enter'a basmak da tarayıcıda
// bu düğmeye basmak sayılır ve pencereyi atlayamaz. Sunucudaki yetki ve kural denetimi aynen sürer.
export function OnayDugmesi({
    children,
    baslik,
    aciklama,
    onayMetni,
    tehlike = true,
    className,
    disabled = false,
    onOnay,
}: {
    children: ReactNode;
    baslik: string;
    aciklama: ReactNode;
    onayMetni: string;
    tehlike?: boolean;
    className?: string;
    disabled?: boolean;
    // Verilirse form gönderilmez, onayda bu işlev çağrılır.
    onOnay?: () => void;
}) {
    const kamusal = useKamusal();
    const pencere = useRef<HTMLDialogElement>(null);
    const dugme = useRef<HTMLButtonElement>(null);
    const id = useId();

    const ac = (event: MouseEvent) => {
        event.preventDefault();
        // Eksik zorunlu alan pencere açılmadan, kendi yerinde gösterilsin.
        if (!onOnay && dugme.current?.form && !dugme.current.form.reportValidity()) return;
        pencere.current?.showModal();
    };
    const onayla = () => {
        pencere.current?.close();
        if (onOnay) onOnay();
        else dugme.current?.form?.requestSubmit();
    };

    return (
        <>
            <button
                ref={dugme}
                type={onOnay ? 'button' : 'submit'}
                className={className ?? dugmeSiniflari(tehlike ? 'tehlike' : 'birincil', 'md', '', kamusal)}
                disabled={disabled}
                onClick={ac}
            >
                {children}
            </button>
            <dialog
                ref={pencere}
                aria-labelledby={`${id}-baslik`}
                aria-describedby={`${id}-aciklama`}
                className={`m-auto w-[min(28rem,calc(100vw-2rem))] whitespace-normal rounded-xl border p-6 text-left text-base font-normal backdrop:bg-black/60 ${
                    kamusal ? 'border-gece-cizgi bg-gece-kart text-gece-murekkep' : 'border-cizgi-koyu bg-kart text-murekkep'
                }`}
            >
                <h2 id={`${id}-baslik`} className="text-lg font-semibold">{baslik}</h2>
                <div id={`${id}-aciklama`} className={`mt-2 text-sm ${kamusal ? 'text-gece-ikincil' : 'text-ikincil'}`}>{aciklama}</div>
                <div className="mt-6 flex flex-wrap justify-end gap-3">
                    <button type="button" autoFocus className={dugmeSiniflari('ikincil', 'md', '', kamusal)} onClick={() => pencere.current?.close()}>
                        Vazgeç
                    </button>
                    <button type="button" className={dugmeSiniflari(tehlike ? 'tehlike' : 'birincil', 'md', '', kamusal)} onClick={onayla}>
                        {onayMetni}
                    </button>
                </div>
            </dialog>
        </>
    );
}
