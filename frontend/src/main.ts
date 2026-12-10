import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { Quasar, Notify, Dialog, Dark, Loading } from 'quasar'
import { Capacitor } from '@capacitor/core'
import { StatusBar, Style } from '@capacitor/status-bar'
import '@quasar/extras/material-icons/material-icons.css'
import 'quasar/dist/quasar.css'
import './assets/css/bible.css'
import App from './App.vue'
import { initMobileBridge } from './bridge/wails'

async function configureNativeStatusBar() {
  if (!Capacitor.isNativePlatform()) return
  const platform = Capacitor.getPlatform()
  document.documentElement.classList.add(`bm-${platform}`)
  try {
    await StatusBar.setOverlaysWebView({ overlay: false })
    await StatusBar.setStyle({ style: Style.Dark })
    if (platform === 'android') {
      await StatusBar.setBackgroundColor({ color: '#6d6b52' })
    }
  } catch (err) {
    console.warn('StatusBar config warning:', err)
  }
}

async function bootstrap() {
  await configureNativeStatusBar()
  try {
    await initMobileBridge()
  } catch (err) {
    console.warn('Mobile bridge init warning:', err)
  }
  const app = createApp(App)
  app.use(createPinia())
  app.use(Quasar, {
    plugins: { Notify, Dialog, Dark, Loading },
  })
  app.mount('#app')
}

void bootstrap()
