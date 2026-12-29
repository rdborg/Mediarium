import { useState } from 'react'
import { t } from '../i18n'
import Icon from './Icon'
import { savedTheme, setTheme as saveTheme } from '../look'

type Theme = 'light' | 'dark'

// One icon button switches between light and dark. Only a press is saved in the
// browser, so the look for new browsers counts until then.
export default function ThemeToggle() {
  const [theme, setTheme] = useState<Theme>(savedTheme)

  const next: Theme = theme === 'light' ? 'dark' : 'light'
  const label = theme === 'light' ? t('Theme: light') : t('Theme: dark')

  return (
    <button className="icon-btn top-icon" onClick={() => {
        saveTheme(next)
        setTheme(next)
      }} title={t('{label}. Click to change.', { label })} aria-label={label}>
      <Icon name={theme === 'light' ? 'sun' : 'moon'} size={18} />
    </button>
  )
}
