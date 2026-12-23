import { Component, type ReactNode } from 'react'

// Wraps a part of the app that is loaded on demand. If its file cannot be loaded (the tab stayed open across a
// server update) only this part is dropped, not the whole app. It shows `fallback`, nothing by default.
export default class LazyBoundary extends Component<{ children: ReactNode; fallback?: ReactNode }, { failed: boolean }> {
  state = { failed: false }

  static getDerivedStateFromError() {
    return { failed: true }
  }

  componentDidCatch(error: Error) {
    console.error('Mediarium: a part of the app could not be loaded.', error)
  }

  render() {
    return this.state.failed ? (this.props.fallback ?? null) : this.props.children
  }
}
