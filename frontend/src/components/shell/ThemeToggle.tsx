import { useSettings } from "../../state/settings"

const SUN = "M12 4V2M12 22v-2M4 12H2M22 12h-2M6 6 4.5 4.5M19.5 19.5 18 18M6 18l-1.5 1.5M19.5 4.5 18 6M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8z"
const MOON = "M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z"

/** Switches between the dark and light palettes; the choice is remembered. */
export function ThemeToggle() {
  const { theme, toggleTheme } = useSettings()
  const next = theme === "dark" ? "light" : "dark"
  return (
    <button className="rx-iconbtn" onClick={toggleTheme} aria-label={`Switch to ${next} mode`} title={`Switch to ${next} mode`}>
      <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden key={theme} className="rx-theme-ico">
        <path d={theme === "dark" ? SUN : MOON} />
      </svg>
    </button>
  )
}
