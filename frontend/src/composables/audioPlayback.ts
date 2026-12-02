const stops = new Map<string, () => void>()

export function bindAudioPlayer(id: string, stop: () => void) {
  stops.set(id, stop)
}

export function unbindAudioPlayer(id: string) {
  stops.delete(id)
}

// Starting a recording replaces any other one that is still playing.
export function claimAudioPlayer(id: string) {
  for (const [other, stop] of stops) {
    if (other !== id) stop()
  }
}
