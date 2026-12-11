// Inertia başlatılmadan önce bağlantıyı belleğe al, tarayıcı geçmişine yazılmasını önle.
let token: string | null = null;
if (typeof window !== 'undefined') {
    const { pathname, search, hash } = window.location;
    if ((pathname === '/aktivasyon' || pathname === '/parola-sifirla') && hash) {
        if (/^#[A-Za-z0-9_-]{43}$/.test(hash)) token = hash.slice(1);
        window.history.replaceState(window.history.state, '', pathname + search);
    }
}

export function readIdentityToken() {
    return token;
}

export function clearIdentityToken() {
    token = null;
}
