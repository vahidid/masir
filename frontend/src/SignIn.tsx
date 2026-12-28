import { useEffect, useRef, useState } from 'react'
import { call, type ApiError, type Challenge, type Known } from './api'
import { liveError, t } from './i18n'
import { kindName } from './ExitForm'
import { ErrorText, Field, Icon, Modal } from './ui'

type Answer = { id: string; cancel?: boolean; values?: Record<string, string>; finalUrl?: string; cookies?: Record<string, string> }

/** Asks what the VPN server asks: a code, a password, a group or a web sign-in. */
export function SignIn({ exit, challenge, onClose }: { exit: Known; challenge: Challenge; onClose: () => void }) {
  const [values, setValues] = useState<Record<string, string>>(() => Object.fromEntries((challenge.fields ?? []).map((f) => [f.key, f.value ?? f.options?.[0]?.value ?? ''])))
  const [error, setError] = useState<ApiError>()
  const [busy, setBusy] = useState(false)
  const opened = useRef(false)
  const send = (answer: Answer) => call('POST', `/api/exits/${exit.id}/answer`, answer)
  const cancel = () => { send({ id: challenge.id, cancel: true }).catch(() => {}); onClose() }

  const browser = async () => {
    setError(undefined)
    try {
      const answer = await call<Answer | null>('POST', '/app/signin', challenge.browser)
      if (answer?.finalUrl || answer?.cookies) await send({ ...answer, id: challenge.id })
    } catch (e) { setError(e as ApiError) }
  }
  useEffect(() => {
    if (challenge.browser && !opened.current) {
      opened.current = true
      browser()
    }
  }, [])

  const submit = async () => {
    setBusy(true)
    setError(undefined)
    try { await send({ id: challenge.id, values }) } catch (e) { setError(e as ApiError); setBusy(false) }
  }

  const fields = challenge.fields ?? []
  const label = (kind: string, given: string) => ({ code: t.oneTimeCode, password: t.password, text: given.toLowerCase().includes('user') || !given ? t.username : given }[kind] ?? given)
  const onlyCode = fields.length === 1 && fields[0].kind === 'code'
  return (
    <Modal small title={challenge.browser ? t.signIn : onlyCode ? t.oneTimeCode : t.signIn} sub={<><bdi>{exit.name}</bdi> · {kindName[exit.exit!.kind]}</>} color={exit.color} onClose={cancel} onSubmit={submit}
      side={challenge.browser && <button className="btn btn-ghost btn-sm" type="button" onClick={browser}>{t.openPage}</button>}
      foot={<>{!challenge.browser && <button className="btn btn-primary" disabled={busy || fields.some((f) => !values[f.key])}>{t.confirm}</button>}<button className="btn btn-secondary" type="button" onClick={cancel}>{t.cancel}</button></>}>
      {challenge.message && !challenge.browser && <p className="plain" dir="auto">{challenge.message}</p>}
      {challenge.browser ? (
        <div className="waiting">
          <div className="waiting-ring" aria-hidden="true"><Icon name="external" /></div>
          <strong>{t.browserWaiting}</strong>
          <p className="plain">{t.browserText}</p>
        </div>
      ) : fields.map((field, i) => (
        <Field key={field.key} id={`answer-${i}`} label={label(field.kind, field.label)}>
          {field.options?.length ? (
            <select className="select" id={`answer-${i}`} value={values[field.key]} onChange={(e) => setValues({ ...values, [field.key]: e.target.value })}>{field.options.map((o) => <option key={o.value} value={o.value}>{o.label || o.value}</option>)}</select>
          ) : (
            <input className={`input ltr${field.kind === 'code' ? ' code-input' : ''}`} id={`answer-${i}`} type={field.kind === 'password' ? 'password' : 'text'}
              inputMode={field.kind === 'code' ? 'numeric' : undefined} autoComplete={field.kind === 'code' ? 'one-time-code' : 'off'} value={values[field.key]}
              onChange={(e) => setValues({ ...values, [field.key]: field.kind === 'code' ? e.target.value.replace(/[۰-۹٠-٩]/g, (d) => String(d.charCodeAt(0) & 15)).replace(/\s/g, '') : e.target.value })} />
          )}
        </Field>
      ))}
      {challenge.error && <p className="field-error" role="alert">{liveError(`authentication ${challenge.error}`)}</p>}
      <ErrorText error={error} />
    </Modal>
  )
}
