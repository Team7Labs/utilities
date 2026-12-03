import '../css/app.css';

import { createInertiaApp } from '@inertiajs/react';

import { initializeTheme } from './hooks/use-appearance';

const appName = import.meta.env.VITE_APP_NAME || 'Utilities';

void createInertiaApp({
    title: (title) => (title ? `${title} - ${appName}` : appName),
    progress: {
        color: '#4B5563',
    },
});

// Set light / dark mode on load...
initializeTheme();
