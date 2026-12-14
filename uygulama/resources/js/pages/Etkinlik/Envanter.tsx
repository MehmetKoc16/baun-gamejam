import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { management, type EventSummary } from '../../components/Etkinlik';
import { localDate } from '../../components/Hakedis';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Item = { id: number; name: string; category: string; unit: string; total_quantity: number; available_quantity: number; assigned_quantity: number };
type Assignment = {
    id: number; item_id: number; item_name: string; quantity: number; assignee_kind: 'kisi' | 'takim'; assignee_name: string;
    note: string; assigned_at: string; returned_at: string | null; return_note: string | null;
};
type Movement = { id: number; item_name: string; kind: string; quantity: number; reason: string; actor_name: string; occurred_at: string };
type Option = { id: number; name: string };
type InventoryPage = {
    event: EventSummary; time_zone: string; items: Item[]; assignments: Assignment[]; movements: Movement[];
    people: Option[]; teams: Option[]; read_only: boolean;
};

const movementKinds: Record<string, string> = { stok_giris: 'Stok girişi', stok_cikis: 'Stok çıkışı', zimmet: 'Zimmet', iade: 'İade' };

function InventoryForm({ action, label, children }: { action: string; label: string; children: ReactNode }) {
    return (
        <Form action={action} method="post" className="space-y-2" options={{ preserveScroll: true }} resetOnSuccess>
            {({ processing, errors }) => (
                <>
                    <Errors errors={errors} />
                    <div className="flex flex-wrap items-end gap-3">
                        {children}
                        <button className={buttonClass} type="submit" disabled={processing}>{label}</button>
                    </div>
                </>
            )}
        </Form>
    );
}

export default function Envanter({ page }: { page: InventoryPage }) {
    const base = `${management}/${page.event.id}`;
    const writable = !page.read_only;
    const open = page.assignments.filter((a) => !a.returned_at);

    return (
        <Shell title={`${page.event.name} — Envanter`}>
            <nav className="flex flex-wrap gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/butce`}>Bütçe</Link>
            </nav>
            {page.read_only && <p className="rounded-lg border border-uyari-cizgi bg-uyari-zemin p-3 text-sm text-uyari">Etkinlik arşivlendi; envanter salt okunur.</p>}

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Kalemler</h2>
                {!page.items.length && <p className="text-sm text-ikincil">Henüz envanter kalemi yok.</p>}
                {page.items.map((item) => (
                    <article key={item.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3 text-sm">
                        <h3 className="font-medium">
                            {item.name}{item.category && <> · {item.category}</>} — toplam {item.total_quantity} {item.unit},
                            depoda {item.available_quantity}, zimmette {item.assigned_quantity}
                        </h3>
                        {writable && (
                            <details>
                                <summary className="cursor-pointer">Stok hareketi veya zimmet</summary>
                                <div className="space-y-3 pt-2">
                                    <InventoryForm action={`${base}/envanter/${item.id}/hareketler`} label="Hareketi kaydet">
                                        <label className="space-y-1">Hareket
                                            <select className={inputClass} name="kind" defaultValue="stok_giris">
                                                <option value="stok_giris">Stok girişi</option>
                                                <option value="stok_cikis">Stok çıkışı (kayıp/hurda)</option>
                                            </select>
                                        </label>
                                        <label className="space-y-1">Miktar<input className={inputClass} name="quantity" type="number" min={1} max={100000} required /></label>
                                        <label className="space-y-1">Gerekçe<input className={inputClass} name="reason" maxLength={300} /></label>
                                    </InventoryForm>
                                    <InventoryForm action={`${base}/envanter/${item.id}/zimmetler`} label="Zimmetle">
                                        <label className="space-y-1">Miktar
                                            <input className={inputClass} name="quantity" type="number" min={1} max={item.available_quantity || 1} required />
                                        </label>
                                        <label className="space-y-1">Kişi
                                            <select className={inputClass} name="user_id" defaultValue="">
                                                <option value="">—</option>
                                                {page.people.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
                                            </select>
                                        </label>
                                        <label className="space-y-1">veya takım
                                            <select className={inputClass} name="team_id" defaultValue="">
                                                <option value="">—</option>
                                                {page.teams.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
                                            </select>
                                        </label>
                                        <label className="space-y-1">Not<input className={inputClass} name="note" maxLength={300} /></label>
                                    </InventoryForm>
                                </div>
                            </details>
                        )}
                    </article>
                ))}
                {writable && (
                    <InventoryForm action={`${base}/envanter`} label="Kalem ekle">
                        <label className="space-y-1">Ad<input className={inputClass} name="name" maxLength={150} required /></label>
                        <label className="space-y-1">Kategori<input className={inputClass} name="category" maxLength={80} /></label>
                        <label className="space-y-1">Birim<input className={inputClass} name="unit" defaultValue="adet" maxLength={20} required /></label>
                        <label className="space-y-1">İlk stok<input className={inputClass} name="quantity" type="number" min={0} max={100000} defaultValue={0} /></label>
                    </InventoryForm>
                )}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Açık zimmetler</h2>
                {!open.length && <p className="text-sm text-ikincil">Açık zimmet yok.</p>}
                {open.map((a) => (
                    <div key={a.id} className="flex flex-wrap items-end justify-between gap-3 rounded-lg border border-cizgi bg-kart p-3 text-sm">
                        <span>{a.item_name} × {a.quantity} → {a.assignee_kind === 'takim' ? 'Takım: ' : ''}{a.assignee_name} · {localDate(a.assigned_at)}{a.note && <> · {a.note}</>}</span>
                        {writable && (
                            <InventoryForm action={`${base}/envanter/zimmetler/${a.id}/iade`} label="İade al">
                                <label className="space-y-1">İade notu<input className={inputClass} name="return_note" maxLength={300} /></label>
                            </InventoryForm>
                        )}
                    </div>
                ))}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Hareket geçmişi</h2>
                <div className="tablo-kapsayici">
                    <table className="w-full text-left text-sm">
                        <thead><tr><th>Zaman</th><th>Kalem</th><th>Hareket</th><th>Miktar</th><th>Gerekçe</th><th>İşlemi yapan</th></tr></thead>
                        <tbody>
                            {page.movements.map((m) => (
                                <tr key={m.id}>
                                    <td>{localDate(m.occurred_at)}</td><td>{m.item_name}</td><td>{movementKinds[m.kind] ?? m.kind}</td>
                                    <td>{m.quantity}</td><td>{m.reason}</td><td>{m.actor_name}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>
        </Shell>
    );
}
