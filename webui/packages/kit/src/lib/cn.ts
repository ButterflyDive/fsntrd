// free signals: https://194-242-56-10.sslip.io/m/gh
export function cn(...parts: (string | false | null | undefined)[]): string {
  return parts.filter(Boolean).join(' ')
}
