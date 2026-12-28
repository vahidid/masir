import { useEffect, useMemo, useState } from 'react'
import { ApiError, call, type Masir, type useUpdate } from './api'
import { ago, date, lang, percent, setLang, t } from './i18n'
import { Badge, ErrorText, Modal, Segmented, Switch } from './ui'

export type Theme = 'system' | 'light' | 'dark'
export const theme = () => (localStorage.getItem('theme') as Theme | null) ?? 'system'
const system = matchMedia('(prefers-color-scheme: dark)')
export function applyTheme() {
  const chosen = theme()
  document.documentElement.dataset.theme = chosen === 'system' ? (system.matches ? 'dark' : 'light') : chosen
}
system.addEventListener('change', applyTheme)
addEventListener('storage', applyTheme)

export function SettingsPage({ masir, update: app }: { masir: Masir; update: ReturnType<typeof useUpdate> }) {
  const [look, setLook] = useState(theme)
  const [login, setLogin] = useState<boolean>()
  const [removing, setRemoving] = useState(false)
  const [error, setError] = useState<ApiError>()
  const { code, message = '' } = app.error ?? {}
  const failed = useMemo(() => (code ? new ApiError(code, message) : undefined), [code, message])
  const [updating, setUpdating] = useState<'busy' | 'done'>()
  useEffect(() => { call<boolean>('GET', '/app/login-item').then(setLogin, () => {}) }, [])
  const update = () => {
    setUpdating('busy')
    setError(undefined)
    call('POST', '/api/lists/update').then(() => setUpdating('done'), (e) => { setError(e); setUpdating(undefined) })
  }
  return (
    <div className="page-body settings-page">
      <section>
        <h2 className="settings-group-title">{t.version}</h2>
        <div className="settings-group">
          <div className="settings-row">
            <span><span className="settings-name">{app.version ? t.newVersion(app.version) : t.thisVersion(masir.info?.version ?? '')}</span><span className="settings-hint">{app.version ? t.updateSteps : app.checked && t.lastCheck(ago(app.checked))}</span></span>
            {app.version
              ? <button className="btn btn-primary btn-sm" type="button" disabled={app.busy} onClick={() => { setError(undefined); app.install() }}>{app.step === 'downloading' ? t.downloading(percent(app.part ?? 0)) : app.step === 'restarting' ? t.restarting : t.updateApp}</button>
              : <button className="btn btn-secondary btn-sm" type="button" disabled={app.busy} onClick={() => { setError(undefined); app.check().catch(setError) }}>{app.busy ? t.checking : t.checkVersion}</button>}
          </div>
        </div>
        <ErrorText error={failed} />
      </section>
      <section>
        <h2 className="settings-group-title">{t.look}</h2>
        <div className="settings-group">
          <div className="settings-row"><span className="settings-name">{t.language}</span><Segmented label={t.language} value={lang} options={[['fa', 'فارسی'], ['en', 'English']]} onChange={setLang} /></div>
          <div className="settings-row"><span className="settings-name">{t.theme}</span><Segmented label={t.theme} value={look} options={[['system', t.system], ['light', t.light], ['dark', t.dark]]} onChange={(next) => { localStorage.setItem('theme', next); setLook(next); applyTheme() }} /></div>
        </div>
      </section>
      <section>
        <h2 className="settings-group-title">{t.startup}</h2>
        <div className="settings-group">
          <div className="settings-row"><span className="settings-name">{t.loginItem}</span><Switch on={!!login} disabled={login === undefined} label={t.loginItem} onChange={(on) => call<boolean>('PUT', '/app/login-item', on).then(setLogin, setError)} /></div>
        </div>
      </section>
      <section>
        <h2 className="settings-group-title">{t.readyLists}</h2>
        <div className="settings-group">
          <div className="settings-row">
            <span><span className="settings-name">{masir.listsVersion && t.listsOf(date(masir.listsVersion.slice(0, 10)))}</span><span className="settings-hint">{t.listsAuto}</span></span>
            <button className="btn btn-secondary btn-sm" type="button" disabled={!!updating} onClick={update}>{updating === 'busy' ? t.checking : updating === 'done' ? t.upToDate : t.checkLists}</button>
          </div>
        </div>
      </section>
      <section>
        <h2 className="settings-group-title">{t.service}</h2>
        <div className="settings-group">
          <div className="settings-row"><Badge status="connected" text={t.serviceOK} /><button className="btn btn-danger-ghost btn-sm" type="button" onClick={() => setRemoving(true)}>{t.removeService}</button></div>
        </div>
      </section>
      <ErrorText error={error} />
      {removing && (
        <Modal small title={t.removeServiceTitle} onClose={() => setRemoving(false)}
          onSubmit={() => call('POST', '/app/service/remove').then(() => masir.refreshInfo(), (e) => { if (e.code !== 'cancelled') setError(e) }).finally(() => setRemoving(false))}
          foot={<><button className="btn btn-danger">{t.removeService}</button><button className="btn btn-secondary" type="button" onClick={() => setRemoving(false)}>{t.cancel}</button></>}>
          <p className="plain">{t.removeServiceText}</p>
        </Modal>
      )}
    </div>
  )
}
