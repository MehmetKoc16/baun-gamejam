type SayfaProps = {
    baslik: string;
    basvuruSayisi: number;
};

export default function Sayfa({ baslik, basvuruSayisi }: SayfaProps) {
    return (
        <main className="mx-auto max-w-2xl px-6 py-12">
            <h1 className="text-3xl font-semibold">{baslik}</h1>
            <p className="mt-3">Toplam başvuru: {basvuruSayisi}</p>
        </main>
    );
}
