// Download page: offer the visitor's own platform first. Without a match (a phone, or no
// JavaScript) the page is complete as it is, with every platform listed.
(() => {
  const slot = document.querySelector("[data-rx-detect]")
  if (!slot) return
  const ua = navigator.userAgent
  if (/Android|iPhone|iPad|Mobile/.test(ua)) return
  const os = /Windows/.test(ua) ? "win" : /Mac OS X/.test(ua) ? "mac" : /Linux/.test(ua) ? "linux" : null
  const card = os && document.querySelector(`[data-platform="${os}"]`)
  const file = card?.querySelector(".rx-dl__btn")
  if (!file) return
  const link = slot.querySelector("a")
  link.href = file.href
  link.textContent = `Download for ${card.querySelector("h3").textContent}`
  slot.hidden = false
  card.classList.add("is-yours")
})()
