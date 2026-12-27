import { beforeEach, describe, expect, it } from "vitest"
import { useDiagram } from "./diagram"
import { useReview } from "./review"
import { frontTab, TAB_ORDER, useRightPanel } from "./rightPanel"
import { useSettings } from "./settings"

const front = (open: { inspector?: boolean; review?: boolean; assistant?: boolean }) =>
  frontTab(useRightPanel.getState().recent, { inspector: false, review: false, assistant: false, ...open })

describe("right-hand panel tabs", () => {
  beforeEach(() => useRightPanel.setState({ recent: TAB_ORDER }))

  it("puts the tab opened last in front, and uncovers the one before it when closed", () => {
    useSettings.getState().toggleAssistant(true)
    useReview.getState().setOpen(true)
    expect(front({ review: true, assistant: true })).toBe("review")
    useDiagram.getState().openInspector()
    expect(front({ inspector: true, review: true, assistant: true })).toBe("inspector")
    expect(front({ review: true, assistant: true })).toBe("review")
    expect(front({ assistant: true })).toBe("assistant")
    expect(front({})).toBeUndefined()
  })

  it("opening Review leaves the Assistant open", () => {
    useSettings.getState().toggleAssistant(true)
    useReview.getState().setOpen(true)
    expect(useSettings.getState().assistantOpen).toBe(true)
  })

  it("closing a tab doesn't bring it to the front", () => {
    useReview.getState().setOpen(true)
    useSettings.getState().toggleAssistant(false)
    expect(useRightPanel.getState().recent[0]).toBe("review")
  })
})
