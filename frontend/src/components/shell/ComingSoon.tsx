/** Placeholder page for rail sections that are planned but not built yet. */
export function ComingSoon({ title, text }: { title: string; text: string }) {
  return (
    <div className="rx-page">
      <div className="rx-page__head rx-rise">
        <h1>{title}</h1>
      </div>
      <div className="glass rx-card rx-empty rx-rise" style={{ animationDelay: ".08s" }}>
        <b>Coming in V1</b>
        <p>{text}</p>
      </div>
    </div>
  )
}
