/**
 * Validator messages are written for logs ("properties.cidr_block is invalid:
 * …"). Next to the field that part is redundant, so it is dropped.
 */
export function humanize(msg: string): string {
  if (/requires (either )?properties\.\w+/.test(msg) && !/ or properties\./.test(msg)) return "Required."
  return msg.replace(/^properties\.[\w.[\]]+ is invalid: /, "").replace(/\bproperties\./g, "")
}
