import './kimlikBaglantisi';
import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';
import { canliYayinHazir } from './canliYayin';

if (canliYayinHazir) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
    });
}

void createInertiaApp({
    serverHead: true,
    live: echo(),
    progress: {
        color: '#F53003',
    },
});
