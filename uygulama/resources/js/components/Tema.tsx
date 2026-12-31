import type { CSSProperties, ReactNode } from 'react';

export type VisualTheme = {
    id: number;
    version_no: number;
    primary_color: string;
    accent_color: string;
    background_color: string;
    text_color: string;
    font_family: 'sans' | 'serif' | 'mono';
    layout: 'klasik' | 'vitrin' | 'kompakt';
    has_logo: boolean;
    has_cover: boolean;
    has_background: boolean;
    created_at: string;
};

const fonts = {
    sans: "'Plus Jakarta Sans', ui-sans-serif, system-ui, sans-serif",
    serif: 'ui-serif, Georgia, serif',
    mono: "'JetBrains Mono', ui-monospace, SFMono-Regular, monospace",
};

export const fontLabels: Record<string, string> = { sans: 'Sans-serif', serif: 'Serif', mono: 'Eş aralıklı' };
// Ana sayfa düzeni kapağın boyunu belirler: vitrin ekranı doldurur, kompakt içeriği öne alır.
export function duzenBoyu(theme?: VisualTheme | null): 'orta' | 'buyuk' | 'vitrin' {
    return theme?.layout === 'kompakt' ? 'orta' : theme?.layout === 'vitrin' ? 'vitrin' : 'buyuk';
}

export const layoutLabels: Record<string, string> = { klasik: 'Klasik', vitrin: 'Vitrin (büyük kapak)', kompakt: 'Kompakt' };

// Etkinliğin kimliğini sayfanın kendisine uygular: iki renk ve başlık yazı tipi (bkz. app.css .etkinlik-renk).
export function kimlikStili(theme: VisualTheme | null | undefined): CSSProperties | undefined {
    if (!theme) return undefined;
    return {
        '--tema-ana': theme.primary_color,
        '--tema-vurgu': theme.accent_color,
        ...(theme.font_family === 'sans' ? {} : { '--font-baslik': fonts[theme.font_family] }),
    } as CSSProperties;
}

// Etkinliğin zemin ve metin rengini, logosunu ve arka plan görselini taşıyan kart. Teması olmayan etkinlikte düz sütundur.
export function EtkinlikKarti({ theme, imageBase, name, children }: { theme?: VisualTheme | null; imageBase: string; name: string; children: ReactNode }) {
    if (!theme) return <aside className="space-y-6">{children}</aside>;
    return (
        <aside className="etkinlik-tema etkinlik-kart space-y-6 self-start" style={themeStyle(theme)}>
            {theme.has_background && (
                <img src={`${imageBase}/arka_plan`} alt="" className="pointer-events-none absolute inset-0 -z-10 h-full w-full object-cover opacity-10" />
            )}
            {theme.has_logo && <img src={`${imageBase}/logo`} alt={`${name} logosu`} className="h-20 max-w-full rounded-lg object-contain" />}
            {children}
        </aside>
    );
}

// Renkler sunucuda kontrast oranıyla doğrulandığı için sayfa yalnız CSS değişkeni olarak uygular.
export function themeStyle(theme: VisualTheme | null | undefined): CSSProperties | undefined {
    if (!theme) return undefined;
    return {
        '--tema-ana': theme.primary_color,
        '--tema-vurgu': theme.accent_color,
        backgroundColor: theme.background_color,
        color: theme.text_color,
        fontFamily: fonts[theme.font_family] ?? fonts.sans,
    } as CSSProperties;
}
