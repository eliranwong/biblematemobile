import { useQuasar } from 'quasar'
import { callGo } from '../bridge/wails'
import { useAppStore } from '../stores/appStore'

export interface AudioEstimate {
  label: string
  module: string
  downloadBytes: number
  requiredBytes: number
  freeBytes: number
  enoughSpace: boolean
  installed: boolean
  error?: string
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let val = bytes
  let i = 0
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024
    i += 1
  }
  return `${val.toFixed(i === 0 ? 0 : 1)} ${units[i]}`
}

function isOfflineError(msg: string): boolean {
  return /dial tcp|no such host|network is unreachable|connection refused|timeout|deadline exceeded|eof|tls|failed to fetch|offline/i.test(msg)
}

export function useAudioDownload() {
  const $q = useQuasar()
  const store = useAppStore()

  async function promptAudioDownload(target: string, resolveFromBible = true) {
    if (!target) return
    let label = ''
    try {
      label = resolveFromBible ? await callGo<string>('ResolveBibleAudioLabel', target) : target
    } catch (err) {
      const msg = String(err)
      $q.notify({ message: isOfflineError(msg) ? store.t('Internet connection is required to download.') : msg, type: 'warning' })
      return
    }
    if (!label) return

    $q.loading?.show({ message: store.t('Checking audio size…') })
    let est: AudioEstimate | null = null
    try {
      est = await callGo<AudioEstimate>('EstimateBibleAudio', label)
    } catch (err) {
      const msg = String(err)
      $q.dialog({
        title: store.t('More Audio'),
        message: isOfflineError(msg) ? store.t('Internet connection is required to download.') : msg,
        ok: store.t('OK'),
      })
      return
    } finally {
      $q.loading?.hide()
    }
    if (!est) return
    if (est.error) {
      $q.dialog({
        title: store.t('More Audio'),
        message: isOfflineError(est.error) ? store.t('Internet connection is required to download.') : est.error,
        ok: store.t('OK'),
      })
      return
    }

    const dlText = formatBytes(est.downloadBytes)
    const reqText = formatBytes(est.requiredBytes)
    const freeText = est.freeBytes > 0 ? formatBytes(est.freeBytes) : ''

    if (est.freeBytes > 0 && !est.enoughSpace) {
      $q.dialog({
        title: store.t('Not enough storage'),
        message: `${label}\n\n${store.t('Required space')}: ${reqText}\n${store.t('Available space')}: ${freeText}`,
        ok: store.t('OK'),
      })
      return
    }

    const lines = [
      label,
      '',
      `${store.t('Download size')}: ${dlText}`,
      `${store.t('Required space')}: ${reqText}`,
    ]
    if (freeText) lines.push(`${store.t('Available space')}: ${freeText}`)

    $q.dialog({
      title: store.t('Download Audio'),
      message: lines.join('\n'),
      style: 'white-space: pre-line',
      cancel: { label: store.t('Cancel'), flat: true, noCaps: true },
      ok: { label: store.t('Download'), color: 'primary', noCaps: true },
    }).onOk(() => {
      store.askAudio(label)
    })
  }

  return { promptAudioDownload }
}
