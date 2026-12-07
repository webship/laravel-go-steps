import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { initializeAppearance } from './lib/appearance';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});

initializeAppearance();
