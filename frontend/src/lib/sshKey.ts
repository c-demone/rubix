/** OpenSSH public key types Azure accepts for Linux VMs. Mirrors backend/deploy/inputs.go. */
const TYPES = ["ssh-rsa", "ssh-ed25519", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521"]

/** Shape check for one "<type> <base64> [comment]" line; the backend checks again. */
export function isSshPublicKey(s: string): boolean {
  const t = s.trim()
  if (/[\r\n]/.test(t)) return false
  const [type, body] = t.split(/\s+/)
  return TYPES.includes(type) && (body?.length ?? 0) >= 60
}

/** "ssh-ed25519 … chris@mac": enough to recognise a key without showing it all. */
export function keyLabel(s: string): string {
  const [type, , ...comment] = s.trim().split(/\s+/)
  return [type, "…", ...comment].join(" ")
}
