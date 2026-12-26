import { Form, usePoll } from '@inertiajs/react';

import StatusBadge from '../../components/StatusBadge';
import AppLayout from '../../layouts/AppLayout';
import type { Video } from '../../types';

interface Props {
    videos: Video[];
}

const dateFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

function firstError(errors: Record<string, string>): string | undefined {
    return Object.entries(errors).find(([field]) => field.startsWith('videos'))?.[1];
}

export default function Index({ videos }: Props) {
    usePoll(4000, { only: ['videos'] });

    return (
        <AppLayout>
            <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
                <h2 className="mb-1 text-lg font-semibold">Enviar vídeos</h2>
                <p className="mb-4 text-sm text-slate-500">
                    Selecione um ou mais vídeos (até 10 por envio). Cada vídeo vira um .zip com os frames.
                </p>
                <Form
                    action="/videos"
                    method="post"
                    resetOnSuccess
                    className="flex flex-col gap-3 sm:flex-row sm:items-center"
                >
                    {({ errors, processing, progress }) => (
                        <>
                            <input
                                type="file"
                                name="videos[]"
                                accept="video/*"
                                multiple
                                required
                                className="text-sm file:mr-3 file:rounded-md file:border-0 file:bg-slate-100 file:px-3 file:py-2"
                            />
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-rose-600 px-4 py-2 text-sm font-medium text-white hover:bg-rose-700 disabled:opacity-50"
                            >
                                {processing ? `Enviando ${progress?.percentage ?? 0}%` : 'Enviar'}
                            </button>
                            {firstError(errors) && <span className="text-sm text-rose-600">{firstError(errors)}</span>}
                        </>
                    )}
                </Form>
            </section>

            <section className="rounded-xl border border-slate-200 bg-white shadow-sm">
                <h2 className="border-b border-slate-200 px-6 py-4 text-lg font-semibold">Meus vídeos</h2>
                {videos.length === 0 ? (
                    <p className="px-6 py-8 text-center text-sm text-slate-500">Nenhum vídeo enviado ainda.</p>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead className="bg-slate-50 text-xs uppercase text-slate-500">
                            <tr>
                                <th className="px-6 py-3">Vídeo</th>
                                <th className="px-6 py-3">Status</th>
                                <th className="px-6 py-3">Frames</th>
                                <th className="px-6 py-3">Enviado em</th>
                                <th className="px-6 py-3" />
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {videos.map((video) => (
                                <tr key={video.id}>
                                    <td className="px-6 py-3 font-medium">
                                        {video.original_name}
                                        {video.failure_reason && (
                                            <p className="text-xs font-normal text-rose-600">{video.failure_reason}</p>
                                        )}
                                    </td>
                                    <td className="px-6 py-3">
                                        <StatusBadge status={video.status} />
                                    </td>
                                    <td className="px-6 py-3">{video.frame_count || '—'}</td>
                                    <td className="px-6 py-3 text-slate-500">
                                        {dateFormat.format(new Date(video.created_at))}
                                    </td>
                                    <td className="px-6 py-3 text-right">
                                        {video.status === 'DONE' && (
                                            <a
                                                href={`/videos/${video.id}/download`}
                                                className="font-medium text-rose-600 hover:text-rose-700"
                                            >
                                                Baixar .zip
                                            </a>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </section>
        </AppLayout>
    );
}
