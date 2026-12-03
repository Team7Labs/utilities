import AppLayout from '@/layouts/app-layout';
import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <AppLayout>
            <Head title={error.message} />
            <div className="flex flex-1 flex-col items-center justify-center gap-4 px-6 py-24 text-center">
                <p className="text-primary font-mono text-5xl font-semibold">{error.status}</p>
                <p className="text-muted-foreground">{error.message}</p>
                <Link href="/" className="text-sm font-medium underline underline-offset-4">
                    Back to all tools
                </Link>
            </div>
        </AppLayout>
    );
}
