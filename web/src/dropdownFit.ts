// The space kept free between an open list and the edge of the screen.
const EDGE = 8

// listShift is how far an open list has to move left to stay on the screen:
// what sticks out on the right, but never so much that it leaves on the left.
export function listShift(left: number, right: number, screen: number): number {
  return Math.max(0, Math.min(right - (screen - EDGE), left - EDGE))
}
