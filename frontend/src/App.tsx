import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Archive, Download, LoaderCircle, Pencil, Plus, Search, Trash2, X } from 'lucide-react'
import {
  AddInterviewStep,
  ArchiveJob,
  CreateJob,
  DeleteInterviewStep,
  ImportJobFromURL,
  ListJobs,
  SetInterviewStepDone,
  UpdateInterviewStep,
} from '../wailsjs/go/main/App'
import { job } from '../wailsjs/go/models'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { cn } from '@/lib/utils'

const errorMessage = (e: unknown) => (e instanceof Error ? e.message : String(e))

// A skill row in the form; years stays a string so the input can be empty.
type SkillRow = { name: string; years: string }

function SkillsEditor({
  skills,
  onChange,
}: {
  skills: SkillRow[]
  onChange: (skills: SkillRow[]) => void
}) {
  const update = (i: number, patch: Partial<SkillRow>) =>
    onChange(skills.map((s, idx) => (idx === i ? { ...s, ...patch } : s)))

  return (
    <div className="grid gap-2">
      <Label>Required skills</Label>
      {skills.map((s, i) => (
        <div key={i} className="flex items-center gap-2">
          <Input
            aria-label={`Skill ${i + 1} name`}
            placeholder="Skill or requirement"
            value={s.name}
            autoComplete="off"
            onChange={(e) => update(i, { name: e.target.value })}
          />
          <Input
            aria-label={`Skill ${i + 1} years`}
            className="w-24 shrink-0"
            type="number"
            min={0}
            max={60}
            step={1}
            placeholder="Years"
            value={s.years}
            onChange={(e) => update(i, { years: e.target.value })}
          />
          <Button
            type="button"
            variant="ghost"
            size="icon"
            aria-label={`Remove skill ${i + 1}`}
            onClick={() => onChange(skills.filter((_, idx) => idx !== i))}
          >
            <X />
          </Button>
        </div>
      ))}
      <Button
        type="button"
        variant="outline"
        size="sm"
        className="w-fit"
        onClick={() => onChange([...skills, { name: '', years: '' }])}
      >
        <Plus /> Add skill
      </Button>
    </div>
  )
}

// Matches job.MaxSteps in the Go service.
const MAX_STEPS = 10

// An interview step row in the form.
type StepRow = { name: string; details: string }

function StepsEditor({
  steps,
  onChange,
}: {
  steps: StepRow[]
  onChange: (steps: StepRow[]) => void
}) {
  const update = (i: number, patch: Partial<StepRow>) =>
    onChange(steps.map((s, idx) => (idx === i ? { ...s, ...patch } : s)))

  return (
    <div className="grid gap-2">
      <Label>Interview steps</Label>
      {steps.map((s, i) => (
        <div key={i} className="grid gap-2 rounded-md border p-2">
          <div className="flex items-center gap-2">
            <Input
              aria-label={`Step ${i + 1} name`}
              placeholder={`Step ${i + 1}, e.g. Recruiter screen`}
              value={s.name}
              autoComplete="off"
              onChange={(e) => update(i, { name: e.target.value })}
            />
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={`Remove step ${i + 1}`}
              onClick={() => onChange(steps.filter((_, idx) => idx !== i))}
            >
              <X />
            </Button>
          </div>
          <Textarea
            aria-label={`Step ${i + 1} details`}
            placeholder="Details (optional)"
            value={s.details}
            onChange={(e) => update(i, { details: e.target.value })}
          />
        </div>
      ))}
      <Button
        type="button"
        variant="outline"
        size="sm"
        className="w-fit"
        disabled={steps.length >= MAX_STEPS}
        onClick={() => onChange([...steps, { name: '', details: '' }])}
      >
        <Plus /> Add step
      </Button>
    </div>
  )
}

