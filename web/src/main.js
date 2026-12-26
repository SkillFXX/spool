import { mount } from 'svelte';
import '@fontsource-variable/inter/wght.css'; // police auto-hébergée (aucune requête vers Google Fonts)
import './app.css';
import App from './App.svelte';

mount(App, { target: document.getElementById('app') });
