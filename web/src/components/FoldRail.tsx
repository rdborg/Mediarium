import { useSyncExternalStore, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { foldPosture, watchFold } from '../fold'
import { t } from '../i18n'
import ProfileMenu from './ProfileMenu'
import ThemeToggle from './ThemeToggle'

// True while a foldable phone is held sideways with the foldable layout on.
export function useFoldWide(): boolean {
  return useSyncExternalStore(watchFold, foldPosture) === 'wide'
}

// The strip at the side of a foldable phone held sideways, under the clock and battery:
// profile, theme and the tool buttons. It is put straight into the page's body. Inside the
// header an iPhone cut it off, because the boxes around the header clip what is in them.
export default function FoldRail({ children }: { children: ReactNode }) {
  return createPortal(
    <aside className="fold-rail" aria-label={t('Account')}>
      <ProfileMenu />
      <ThemeToggle />
      {children}
    </aside>,
    document.body,
  )
}
