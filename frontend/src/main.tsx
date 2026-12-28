import { createRoot } from 'react-dom/client'
import 'vazirmatn/Vazirmatn-Variable-font-face.css'
import './design.css'
import './app.css'
import { App, Tray } from './App'
import { applyTheme } from './SettingsPage'
import { lang, t } from './i18n'

document.documentElement.lang = lang
document.documentElement.dir = lang === 'fa' ? 'rtl' : 'ltr'
document.title = t.app
applyTheme()
const tray = new URLSearchParams(location.search).has('tray')
document.body.classList.toggle('is-tray', tray)
// The browser menu offers a reload and other things that an app does not have. Text fields keep it.
document.addEventListener('contextmenu', (e) => { if (!(e.target as Element).closest('input, textarea, .mono, .error-detail')) e.preventDefault() })
createRoot(document.getElementById('root')!).render(tray ? <Tray /> : <App />)
