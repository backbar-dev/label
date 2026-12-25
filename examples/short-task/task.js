// Only the read uses HTMX. The app owns the form and the response to its POST.
document.addEventListener("alpine:init", () => {
  Alpine.data("shortTask", () => ({
    edited: false,
    pending: false,
    ready: false,
    message: "",

    init() {
      const link = this.$root.querySelector("a")
      const panel = this.$root.querySelector("dialog")
      if (window.htmx && panel.showModal) {
        link.setAttribute("aria-haspopup", "dialog")
        link.setAttribute("aria-controls", panel.id)
      }
    },

    open(event) {
      const {panel, body, status, opener} = this.$refs
      if (!window.htmx || !panel.showModal || event.defaultPrevented || event.button ||
          event.ctrlKey || event.shiftKey || event.metaKey || event.altKey) return
      event.preventDefault()
      panel.showModal()
      if (this.ready || this.pending) return
      body.scrollTop = 0
      this.message = status.dataset.loading
      this.pending = true
      htmx.trigger(opener, "task-load")
    },

    received(event) {
      this.pending = false
      const {fields, status} = this.$refs
      this.ready = event.detail.successful && !!fields.querySelector("form")
      if (!this.ready) {
        fields.replaceChildren()
        this.message = status.dataset.failed
      }
    },

    remember() { this.edited = true },
    close() { this.$refs.panel.close() },
    returnFocus() {
      const {panel, opener} = this.$refs
      if (panel.open) return
      if (this.pending) htmx.trigger(opener, "htmx:abort")
      if (!this.edited) {
        this.$refs.fields.replaceChildren()
        this.ready = false
      }
      if (opener.isConnected) opener.focus({preventScroll: true})
    }
  }))
})
