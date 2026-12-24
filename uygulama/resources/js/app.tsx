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
    // Echo kurulmadan verilirse canlı prop'lu sayfa (duvar) açılırken hata verip boş kalıyor;
    // anahtar yoksa sayfa 15 saniyelik yoklamayla çalışır.
    live: canliYayinHazir ? echo() : undefined,
    progress: {
        color: '#F53003',
    },
});
