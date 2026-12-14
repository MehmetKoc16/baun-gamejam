import { Form, Link, useForm } from '@inertiajs/react';
import { buttonClass, Errors, Shell } from '../../components/Kimlik';

type Judge = { user_id: number; name: string; email: string };
type Game = { id: number; title: string };
type Cell = { id: number; game_id: number; judge_user_id: number; status: string };
type Score = { game_id: number; judge_user_id: number; criterion: string; score: string; feedback: string };
const labels: Record<string, string> = { assigned: 'Atanmış', draft: 'Taslak', approved: 'Onaylı' };

export default function JuriAtama({ page }: { page: {
    event: { id: number; name: string }; judges: Judge[]; games: Game[]; cells: Cell[];
    missing: number; approved_scores: Score[]; locked: boolean;
} }) {
    const base = `/yonetim/etkinlikler/${page.event.id}`;
    const path = base + '/juri-atamalari';
    const form = useForm({ judge_ids: [] as number[], game_ids: [] as number[], all_games: false });
    const cells = new Map(page.cells.map((cell) => [`${cell.judge_user_id}:${cell.game_id}`, cell]));
    const missingByJudge = new Map<number, number>();
    for (const cell of page.cells) {
        if (cell.status !== 'approved') missingByJudge.set(cell.judge_user_id, (missingByJudge.get(cell.judge_user_id) ?? 0) + 1);
    }
    const toggle = (values: number[], id: number) => values.includes(id) ? values.filter((value) => value !== id) : [...values, id];

    return (
        <Shell title={`Jüri atamaları · ${page.event.name}`}>
            <Link className="underline" href={base}>Etkinlik yönetimi</Link>
            {!page.locked && (
                <form className="space-y-3" onSubmit={(e) => { e.preventDefault(); form.post(path); }}>
                    <Errors errors={form.errors} />
                    <div className="grid gap-4 sm:grid-cols-2">
                        <fieldset className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                            <legend>Jüriler</legend>
                            {page.judges.map((judge) => <label className="block" key={judge.user_id}>
                                <input type="checkbox" checked={form.data.judge_ids.includes(judge.user_id)}
                                    onChange={() => form.setData('judge_ids', toggle(form.data.judge_ids, judge.user_id))} /> {judge.name} · {judge.email}
                            </label>)}
                            {page.judges.length === 0 && <p>Etkinlikte aktif jüri rolü bulunmuyor.</p>}
                        </fieldset>
                        <fieldset className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                            <legend>Jüri sürümü seçilmiş oyunlar</legend>
                            <label className="block"><input type="checkbox" checked={form.data.all_games}
                                onChange={(e) => form.setData('all_games', e.target.checked)} /> Tüm oyunlar</label>
                            {page.games.map((game) => <label className="block" key={game.id}>
                                <input type="checkbox" disabled={form.data.all_games} checked={form.data.all_games || form.data.game_ids.includes(game.id)}
                                    onChange={() => form.setData('game_ids', toggle(form.data.game_ids, game.id))} /> {game.title}
                            </label>)}
                        </fieldset>
                    </div>
                    <button className={buttonClass} disabled={form.processing}>Jürileri ata</button>
                </form>
            )}
            <section className="space-y-3">
                <h2 className="font-semibold">Değerlendirme durumu</h2>
                <p>{page.missing} atama onay bekliyor.</p>
                {!page.locked && page.missing > 0 && (
                    <Form action={path + '/hatirlatmalar'} method="post">
                        {({ errors, processing }) => <><Errors errors={errors} /><button className={buttonClass} disabled={processing}>Hatırlatma gönder</button></>}
                    </Form>
                )}
                {page.judges.length > 0 && page.games.length > 0 && <div className="tablo-kapsayici">
                    <table className="w-full text-left text-sm">
                        <thead><tr><th className="p-2">Jüri</th>{page.games.map((game) => <th className="p-2" key={game.id}>{game.title}</th>)}</tr></thead>
                        <tbody>{page.judges.map((judge) => (
                            <tr className="border-t border-cizgi" key={judge.user_id}>
                                <th className="p-2">{judge.email}<span className="block font-normal">{missingByJudge.get(judge.user_id) ?? 0} eksik onay</span></th>
                                {page.games.map((game) => {
                                    const cell = cells.get(`${judge.user_id}:${game.id}`);
                                    return <td className="p-2 align-top" key={game.id}>
                                        {cell ? labels[cell.status] : 'Atanmamış'}
                                        {cell && !page.locked && <Form action={`${path}/${cell.id}`} method="delete">
                                            {({ errors, processing }) => <><Errors errors={errors} /><button className="border-0 bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep" disabled={processing}>Geri al</button></>}
                                        </Form>}
                                    </td>;
                                })}
                            </tr>
                        ))}</tbody>
                    </table>
                </div>}
            </section>
            {page.approved_scores.length > 0 && <section className="space-y-2">
                <h2 className="font-semibold">Onaylı jüri puanları</h2>
                <ul className="divide-y divide-cizgi">
                    {page.approved_scores.map((score, i) => <li className="py-2" key={i}>
                        <p>{page.games.find((game) => game.id === score.game_id)?.title} · {page.judges.find((judge) => judge.user_id === score.judge_user_id)?.email} · {score.criterion} · {score.score}</p>
                        {score.feedback && <p className="whitespace-pre-wrap text-sm">{score.feedback}</p>}
                    </li>)}
                </ul>
            </section>}
        </Shell>
    );
}
