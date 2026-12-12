// Reverb anahtarı derlemeye verilmemişse Echo kurulmaz; canlı duvar ETag'li kısa yoklamaya düşer.
export const canliYayinHazir = Boolean(import.meta.env.VITE_REVERB_APP_KEY);
