// Remembers which step of the install wizard this device was on, so a reload
// returns to it. The data of earlier steps is saved on the server; only the
// position is kept here.
export const WIZARD_STEP_KEY = 'mediarium-wizard-step'

// The step to open. `first` is the earliest step the wizard may open on (0 when
// the account does not exist yet, 1 after it), `last` is the final step.
// A missing, broken or out of range value gives `first`. A value before `first`
// also gives `first`, because an earlier step cannot be shown any more.
export function resolveWizardStep(stored: string | null, first: number, last: number): number {
  if (stored === null || !/^\d+$/.test(stored.trim())) return first
  const n = Number(stored.trim())
  if (!Number.isSafeInteger(n) || n < first || n > last) return first
  return n
}

export function readWizardStep(first: number, last: number): number {
  try {
    return resolveWizardStep(localStorage.getItem(WIZARD_STEP_KEY), first, last)
  } catch {
    return first
  }
}

export function saveWizardStep(step: number): void {
  try {
    localStorage.setItem(WIZARD_STEP_KEY, String(step))
  } catch {
    // Private mode or a full store: the wizard works, it just does not remember.
  }
}

export function clearWizardStep(): void {
  try {
    localStorage.removeItem(WIZARD_STEP_KEY)
  } catch {
    // Nothing to clear.
  }
}
