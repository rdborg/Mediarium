import { compareRows, upgradeLines, type PickedRelease, type ReplaceFile } from '../replaceFile'
import { t } from '../i18n'

// The file a title has next to the release that would replace it, line by line,
// and why the release counts (or does not count) as an upgrade. Shown in the
// "Replace the file you have?" question, so the choice can be made on the spot.
export default function ReplaceCompare({ file, release }: { file: ReplaceFile; release: PickedRelease }) {
  const rows = compareRows(file, release)
  const why = upgradeLines(release)
  if (rows.length === 0 && why.length === 0) return null
  return (
    <div className="replace-compare">
      {rows.length > 0 && (
        <table>
          <thead>
            <tr>
              <th />
              <th>{t('Now')}</th>
              <th>{t('New release')}</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.key}>
                <th scope="row">{r.label}</th>
                <td>{r.current}</td>
                <td>{r.next}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {why.map((line) => (
        <p key={line} className="replace-compare-why">
          {line}
        </p>
      ))}
    </div>
  )
}
