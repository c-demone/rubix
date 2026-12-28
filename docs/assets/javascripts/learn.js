// Lesson player: a big play button, and full screen. Without JavaScript the
// video's own controls do both.
(() => {
  const video = document.querySelector(".rx-learn__screen video")
  if (!video) return
  const play = document.querySelector(".rx-learn__play")
  play.hidden = false
  play.addEventListener("click", () => { video.play(); video.focus() })
  video.addEventListener("play", () => { play.hidden = true })
  video.addEventListener("ended", () => { play.hidden = false })
  const full = document.querySelector("[data-rx-full]")
  const enter = video.requestFullscreen || video.webkitEnterFullscreen // iPhone has only the second
  if (!full || !enter) return
  full.hidden = false
  full.addEventListener("click", async () => {
    await video.play().catch(() => {}) // an iPhone can't go full screen before it has loaded something
    enter.call(video)
  })
})()
