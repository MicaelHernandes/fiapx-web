import type { InputHTMLAttributes } from 'react';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    name: string;
    error?: string;
}

export default function Field({ label, name, error, ...input }: Props) {
    return (
        <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-slate-700">{label}</span>
            <input
                name={name}
                className="rounded-md border border-slate-300 px-3 py-2 focus:border-rose-500 focus:outline-none"
                {...input}
            />
            {error && <span className="text-rose-600">{error}</span>}
        </label>
    );
}
