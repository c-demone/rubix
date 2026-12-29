import type { Finding } from "../../lib/api"
import { Modal } from "../shell/Modal"

/** Plan or Deploy with an error only a person can judge, such as SSH open to the internet. The safe way out comes first. */
export function RiskDialog({ action, errors, onReview, onAccept, onClose }: {
  action: "plan" | "apply"; errors: Finding[]; onReview: () => void; onAccept: () => void; onClose: () => void
}) {
  const verb = action === "plan" ? "Plan" : "Deploy"
  return (
    <Modal role="alertdialog" aria-labelledby="rx-risk-title" aria-describedby="rx-risk-text" onClose={onClose}>
      <div className="rx-modal__card rx-confirm">
        <header><h2 id="rx-risk-title">{verb} with sign-in open to the internet?</h2></header>
        <div id="rx-risk-text">
          <ul>{errors.map((f, i) => <li key={i}>{f.message}</li>)}</ul>
          <p>Servers that anyone on the internet can try to sign in to are found and attacked within minutes. Allow only your own
            address instead, or go ahead if this is a test of your own that you'll take down soon.</p>
        </div>
        <footer>
          <button className="rx-btn" onClick={onAccept}>{verb} anyway</button>
          <button className="rx-btn apply" autoFocus onClick={onReview}>Show me the fix</button>
        </footer>
      </div>
    </Modal>
  )
}
