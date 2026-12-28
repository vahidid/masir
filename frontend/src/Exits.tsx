import { useEffect, useState, type MouseEvent } from 'react'
import { call, knownExits, type ApiError, type Certificate, type Exit, type Known, type Masir } from './api'
import { date, liveError, num, sizeText, speedText, t } from './i18n'
import { kindName } from './ExitForm'
import { useActions } from './Menu'
import { Badge, Empty, ErrorText, Icon, Modal, exitStyle, Trail } from './ui'

function CertificateCheck({ exit, masir, onClose }: { exit: Exit; masir: Masir; onClose: () => void }) {
  const [found, setFound] = useState<Certificate>()
  const [error, setError] = useState<ApiError>()
  useEffect(() => { call<Certificate>('POST', '/api/certificate', exit.server).then(setFound, setError) }, [exit.server])
  return (
    <Modal title={t.certTitle} sub={<bdi>{exit.server}</bdi>} color={exit.color} onClose={onClose}
      onSubmit={() => found && masir.change('PUT', `/api/exits/${exit.id}`, { ...exit, trustedPin: found.pin }).then(onClose, setError)}
      foot={<><button className="btn btn-primary" disabled={!found}>{t.trust}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <p className="plain">{t.certText}</p>
      {!found && !error && <span className="spinner" aria-label={t.loading} />}
      {found && (
        <dl className="facts">
          <dt>{t.certOwner}</dt><dd dir="ltr">{found.subject}</dd>
          <dt>{t.certExpires}</dt><dd>{date(found.expires)}</dd>
          <dt>{t.certFingerprint}</dt><dd dir="ltr" className="mono">{found.sha256}</dd>
        </dl>
      )}
      <ErrorText error={error} />
    </Modal>
  )
}

function Card({ exit, masir, isDefault, onMenu, onEdit, onRemove, onSignIn, onCertificate }: {
  exit: Known; masir: Masir; isDefault: boolean; onMenu: (e: MouseEvent) => void; onEdit: () => void; onRemove: () => void; onSignIn: () => void; onCertificate: () => void
}) {
  const [latency, setLatency] = useState<string>()
  const config = exit.exit
  const running = masir.state!.on
  const power = (on: boolean) => masir.change('PATCH', `/api/exits/${exit.id}`, { on })
  const status = config?.on && !running ? 'off' : exit.status
  const test = async () => {
    setLatency('…')
    try {
      setLatency(t.milliseconds(num((await call<{ latency: number }>('POST', `/api/exits/${exit.id}/test`)).latency)))
    } catch (error) {
      setLatency((error as ApiError).code === 'unknown' ? t.live.time : (error as Error).message)
    }
  }
  const main = !config ? null
    : status === 'auth' ? <button className="btn btn-primary btn-sm" type="button" onClick={onSignIn}>{exit.live?.challenge?.browser ? t.signIn : t.enterCode}</button>
      : status === 'error' ? (exit.live?.certError
        ? <button className="btn btn-primary btn-sm" type="button" onClick={onCertificate}>{t.checkCert}</button>
        : <button className="btn btn-secondary btn-sm" type="button" onClick={() => call('POST', `/api/exits/${exit.id}/restart`)}>{t.retry}</button>)
        : config.on ? <button className="btn btn-secondary btn-sm" type="button" onClick={() => power(false)}>{status === 'connecting' ? t.cancel : t.disconnect}</button>
          : <button className="btn btn-secondary btn-sm" type="button" onClick={() => power(true)}>{t.connect}</button>
  return (
    <article className={`exit-card${status === 'error' ? ' is-error' : status === 'auth' ? ' is-waiting' : ''}`} onContextMenu={onMenu}>
      <div className="exit-card-head">
        <div className="exit-identity">
          <span className="exit-swatch" style={exitStyle(exit.color)} />
          <div className="cut-box">
            <h2 className="exit-name cut" dir="auto">{exit.name}</h2>
            {(config || isDefault) && <span className="exit-type">{[config && kindName[config.kind], isDefault && t.isDefault].filter(Boolean).join(' · ')}</span>}
          </div>
        </div>
        <Badge status={status} />
      </div>
      <div className="exit-metrics">
        {status === 'connected' && <Trail values={masir.trails[exit.id] ?? [0, 0]} color={exit.color} />}
        <span className="exit-metric">{t.speed} <strong className="num">{speedText(exit.traffic.up + exit.traffic.down)}</strong></span>
        <span className="exit-metric">{t.today} <strong className="num">{sizeText(exit.traffic.todayUp + exit.traffic.todayDown)}</strong></span>
      </div>
      {status === 'error' && exit.live?.error && (
        <details className="exit-note"><summary>{liveError(exit.live.error)}</summary><p dir="ltr" className="error-detail">{exit.live.error}</p></details>
      )}
      <div className="exit-card-foot">
        <span className="exit-main">
          {main}
          {status === 'connected' && <button className="btn btn-ghost btn-sm" type="button" title={t.test} aria-label={latency ? undefined : t.test} onClick={test}><Icon name="gauge" small />{latency && <span className="num">{latency}</span>}</button>}
        </span>
        {config && (
          <div className="exit-card-actions">
            <button className="btn btn-icon" type="button" aria-label={`${t.edit} ${exit.name}`} onClick={onEdit}><Icon name="edit" small /></button>
            <button className="btn btn-icon btn-danger-ghost" type="button" aria-label={`${t.remove} ${exit.name}`} onClick={onRemove}><Icon name="trash" small /></button>
          </div>
        )}
      </div>
    </article>
  )
}

export function RemoveExit({ exit, masir, onClose }: { exit: Exit; masir: Masir; onClose: () => void }) {
  const [error, setError] = useState<ApiError>()
  return (
    <Modal small title={t.removeExitTitle(exit.name)} onClose={onClose}
      onSubmit={() => masir.change('DELETE', `/api/exits/${exit.id}`).then(onClose, setError)}
      foot={<><button className="btn btn-danger">{t.remove}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <p className="plain">{t.removeExitText}</p>
      <ErrorText error={error} />
    </Modal>
  )
}

export function Exits({ masir, onSignIn }: { masir: Masir; onSignIn: (id: string) => void }) {
  const actions = useActions()
  const [checking, setChecking] = useState<Exit>()
  const state = masir.state!
  const exits = knownExits(state, masir.live)
  return (
    <div className="page-body">
      <div className="exit-grid">
        {exits.map((exit) => (
          <Card key={exit.id} exit={exit} masir={masir} isDefault={state.defaultExit === exit.id} onMenu={(e) => actions.exit(e, exit)} onEdit={() => actions.editExit(exit.exit)}
            onRemove={() => actions.removeExit(exit.exit!)} onSignIn={() => onSignIn(exit.id)} onCertificate={() => setChecking(exit.exit)} />
        ))}
      </div>
      {state.exits.length === 0 && (
        <Empty image="/empty-exits.png" title={t.emptyExits} text={t.emptyExitsText}>
          <button className="btn btn-primary" type="button" onClick={() => actions.editExit()}><Icon name="plus" small />{t.addExit}</button>
        </Empty>
      )}
      {checking && <CertificateCheck exit={checking} masir={masir} onClose={() => setChecking(undefined)} />}
    </div>
  )
}
