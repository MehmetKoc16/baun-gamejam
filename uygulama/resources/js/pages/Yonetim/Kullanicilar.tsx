import { Form, Link } from '@inertiajs/react';
import { buttonClass, EmailInput, Errors, inputClass, Shell } from '../../components/Kimlik';

type Account = { id: number; name: string; email: string; is_active: boolean; pending: boolean };

export default function Kullanicilar({ accounts, next }: { accounts: Account[] | null; next: number }) {
    return (
        <Shell title="Kullanıcı yönetimi">
            <Form action="/yonetim/kullanicilar" method="post" resetOnSuccess className="max-w-sm space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Errors errors={errors} />
                        <label className="block space-y-1">
                            <span>Ad soyad</span>
                            <input className={inputClass} name="name" autoComplete="off" maxLength={150} required />
                        </label>
                        <EmailInput />
                        <button className={buttonClass} type="submit" disabled={processing}>Kullanıcı oluştur</button>
                    </>
                )}
            </Form>
            <ul className="divide-y divide-slate-200">
                {(accounts ?? []).map((account) => (
                    <li className="flex flex-wrap items-center justify-between gap-3 py-4" key={account.id}>
                        <div>
                            <p className="font-medium">{account.name} · {account.email}</p>
                            <p className="text-sm">#{account.id} · {account.is_active ? 'Aktif' : account.pending ? 'Aktivasyon bekliyor' : 'Pasif'}</p>
                        </div>
                        {(account.is_active || account.pending) && (
                            <Form method="post" action={`/yonetim/kullanicilar/${account.id}/pasiflestir`}>
                                {({ processing }) => (
                                    <button className={buttonClass} type="submit" disabled={processing}>Hesabı pasifleştir</button>
                                )}
                            </Form>
                        )}
                    </li>
                ))}
            </ul>
            {next > 0 && <Link className="underline" href={`/yonetim/kullanicilar?sonra=${next}`}>Sonraki sayfa</Link>}
        </Shell>
    );
}
