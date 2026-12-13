import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const titles: Record<number, string> = {
    403: 'Forbidden',
    404: 'Page not found',
    419: 'Page expired',
    503: 'Service unavailable',
};

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={String(error.status)} />
            <div className="min-h-screen flex flex-col align-items-center justify-center gap-1 p-1.5 text-center">
                <p className="oc-eyebrow">Error {error.status}</p>
                <h1 className="oc-display">{titles[error.status] ?? 'Something went wrong'}</h1>
                <p className="text-muted-foreground">{error.message}</p>
                <Link href="/" className="oc-btn">
                    Back to home
                </Link>
            </div>
        </>
    );
}
