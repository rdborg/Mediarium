// iPhone and iPad do not know the .torrent type, so they gray those files out
// when a picker has an accept filter. On iOS the picker has no filter. The
// server checks the file after it is sent.
export function isIOS(nav: Pick<Navigator, 'userAgent' | 'platform' | 'maxTouchPoints'> = navigator): boolean {
  if (/iPhone|iPad|iPod/.test(nav.userAgent)) return true
  // iPadOS 13 and later reports itself as a Mac with a touch screen.
  return nav.platform === 'MacIntel' && nav.maxTouchPoints > 1
}

const NZB_TORRENT = '.nzb,.torrent,application/x-nzb,application/x-bittorrent'

export function nzbTorrentAccept(nav?: Pick<Navigator, 'userAgent' | 'platform' | 'maxTouchPoints'>): string | undefined {
  return isIOS(nav) ? undefined : NZB_TORRENT
}
