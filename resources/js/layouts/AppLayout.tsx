import { Form, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { auth } = usePage<SharedProps>().props;
    const { toast } = usePage().flash;

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex max-w-5xl items-center justify-between px-6 py-4">
                    <span className="text-lg font-semibold">
                        FIAP <span className="text-rose-600">X</span>
                    </span>
                    {auth.user && (
                        <div className="flex items-center gap-4 text-sm">
                            <span className="text-slate-600">{auth.user.name}</span>
                            <Form action="/logout" method="post">
                                <button type="submit" className="font-medium text-rose-600 hover:text-rose-700">
                                    Sair
                                </button>
                            </Form>
                        </div>
                    )}
                </div>
            </header>
            <main className="mx-auto flex max-w-5xl flex-col gap-6 px-6 py-8">
                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
                    >
                        {toast}
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}
