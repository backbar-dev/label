// Copy into the app. Only the server selects records, validates and writes.
document.addEventListener("alpine:init", () => {
  Alpine.data("workbench", () => {
    const drafts = new Map()
    let latest, saving, unpin

    // Only the stand-alone page owns the top of the window. Let a tall
    // masthead, or one competing with a phone keyboard, scroll away.
    function pinHeader(root) {
      const header = root.querySelector(".record-masthead[data-pin-if-room]")
      if (!header || !root.closest(".records-example") || !window.ResizeObserver) return
      const viewport = window.visualViewport || window
      function resize() {
        const height = Math.ceil(header.getBoundingClientRect().height)
        const space = window.visualViewport?.height ?? innerHeight
        const fits = space >= 560 && height <= space / 6
        header.toggleAttribute("data-pinned", fits)
        document.documentElement.style.setProperty("--record-inset", (fits ? height : 0) + "px")
      }
      // Some browsers reveal just the caret. Correct a clipped Tab stop
      // after native focus moves. A pointer press must never move its target.
      function revealTab(event) {
        if (event.key !== "Tab") return
        const previous = document.activeElement
        requestAnimationFrame(() => {
          const active = document.activeElement
          if (previous === active || !root.contains(active) ||
              active.closest("dialog, [data-pinned]")) return
          const target = active.type === "radio" ? active.labels[0] || active : active
          const top = header.hasAttribute("data-pinned") ? header.getBoundingClientRect().bottom : 0
          const rect = target.getBoundingClientRect()
          if (rect.height <= innerHeight - top && (rect.top < top || rect.bottom > innerHeight)) {
            target.scrollIntoView({block: "nearest", behavior: "instant"})
          }
        })
      }
      const observer = new ResizeObserver(resize)
      observer.observe(header)
      document.addEventListener("keydown", revealTab)
      viewport.addEventListener("resize", resize)
      resize()
      return () => {
        observer.disconnect()
        document.removeEventListener("keydown", revealTab)
        viewport.removeEventListener("resize", resize)
        document.documentElement.style.removeProperty("--record-inset")
        header.removeAttribute("data-pinned")
      }
    }

    function controls(form) {
      return form.querySelectorAll(".record-fields :is(input, select, textarea)")
    }

    function rememberSelection(form) {
      const box = form?.querySelector("[data-resume] textarea")
      const field = box && drafts.get(form.dataset.record)?.fields.get(box.name)
      if (field && field.value === box.value) {
        field.selection = [box.selectionStart, box.selectionEnd, box.selectionDirection]
        field.top = box.scrollTop
      }
    }

    function restore(form) {
      const draft = drafts.get(form.dataset.record)
      if (!draft || form.hasAttribute("data-removing")) return
      if (draft.version !== form.dataset.version) {
        // Never put old input over a newer version. Show it alongside the current values.
        const previous = form.querySelector(".record-previous")
        previous.hidden = false
        for (const {label, text} of draft.fields.values()) {
          const term = document.createElement("dt"), value = document.createElement("dd")
          term.textContent = label
          value.textContent = text
          previous.querySelector("dl").append(term, value)
        }
        return
      }
      for (const control of controls(form)) {
        const field = draft.fields.get(control.name)
        if (!field) continue
        if (control.type === "radio") control.checked = field.value === control.value
        else control.value = field.value
        if (field.selection) {
          control.setSelectionRange(...field.selection)
          control.scrollTop = field.top
          control.setAttribute("autofocus", "")
        }
      }
    }

    function focusResult(root) {
      const next = root.querySelector("[data-return-search]") ? root.querySelector("input[type=search]") :
        root.querySelector(".bb-records [autofocus]") ||
        root.querySelector("form:has([data-receipt]) [data-resume] textarea") ||
        root.querySelector(".bb-editor-saved:not(:empty)") ||
        root.querySelector(".bb-record-detail h2") ||
        root.querySelector(".record-results-heading h2")
      if (!next) return
      if (next.matches("h2")) next.tabIndex = -1
      next.focus({preventScroll: true})
      const rect = next.getBoundingClientRect()
      // Show a rejected field with its explanation. Leave a visible item in place.
      const field = next.closest(".bb-field")
      const box = field?.getBoundingClientRect()
      const back = root.querySelector(".bb-record-back")
      // The host owns any persistent navigation. Use the same clear area
      // as browser scrolling, including a phone's bottom bar.
      const view = getComputedStyle(document.documentElement)
      const inset = value => (parseFloat(value) || 0) * (value.endsWith("%") ? innerHeight / 100 : 1)
      const top = inset(view.scrollPaddingTop)
      const bottom = innerHeight - inset(view.scrollPaddingBottom)
      const start = back?.getBoundingClientRect().top
      if (next.matches("[aria-invalid]") && box && box.height <= bottom - top - 16) {
        if (box.top < top + 8 || box.bottom > bottom - 8) {
          field.scrollIntoView({block: "nearest", behavior: "instant"})
        }
      } else if (back && next.matches("h2") && start < top && rect.bottom - start <= bottom - top - 16) {
        back.scrollIntoView({block: "start", behavior: "instant"})
      } else if (rect.top < top + 8 || rect.bottom > bottom - 8) {
        next.scrollIntoView({block: "nearest", behavior: "instant"})
      }
    }

    return {
      remember(event) {
        const form = event.target.form
        if (!form?.matches("form[data-record]") || saving) return
        const receipt = form.querySelector("[data-receipt]")
        if (receipt) receipt.hidden = true
        const fields = new Map()
        for (const control of controls(form)) {
          if (control.type === "radio" && !control.checked) continue
          const label = control.closest(".bb-field").querySelector("legend, label").textContent
          const text = control.type === "radio" ? control.labels[0].innerText :
            control.selectedOptions?.[0]?.text ?? control.value
          fields.set(control.name, {label, text, value: control.value})
        }
        drafts.set(form.dataset.record, {version: form.dataset.version, fields})
      },

      destroy() { unpin?.() },

      init() {
        const root = this.$root
        unpin = pinHeader(root)
        const find = root.querySelector(".record-find")
        const error = root.querySelector("[data-read-error]")
        const params = () => find ? new URLSearchParams(new FormData(find)).toString() : ""
        let requested = params()
        if (find && window.htmx) {
          find.dataset.live = ""
          // An unfinished character is not a search term.
          find.addEventListener("input", event => {
            if (event.isComposing) event.stopImmediatePropagation()
          }, true)
          find.addEventListener("compositionend", event => {
            event.target.dispatchEvent(new Event("input", {bubbles: true}))
          })
        }
        // A short result must not clamp a scrolled page back to the top.
        function releaseSpace() {
          if (scrollY > 0) return
          root.style.removeProperty("min-block-size")
          window.removeEventListener("scroll", releaseSpace)
        }

        // A link or save can beat the live search timer. Carry the visible values.
        root.addEventListener("htmx:configRequest", ({detail}) => {
          if (!find || !detail.target.matches(".bb-records") || detail.elt === find) return
          if (detail.elt.matches("a")) {
            const url = new URL(detail.path, location.href)
            for (const [name, value] of new FormData(find)) url.searchParams.set(name, value)
            detail.path = url.href
          } else {
            for (const [name, value] of new FormData(find)) detail.parameters[name] = value
          }
        })

        root.addEventListener("htmx:beforeRequest", event => {
          const {elt, xhr, target} = event.detail
          if (!target.matches(".bb-records")) return
          const search = elt === find
          if (saving || (search && event.detail.requestConfig.triggeringEvent?.type === "input" &&
              requested === params())) {
            event.preventDefault()
            return
          }
          latest = xhr
          requested = params()
          error.hidden = true
          xhr.timeout = 10000
          let locked = []
          if (elt.matches("form[data-record]")) {
            saving = elt
            root.setAttribute("aria-busy", "true")
            // Lock the labels as well as the controls after HTMX has read the form.
            locked = root.querySelectorAll(":is(.record-masthead a, .record-find, .bb-record-list, .bb-record-detail a, .record-fields):not([inert])")
            locked.forEach(node => { node.inert = true })
            elt.querySelector(".bb-save-actions button").disabled = true
          }
          xhr.addEventListener("loadend", () => {
            if (latest !== xhr) return
            if (saving) {
              root.removeAttribute("aria-busy")
              locked.forEach(node => { node.inert = false })
              saving = null
              if (elt.isConnected) {
                // No confirmation. Keep this draft available and never repeat a write here.
                elt.querySelector(".bb-save-actions [role=alert]").hidden = false
              }
            } else if (xhr.status !== 200) {
              error.hidden = false
              requested = null
            }
          }, {once: true})
        })

        root.addEventListener("htmx:beforeSwap", event => {
          const {xhr, target} = event.detail
          if (!target.matches(".bb-records")) return
          if (xhr !== latest) {
            event.preventDefault()
            return
          }
          if (!saving && requested !== params()) {
            // This result never reached the list. A quick undo must be able
            // to ask for the same query again before the input delay expires.
            requested = null
            event.preventDefault()
            return
          }
          rememberSelection(root.querySelector("form[data-record]"))
          if (scrollY > 0) {
            const top = root.getBoundingClientRect().top
            root.style.minBlockSize = Math.ceil(innerHeight - Math.min(0, top)) + "px"
            window.addEventListener("scroll", releaseSpace, {passive: true})
          }
        })

        root.addEventListener("htmx:afterSettle", event => {
          const {requestConfig: {elt}, xhr} = event.detail
          if (xhr !== latest) return
          const form = root.querySelector("form[data-record]")
          if (elt.matches("[data-cancel]")) drafts.delete(elt.closest("form").dataset.record)
          if (elt.matches("form[data-record]")) {
            if (!form || form.querySelector("[data-receipt]")) drafts.delete(elt.dataset.record)
          } else if (form) restore(form)
          if (elt !== find) focusResult(root)
        })
      }
    }
  })
})