function NewJobForm({
  onOpenChange,
  onCreated,
}: {
  onOpenChange: (open: boolean) => void
  onCreated: (j: job.Job) => void
}) {
  const [title, setTitle] = useState('')
  const [employer, setEmployer] = useState('')
  const [description, setDescription] = useState('')
  const [salary, setSalary] = useState('')
  const [skills, setSkills] = useState<SkillRow[]>([])
  const [steps, setSteps] = useState<StepRow[]>([])
  const [url, setUrl] = useState('')
  const [importing, setImporting] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  // Each import gets a number; a result is applied only if it is still the latest
  // and the form is still open, so a late answer never fills a stale form.
  const importId = useRef(0)
  useEffect(() => {
    return () => {
      importId.current = -1
    }
  }, [])

  async function importFromUrl() {
    const id = ++importId.current
    setImporting(true)
    setError('')
    setNotice('')
    try {
      const x = await ImportJobFromURL(url.trim())
      if (importId.current !== id) return
      // Empty results never erase what the user already typed.
      if (x.title) setTitle(x.title)
      if (x.employer) setEmployer(x.employer)
      if (x.salary) setSalary(x.salary)
      if (x.skills?.length > 0) {
        setSkills(
          x.skills.map((s) => ({ name: s.name, years: s.years == null ? '' : String(s.years) })),
        )
      }
      const foundSteps = x.steps?.length > 0
      if (foundSteps) {
        setSteps(x.steps.slice(0, MAX_STEPS).map((st) => ({ name: st.name, details: st.details })))
      }
      const found = x.title || x.employer || x.salary || x.skills?.length > 0 || foundSteps
      const cut = foundSteps && x.steps.length > MAX_STEPS
      setNotice(
        found
          ? 'Filled in from the page. Check the details, then click Create.' +
              (cut ? ` Only the first ${MAX_STEPS} interview steps were kept.` : '')
          : "Couldn't find any job details on that page. You can fill the form in by hand.",
      )
    } catch (err) {
      if (importId.current !== id) return
      setError(errorMessage(err))
    } finally {
      if (importId.current === id) setImporting(false)
    }
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError('')
    const skillInputs: job.SkillInput[] = []
    for (const s of skills) {
      const years = s.years.trim()
      if (years !== '' && !Number.isInteger(Number(years))) {
        setError('Years of experience must be a whole number.')
        return
      }
      skillInputs.push(
        job.SkillInput.createFrom({
          name: s.name,
          yearsExperience: years === '' ? undefined : Number(years),
        }),
      )
    }
    setSaving(true)
    try {
      const created = await CreateJob(
        job.CreateInput.createFrom({
          title,
          employer,
          description,
          salary,
          skills: skillInputs,
          interviewSteps: steps.map((s) => job.StepInput.createFrom(s)),
        }),
      )
      onCreated(created)
      onOpenChange(false)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <form className="grid gap-4" onSubmit={submit}>
      <DialogHeader>
        <DialogTitle>New job</DialogTitle>
        <DialogDescription>Add a job you want to track.</DialogDescription>
      </DialogHeader>
      <div className="grid gap-2">
        <Label htmlFor="job-url">Import from a job posting URL</Label>
        <div className="flex gap-2">
          <Input
            id="job-url"
            type="url"
            value={url}
            placeholder="https://..."
            autoComplete="off"
            onChange={(e) => setUrl(e.target.value)}
            onKeyDown={(e) => {
              // Enter here means "import", not "create the job".
              if (e.key === 'Enter') {
                e.preventDefault()
                if (url.trim() && !importing) void importFromUrl()
              }
            }}
          />
          <Button
            type="button"
            variant="outline"
            disabled={importing || url.trim() === ''}
            onClick={() => void importFromUrl()}
          >
            {importing ? <LoaderCircle className="animate-spin" /> : <Download />}
            {importing ? 'Importing…' : 'Import'}
          </Button>
        </div>
        {notice && <p className="text-sm text-muted-foreground">{notice}</p>}
      </div>
      <div className="grid gap-2">
        <Label htmlFor="job-title">Job title</Label>
        <Input
          id="job-title"
          value={title}
          autoComplete="off"
          onChange={(e) => setTitle(e.target.value)}
        />
      </div>
      <div className="grid gap-2">
        <Label htmlFor="job-employer">Employer</Label>
        <Input
          id="job-employer"
          value={employer}
          autoComplete="off"
          onChange={(e) => setEmployer(e.target.value)}
        />
      </div>
      <div className="grid gap-2">
        <Label htmlFor="job-salary">Salary</Label>
        <Input
          id="job-salary"
          value={salary}
          placeholder="e.g. $150k–$180k"
          autoComplete="off"
          onChange={(e) => setSalary(e.target.value)}
        />
      </div>
      <SkillsEditor skills={skills} onChange={setSkills} />
      <StepsEditor steps={steps} onChange={setSteps} />
      <div className="grid gap-2">
        <Label htmlFor="job-description">Job description</Label>
        <Textarea
          id="job-description"
          className="min-h-40"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
      </div>
      {error && <p className="text-sm text-destructive">{error}</p>}
      <DialogFooter>
        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={saving}>
          Create
        </Button>
      </DialogFooter>
    </form>
  )
}

function NewJobDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (j: job.Job) => void
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <NewJobForm onOpenChange={onOpenChange} onCreated={onCreated} />
      </DialogContent>
    </Dialog>
  )
}

