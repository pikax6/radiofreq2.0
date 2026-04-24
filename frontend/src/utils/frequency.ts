export type FrequencyUnit = 'kHz' | 'MHz' | 'GHz'

const UNIT_TO_HZ: Record<FrequencyUnit, number> = {
  kHz: 1_000,
  MHz: 1_000_000,
  GHz: 1_000_000_000,
}

export function toHz(value: number, unit: FrequencyUnit): number {
  return Math.round(value * UNIT_TO_HZ[unit])
}

export function fromHz(valueHz: number, unit: FrequencyUnit): number {
  return valueHz / UNIT_TO_HZ[unit]
}

export function formatHzAuto(valueHz: number): string {
  const candidates: Array<{ unit: FrequencyUnit; factor: number }> = [
    { unit: 'GHz', factor: UNIT_TO_HZ.GHz },
    { unit: 'MHz', factor: UNIT_TO_HZ.MHz },
    { unit: 'kHz', factor: UNIT_TO_HZ.kHz },
  ]

  for (const candidate of candidates) {
    if (valueHz >= candidate.factor) {
      const scaled = valueHz / candidate.factor
      const precision = scaled >= 100 ? 0 : scaled >= 10 ? 2 : 3
      return `${trimTrailingZero(scaled.toFixed(precision))} ${candidate.unit}`
    }
  }

  return `${valueHz} Hz`
}

export function formatFrequencyRange(startHz: number, endHz: number): string {
  return `${formatHzAuto(startHz)} - ${formatHzAuto(endHz)}`
}

function trimTrailingZero(value: string): string {
  return value.replace(/\.0+$/, '').replace(/(\.\d*?)0+$/, '$1')
}

