import type { VideoStatus } from '../types';

const styles: Record<VideoStatus, { label: string; className: string }> = {
    PENDING: { label: 'Na fila', className: 'bg-slate-100 text-slate-700' },
    PROCESSING: { label: 'Processando', className: 'bg-amber-100 text-amber-800' },
    DONE: { label: 'Concluído', className: 'bg-emerald-100 text-emerald-800' },
    FAILED: { label: 'Falhou', className: 'bg-rose-100 text-rose-800' },
};

export default function StatusBadge({ status }: { status: VideoStatus }) {
    const { label, className } = styles[status];

    return <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${className}`}>{label}</span>;
}