function StepItem({
  step,
  index,
  onToggle,
  onUpdated,
}: {
  step: job.InterviewStep
  index: number
  onToggle: (done: boolean) => void
  onUpdated: (j: job.Job) => void
}) {
  const [editing, setEditing] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [name, setName] = useState(step.name)
  const [details, setDetails] = useState(step.details)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  function startEditing() {
    setName(step.name)
    setDetails(step.details)
    setError('')
    setEditing(true)
  }

  async function save(e: FormEvent) {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      onUpdated(await UpdateInterviewStep(step.id, job.StepInput.createFrom({ name, details })))
      setEditing(false)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  async function remove() {
    setError('')
    try {
      onUpdated(await DeleteInterviewStep(step.id))
      setDeleting(false)
    } catch (err) {
      setError(errorMessage(err))
    }
  }

  if (editing) {
    return (
      <li className="rounded-md border p-3">
        <form className="grid gap-2" onSubmit={save}>
          <Input
            aria-label={`Step ${index + 1} name`}
            value={name}
            autoComplete="off"
            autoFocus
            onChange={(e) => setName(e.target.value)}
          />
          <Textarea
            aria-label={`Step ${index + 1} details`}
            placeholder="Details (optional)"
            value={details}
            onChange={(e) => setDetails(e.target.value)}
          />
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex gap-2">
            <Button type="submit" size="sm" disabled={saving}>
              Save
            </Button>
            <Button type="button" variant="outline" size="sm" onClick={() => setEditing(false)}>
              Cancel
            </Button>
          </div>
        </form>
      </li>
    )
  }
  return (
    <li className="flex items-start gap-3 rounded-md border p-3">
      <Checkbox
        className="mt-0.5"
        aria-label={`Mark step ${index + 1} done`}
        checked={step.done}
        onCheckedChange={(checked) => onToggle(checked)}
      />
      <div className="min-w-0 flex-1">
        <p className={cn('text-sm font-medium', step.done && 'text-muted-foreground line-through')}>
          {index + 1}. {step.name}
        </p>
        {step.details && (
          <p className="mt-1 text-sm whitespace-pre-wrap text-muted-foreground">{step.details}</p>
        )}
      </div>
      <Button
        variant="ghost"
        size="icon"
        aria-label={`Edit step ${index + 1}`}
        onClick={startEditing}
      >
        <Pencil />
      </Button>
      <Button
        variant="ghost"
        size="icon"
        aria-label={`Delete step ${index + 1}`}
        onClick={() => {
          setError('')
          setDeleting(true)
        }}
      >
        <Trash2 />
      </Button>
      <AlertDialog open={deleting} onOpenChange={setDeleting}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this step?</AlertDialogTitle>
            <AlertDialogDescription>
              {step.name} will be removed from this job's interview steps.
            </AlertDialogDescription>
          </AlertDialogHeader>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={(e) => {
                // Keep the dialog open if the delete fails, so the error stays visible.
                e.preventDefault()
                void remove()
              }}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </li>
  )
}

function AddStepForm({ jobId, onAdded }: { jobId: number; onAdded: (j: job.Job) => void }) {
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const [details, setDetails] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  function close() {
    setOpen(false)
    setName('')
    setDetails('')
    setError('')
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError('')
    setSaving(true)
    try {
      onAdded(await AddInterviewStep(jobId, job.StepInput.createFrom({ name, details })))
      close()
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  if (!open) {
    return (
      <Button variant="outline" size="sm" className="mt-2 w-fit" onClick={() => setOpen(true)}>
        <Plus /> Add step
      </Button>
    )
  }
  return (
    <form className="mt-2 grid gap-2 rounded-md border p-3" onSubmit={submit}>
      <Input
        aria-label="New step name"
        placeholder="Step name, e.g. Final interview"
        value={name}
        autoComplete="off"
        autoFocus
        onChange={(e) => setName(e.target.value)}
      />
      <Textarea
        aria-label="New step details"
        placeholder="Details (optional)"
        value={details}
        onChange={(e) => setDetails(e.target.value)}
      />
      {error && <p className="text-sm text-destructive">{error}</p>}
      <div className="flex gap-2">
        <Button type="submit" size="sm" disabled={saving}>
          Add
        </Button>
        <Button type="button" variant="outline" size="sm" onClick={close}>
          Cancel
        </Button>
      </div>
    </form>
  )
}

function JobDetail({ job: j, onUpdated }: { job: job.Job; onUpdated: (j: job.Job) => void }) {
  const [confirming, setConfirming] = useState(false)
  const [error, setError] = useState('')
  const steps = j.interviewSteps ?? []

  async function archive() {
    try {
      onUpdated(await ArchiveJob(j.id))
      setConfirming(false)
    } catch (err) {
      setError(errorMessage(err))
    }
  }

  async function setStepDone(stepId: number, done: boolean) {
    setError('')
    try {
      onUpdated(await SetInterviewStepDone(stepId, done))
    } catch (err) {
      setError(errorMessage(err))
    }
  }

  return (
    <article className="mx-auto max-w-2xl p-8">
      <header className="flex items-start justify-between gap-4">
        <div className="min-w-0">
          <h1 className="text-xl font-semibold">{j.title}</h1>
          <p className="text-muted-foreground">{j.employer}</p>
          <p className="mt-1 text-xs text-muted-foreground">
            Created {new Date(j.createdAt).toLocaleString()}
          </p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <Badge variant={j.status === 'active' ? 'default' : 'secondary'}>{j.status}</Badge>
          {j.status === 'active' && (
            <Button variant="outline" size="sm" onClick={() => setConfirming(true)}>
              <Archive /> Archive
            </Button>
          )}
        </div>
      </header>
      {error && <p className="mt-4 text-sm text-destructive">{error}</p>}
      {j.salary && (
        <section className="mt-6">
          <h2 className="text-sm font-medium">Salary</h2>
          <p className="text-sm">{j.salary}</p>
        </section>
      )}
      {j.skills?.length > 0 && (
        <section className="mt-6">
          <h2 className="mb-2 text-sm font-medium">Required skills</h2>
          <ul className="flex flex-wrap gap-2">
            {j.skills.map((s) => (
              <li key={s.id}>
                <Badge variant="outline">
                  {s.name}
                  {s.yearsExperience != null && ` · ${s.yearsExperience} yrs`}
                </Badge>
              </li>
            ))}
          </ul>
        </section>
      )}
      <section className="mt-6">
        <h2 className="mb-2 text-sm font-medium">
          Interview steps
          {steps.length > 0 && (
            <span className="font-normal text-muted-foreground">
              {' '}
              · {steps.filter((st) => st.done).length} of {steps.length} done
            </span>
          )}
        </h2>
        <ol className="grid gap-2">
          {steps.map((st, i) => (
            <StepItem
              key={st.id}
              step={st}
              index={i}
              onToggle={(done) => void setStepDone(st.id, done)}
              onUpdated={onUpdated}
            />
          ))}
        </ol>
        {steps.length < MAX_STEPS && <AddStepForm jobId={j.id} onAdded={onUpdated} />}
      </section>
      <section className="mt-6 text-sm whitespace-pre-wrap">
        {j.description || <span className="text-muted-foreground">No description.</span>}
      </section>

      <AlertDialog open={confirming} onOpenChange={setConfirming}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Archive this job?</AlertDialogTitle>
            <AlertDialogDescription>
              {j.title} at {j.employer} will be marked inactive.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={archive}>Archive</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </article>
  )
}

function App() {
  const [jobs, setJobs] = useState<job.Job[]>([])
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [creating, setCreating] = useState(false)
  const [loadError, setLoadError] = useState('')

  const [reloadKey, setReloadKey] = useState(0)

  // Reload on every keystroke; the query is a cheap local SQLite LIKE.
  useEffect(() => {
    let stale = false
    ListJobs(query).then(
      (js) => {
        if (stale) return
        setJobs(js)
        setLoadError('')
      },
      (err) => !stale && setLoadError(errorMessage(err)),
    )
    return () => {
      stale = true
    }
  }, [query, reloadKey])

  const selected = jobs.find((j) => j.id === selectedId) ?? null

  return (
    <div className="flex h-screen bg-background text-foreground">
      <aside className="flex w-72 shrink-0 flex-col border-r">
        <div className="flex items-center gap-2 p-3">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute top-2 left-2 size-4 text-muted-foreground" />
            <Input
              className="pl-8"
              placeholder="Search employer"
              aria-label="Search employer"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <Button size="icon" aria-label="New job" onClick={() => setCreating(true)}>
            <Plus />
          </Button>
        </div>
        <ul className="flex-1 overflow-y-auto px-2 pb-2">
          {jobs.map((j) => (
            <li key={j.id}>
              <button
                type="button"
                onClick={() => setSelectedId(j.id)}
                className={cn(
                  'w-full rounded-lg px-3 py-2 text-left hover:bg-muted',
                  j.id === selectedId && 'bg-muted',
                  j.status === 'inactive' && 'text-muted-foreground',
                )}
              >
                <span className="block truncate text-sm font-medium">{j.employer}</span>
                <span className="block truncate text-xs text-muted-foreground">
                  {j.title}
                  {j.status === 'inactive' && ' · inactive'}
                </span>
              </button>
            </li>
          ))}
          {loadError && <li className="p-3 text-sm text-destructive">{loadError}</li>}
          {!loadError && jobs.length === 0 && (
            <li className="p-3 text-sm text-muted-foreground">
              {query ? 'No matching employers.' : 'No jobs yet. Click + to add one.'}
            </li>
          )}
        </ul>
      </aside>

      <main className="flex-1 overflow-y-auto">
        {selected ? (
          <JobDetail
            key={selected.id}
            job={selected}
            onUpdated={(u) => setJobs((js) => js.map((x) => (x.id === u.id ? u : x)))}
          />
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
            Select a job, or add a new one.
          </div>
        )}
      </main>

      <NewJobDialog
        open={creating}
        onOpenChange={setCreating}
        onCreated={(j) => {
          setQuery('')
          setSelectedId(j.id)
          setReloadKey((k) => k + 1)
        }}
      />
    </div>
  )
}

export default App
