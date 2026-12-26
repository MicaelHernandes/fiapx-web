export interface User {
    id: number;
    name: string;
    email: string;
}

export interface SharedProps {
    name: string;
    auth: { user: User | null };
    [key: string]: unknown;
}

export type VideoStatus = 'PENDING' | 'PROCESSING' | 'DONE' | 'FAILED';

export interface Video {
    id: string;
    original_name: string;
    status: VideoStatus;
    frame_count: number;
    failure_reason?: string;
    created_at: string;
    updated_at: string;
}
