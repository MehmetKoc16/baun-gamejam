import type { CSSProperties } from 'react';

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
export const layoutLabels: Record<string, string> = { klasik: 'Klasik', vitrin: 'Vitrin (büyük kapak)', kompakt: 'Kompakt' };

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
