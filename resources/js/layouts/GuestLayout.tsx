import type { ReactNode } from 'react';

export default function GuestLayout({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-6">
            <div className="w-full max-w-sm rounded-xl border border-slate-200 bg-white p-8 shadow-sm">
                <h1 className="mb-1 text-2xl font-semibold text-slate-900">
                    FIAP <span className="text-rose-600">X</span>
                </h1>
                <p className="mb-6 text-sm text-slate-500">{title}</p>
                {children}
            </div>
        </div>
    );
}
